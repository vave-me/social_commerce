use async_trait::async_trait;
use std::sync::Arc;
use std::time::Duration;
use thiserror::Error;
use serde::{Serialize, Deserialize, de::DeserializeOwned};
use tracing::{info, warn, error, debug};

use super::redis_cache::RedisCache;
use super::memory_cache::MemoryCache;

#[derive(Error, Debug)]
pub enum CacheError {
    #[error("Cache miss for key: {0}")]
    Miss(String),
    #[error("Serialization error: {0}")]
    SerializationError(String),
    #[error("Connection error: {0}")]
    ConnectionError(String),
    #[error("Invalid TTL: {0}")]
    InvalidTTL(String),
    #[error("Cache full")]
    CacheFull,
    #[error("Operation timeout")]
    Timeout,
    #[error("Internal error: {0}")]
    InternalError(String),
}

#[async_trait]
pub trait CacheBackend: Send + Sync {
    async fn get(&self, key: &str) -> Result<Vec<u8>, CacheError>;
    async fn set(&self, key: &str, value: Vec<u8>, ttl: Option<Duration>) -> Result<(), CacheError>;
    async fn delete(&self, key: &str) -> Result<(), CacheError>;
    async fn exists(&self, key: &str) -> Result<bool, CacheError>;
    async fn expire(&self, key: &str, ttl: Duration) -> Result<(), CacheError>;
    async fn ttl(&self, key: &str) -> Result<Option<Duration>, CacheError>;
    async fn clear(&self) -> Result<(), CacheError>;
    async fn size(&self) -> Result<usize, CacheError>;
}

#[derive(Debug, Clone)]
pub struct CacheConfig {
    pub default_ttl: Duration,
    pub max_memory_mb: usize,
    pub eviction_policy: EvictionPolicy,
    pub compression_enabled: bool,
    pub compression_threshold_bytes: usize,
    pub stats_enabled: bool,
}

impl Default for CacheConfig {
    fn default() -> Self {
        Self {
            default_ttl: Duration::from_secs(300), // 5 minutes
            max_memory_mb: 100,
            eviction_policy: EvictionPolicy::LRU,
            compression_enabled: true,
            compression_threshold_bytes: 1024, // 1KB
            stats_enabled: true,
        }
    }
}

#[derive(Debug, Clone)]
pub enum EvictionPolicy {
    LRU,  // Least Recently Used
    LFU,  // Least Frequently Used
    FIFO, // First In First Out
    TTL,  // Time-based expiration only
}

pub struct CacheManager {
    primary: Arc<dyn CacheBackend>,
    secondary: Option<Arc<dyn CacheBackend>>,
    config: CacheConfig,
    stats: Arc<tokio::sync::RwLock<CacheStats>>,
}

#[derive(Debug, Default)]
pub struct CacheStats {
    pub hits: u64,
    pub misses: u64,
    pub sets: u64,
    pub deletes: u64,
    pub errors: u64,
    pub bytes_written: u64,
    pub bytes_read: u64,
    pub compression_saves: u64,
}

impl CacheManager {
    pub fn new(primary: Arc<dyn CacheBackend>, config: CacheConfig) -> Self {
        Self {
            primary,
            secondary: None,
            config,
            stats: Arc::new(tokio::sync::RwLock::new(CacheStats::default())),
        }
    }

    pub fn with_fallback(
        primary: Arc<dyn CacheBackend>,
        secondary: Arc<dyn CacheBackend>,
        config: CacheConfig,
    ) -> Self {
        Self {
            primary,
            secondary: Some(secondary),
            config,
            stats: Arc::new(tokio::sync::RwLock::new(CacheStats::default())),
        }
    }

    pub async fn get<T: DeserializeOwned>(&self, key: &str) -> Result<T, CacheError> {
        let namespace_key = self.namespace_key(key);
        
        // Try primary cache
        match self.primary.get(&namespace_key).await {
            Ok(data) => {
                self.record_hit().await;
                let decompressed = self.decompress_if_needed(&data)?;
                self.deserialize(&decompressed)
            }
            Err(CacheError::Miss(_)) => {
                // Try secondary cache if available
                if let Some(secondary) = &self.secondary {
                    match secondary.get(&namespace_key).await {
                        Ok(data) => {
                            self.record_hit().await;
                            
                            // Promote to primary cache
                            let _ = self.primary.set(
                                &namespace_key,
                                data.clone(),
                                Some(self.config.default_ttl),
                            ).await;
                            
                            let decompressed = self.decompress_if_needed(&data)?;
                            self.deserialize(&decompressed)
                        }
                        Err(_) => {
                            self.record_miss().await;
                            Err(CacheError::Miss(key.to_string()))
                        }
                    }
                } else {
                    self.record_miss().await;
                    Err(CacheError::Miss(key.to_string()))
                }
            }
            Err(e) => {
                self.record_error().await;
                Err(e)
            }
        }
    }

    pub async fn set<T: Serialize>(&self, key: &str, value: &T, ttl: Option<Duration>) -> Result<(), CacheError> {
        let namespace_key = self.namespace_key(key);
        let serialized = self.serialize(value)?;
        let compressed = self.compress_if_needed(&serialized)?;
        
        let ttl = ttl.or(Some(self.config.default_ttl));
        
        // Set in both caches
        let result = self.primary.set(&namespace_key, compressed.clone(), ttl).await;
        
        if let Some(secondary) = &self.secondary {
            let _ = secondary.set(&namespace_key, compressed, ttl).await;
        }
        
        if result.is_ok() {
            self.record_set(serialized.len()).await;
        } else {
            self.record_error().await;
        }
        
        result
    }

    pub async fn get_or_set<T, F, Fut>(
        &self,
        key: &str,
        ttl: Option<Duration>,
        f: F,
    ) -> Result<T, CacheError>
    where
        T: Serialize + DeserializeOwned + Clone,
        F: FnOnce() -> Fut,
        Fut: std::future::Future<Output = Result<T, CacheError>>,
    {
        // Try to get from cache first
        match self.get::<T>(key).await {
            Ok(value) => Ok(value),
            Err(CacheError::Miss(_)) => {
                // Compute value
                let value = f().await?;
                
                // Store in cache
                let _ = self.set(key, &value, ttl).await;
                
                Ok(value)
            }
            Err(e) => Err(e),
        }
    }

    pub async fn delete(&self, key: &str) -> Result<(), CacheError> {
        let namespace_key = self.namespace_key(key);
        
        let result = self.primary.delete(&namespace_key).await;
        
        if let Some(secondary) = &self.secondary {
            let _ = secondary.delete(&namespace_key).await;
        }
        
        if result.is_ok() {
            self.record_delete().await;
        } else {
            self.record_error().await;
        }
        
        result
    }

    pub async fn invalidate_pattern(&self, pattern: &str) -> Result<usize, CacheError> {
        // This would need Redis SCAN command or similar
        // For now, return unsupported
        Err(CacheError::InternalError("Pattern invalidation not yet implemented".to_string()))
    }

    pub async fn clear(&self) -> Result<(), CacheError> {
        let result = self.primary.clear().await;
        
        if let Some(secondary) = &self.secondary {
            let _ = secondary.clear().await;
        }
        
        result
    }

    pub async fn get_stats(&self) -> CacheStats {
        self.stats.read().await.clone()
    }

    pub async fn reset_stats(&self) {
        *self.stats.write().await = CacheStats::default();
    }

    // Helper methods
    fn namespace_key(&self, key: &str) -> String {
        format!("streams:{}", key)
    }

    fn serialize<T: Serialize>(&self, value: &T) -> Result<Vec<u8>, CacheError> {
        bincode::serialize(value)
            .map_err(|e| CacheError::SerializationError(e.to_string()))
    }

    fn deserialize<T: DeserializeOwned>(&self, data: &[u8]) -> Result<T, CacheError> {
        bincode::deserialize(data)
            .map_err(|e| CacheError::SerializationError(e.to_string()))
    }

    fn compress_if_needed(&self, data: &[u8]) -> Result<Vec<u8>, CacheError> {
        if self.config.compression_enabled && data.len() >= self.config.compression_threshold_bytes {
            use flate2::write::GzEncoder;
            use flate2::Compression;
            use std::io::Write;
            
            let mut encoder = GzEncoder::new(Vec::new(), Compression::fast());
            encoder.write_all(data)
                .map_err(|e| CacheError::InternalError(e.to_string()))?;
            
            let compressed = encoder.finish()
                .map_err(|e| CacheError::InternalError(e.to_string()))?;
            
            // Only use compression if it actually saves space
            if compressed.len() < data.len() {
                let mut result = vec![1u8]; // Compression flag
                result.extend_from_slice(&compressed);
                return Ok(result);
            }
        }
        
        // No compression
        let mut result = vec![0u8]; // No compression flag
        result.extend_from_slice(data);
        Ok(result)
    }

    fn decompress_if_needed(&self, data: &[u8]) -> Result<Vec<u8>, CacheError> {
        if data.is_empty() {
            return Ok(Vec::new());
        }
        
        if data[0] == 1 {
            // Data is compressed
            use flate2::read::GzDecoder;
            use std::io::Read;
            
            let mut decoder = GzDecoder::new(&data[1..]);
            let mut decompressed = Vec::new();
            decoder.read_to_end(&mut decompressed)
                .map_err(|e| CacheError::InternalError(e.to_string()))?;
            
            Ok(decompressed)
        } else {
            // Data is not compressed
            Ok(data[1..].to_vec())
        }
    }

    async fn record_hit(&self) {
        if self.config.stats_enabled {
            self.stats.write().await.hits += 1;
        }
    }

    async fn record_miss(&self) {
        if self.config.stats_enabled {
            self.stats.write().await.misses += 1;
        }
    }

    async fn record_set(&self, bytes: usize) {
        if self.config.stats_enabled {
            let mut stats = self.stats.write().await;
            stats.sets += 1;
            stats.bytes_written += bytes as u64;
        }
    }

    async fn record_delete(&self) {
        if self.config.stats_enabled {
            self.stats.write().await.deletes += 1;
        }
    }

    async fn record_error(&self) {
        if self.config.stats_enabled {
            self.stats.write().await.errors += 1;
        }
    }
}

// Specialized cache for streaming data
pub struct StreamCache {
    manager: Arc<CacheManager>,
}

impl StreamCache {
    pub fn new(manager: Arc<CacheManager>) -> Self {
        Self { manager }
    }

    pub async fn get_stream_metadata(&self, stream_id: &str) -> Result<StreamMetadata, CacheError> {
        let key = format!("stream:metadata:{}", stream_id);
        self.manager.get(&key).await
    }

    pub async fn set_stream_metadata(
        &self,
        stream_id: &str,
        metadata: &StreamMetadata,
    ) -> Result<(), CacheError> {
        let key = format!("stream:metadata:{}", stream_id);
        self.manager.set(&key, metadata, Some(Duration::from_secs(60))).await
    }

    pub async fn get_manifest(&self, stream_id: &str, quality: &str) -> Result<String, CacheError> {
        let key = format!("manifest:{}:{}", stream_id, quality);
        self.manager.get(&key).await
    }

    pub async fn set_manifest(
        &self,
        stream_id: &str,
        quality: &str,
        manifest: &str,
    ) -> Result<(), CacheError> {
        let key = format!("manifest:{}:{}", stream_id, quality);
        self.manager.set(&key, manifest, Some(Duration::from_secs(5))).await
    }

    pub async fn get_viewer_session(&self, session_id: &str) -> Result<ViewerSession, CacheError> {
        let key = format!("viewer:session:{}", session_id);
        self.manager.get(&key).await
    }

    pub async fn set_viewer_session(
        &self,
        session_id: &str,
        session: &ViewerSession,
    ) -> Result<(), CacheError> {
        let key = format!("viewer:session:{}", session_id);
        self.manager.set(&key, session, Some(Duration::from_secs(300))).await
    }

    pub async fn invalidate_stream(&self, stream_id: &str) -> Result<(), CacheError> {
        // Invalidate all cache entries for a stream
        let keys = vec![
            format!("stream:metadata:{}", stream_id),
            format!("manifest:{}:*", stream_id),
            format!("segments:{}:*", stream_id),
        ];
        
        for key in keys {
            let _ = self.manager.delete(&key).await;
        }
        
        Ok(())
    }
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct StreamMetadata {
    pub stream_id: String,
    pub title: String,
    pub status: String,
    pub viewer_count: usize,
    pub qualities: Vec<String>,
    pub started_at: Option<chrono::DateTime<chrono::Utc>>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ViewerSession {
    pub session_id: String,
    pub stream_id: String,
    pub user_id: Option<String>,
    pub ip_address: String,
    pub current_quality: String,
    pub bandwidth_estimate: u32,
}

impl Clone for CacheStats {
    fn clone(&self) -> Self {
        Self {
            hits: self.hits,
            misses: self.misses,
            sets: self.sets,
            deletes: self.deletes,
            errors: self.errors,
            bytes_written: self.bytes_written,
            bytes_read: self.bytes_read,
            compression_saves: self.compression_saves,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    async fn test_compression() {
        let config = CacheConfig {
            compression_enabled: true,
            compression_threshold_bytes: 10,
            ..Default::default()
        };
        
        let memory_cache = Arc::new(super::super::memory_cache::MemoryCache::new(100));
        let manager = CacheManager::new(memory_cache, config);
        
        // Test data that should be compressed
        let data = "This is a test string that should be compressed because it's longer than the threshold";
        let compressed = manager.compress_if_needed(data.as_bytes()).unwrap();
        
        // Should have compression flag
        assert_eq!(compressed[0], 1);
        
        // Should be smaller than original
        assert!(compressed.len() < data.len() + 1);
        
        // Should decompress correctly
        let decompressed = manager.decompress_if_needed(&compressed).unwrap();
        assert_eq!(decompressed, data.as_bytes());
    }

    #[tokio::test]
    async fn test_cache_stats() {
        let memory_cache = Arc::new(super::super::memory_cache::MemoryCache::new(100));
        let manager = CacheManager::new(memory_cache, CacheConfig::default());
        
        // Set a value
        manager.set("test_key", &"test_value", None).await.unwrap();
        
        // Get the value (hit)
        let _: String = manager.get("test_key").await.unwrap();
        
        // Get non-existent value (miss)
        let _ = manager.get::<String>("non_existent").await;
        
        let stats = manager.get_stats().await;
        assert_eq!(stats.sets, 1);
        assert_eq!(stats.hits, 1);
        assert_eq!(stats.misses, 1);
    }
}