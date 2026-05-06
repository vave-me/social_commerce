use async_trait::async_trait;
use std::collections::{HashMap, VecDeque};
use std::sync::Arc;
use std::time::{Duration, Instant};
use tokio::sync::RwLock;
use tracing::{debug, warn};

use super::cache_manager::{CacheBackend, CacheError, EvictionPolicy};

#[derive(Debug, Clone)]
struct CacheEntry {
    value: Vec<u8>,
    expires_at: Option<Instant>,
    last_accessed: Instant,
    access_count: u64,
    size_bytes: usize,
}

pub struct MemoryCache {
    data: Arc<RwLock<HashMap<String, CacheEntry>>>,
    access_order: Arc<RwLock<VecDeque<String>>>,
    max_size_bytes: usize,
    current_size: Arc<RwLock<usize>>,
    eviction_policy: EvictionPolicy,
}

impl MemoryCache {
    pub fn new(max_size_mb: usize) -> Self {
        Self::with_policy(max_size_mb, EvictionPolicy::LRU)
    }

    pub fn with_policy(max_size_mb: usize, eviction_policy: EvictionPolicy) -> Self {
        Self {
            data: Arc::new(RwLock::new(HashMap::new())),
            access_order: Arc::new(RwLock::new(VecDeque::new())),
            max_size_bytes: max_size_mb * 1024 * 1024,
            current_size: Arc::new(RwLock::new(0)),
            eviction_policy,
        }
    }

    async fn evict_if_needed(&self, required_size: usize) -> Result<(), CacheError> {
        let mut current_size = self.current_size.write().await;
        
        if *current_size + required_size <= self.max_size_bytes {
            return Ok(());
        }

        let mut data = self.data.write().await;
        let mut access_order = self.access_order.write().await;
        
        match self.eviction_policy {
            EvictionPolicy::LRU => {
                while *current_size + required_size > self.max_size_bytes && !access_order.is_empty() {
                    if let Some(key) = access_order.pop_front() {
                        if let Some(entry) = data.remove(&key) {
                            *current_size -= entry.size_bytes;
                            debug!("Evicted key {} (LRU)", key);
                        }
                    }
                }
            }
            EvictionPolicy::LFU => {
                // Find least frequently used
                let mut entries: Vec<_> = data.iter()
                    .map(|(k, v)| (k.clone(), v.access_count))
                    .collect();
                entries.sort_by_key(|e| e.1);
                
                for (key, _) in entries {
                    if *current_size + required_size <= self.max_size_bytes {
                        break;
                    }
                    
                    if let Some(entry) = data.remove(&key) {
                        *current_size -= entry.size_bytes;
                        access_order.retain(|k| k != &key);
                        debug!("Evicted key {} (LFU)", key);
                    }
                }
            }
            EvictionPolicy::FIFO => {
                while *current_size + required_size > self.max_size_bytes && !access_order.is_empty() {
                    if let Some(key) = access_order.pop_front() {
                        if let Some(entry) = data.remove(&key) {
                            *current_size -= entry.size_bytes;
                            debug!("Evicted key {} (FIFO)", key);
                        }
                    }
                }
            }
            EvictionPolicy::TTL => {
                // Remove expired entries first
                let now = Instant::now();
                let expired_keys: Vec<_> = data.iter()
                    .filter(|(_, v)| v.expires_at.map_or(false, |exp| exp < now))
                    .map(|(k, _)| k.clone())
                    .collect();
                
                for key in expired_keys {
                    if let Some(entry) = data.remove(&key) {
                        *current_size -= entry.size_bytes;
                        access_order.retain(|k| k != &key);
                    }
                }
                
                // If still not enough space, remove oldest entries
                while *current_size + required_size > self.max_size_bytes && !access_order.is_empty() {
                    if let Some(key) = access_order.pop_front() {
                        if let Some(entry) = data.remove(&key) {
                            *current_size -= entry.size_bytes;
                        }
                    }
                }
            }
        }

        if *current_size + required_size > self.max_size_bytes {
            Err(CacheError::CacheFull)
        } else {
            Ok(())
        }
    }

    async fn cleanup_expired(&self) {
        let now = Instant::now();
        let mut data = self.data.write().await;
        let mut access_order = self.access_order.write().await;
        let mut current_size = self.current_size.write().await;
        
        let expired_keys: Vec<_> = data.iter()
            .filter(|(_, v)| v.expires_at.map_or(false, |exp| exp < now))
            .map(|(k, _)| k.clone())
            .collect();
        
        for key in expired_keys {
            if let Some(entry) = data.remove(&key) {
                *current_size -= entry.size_bytes;
                access_order.retain(|k| k != &key);
                debug!("Removed expired key: {}", key);
            }
        }
    }
}

#[async_trait]
impl CacheBackend for MemoryCache {
    async fn get(&self, key: &str) -> Result<Vec<u8>, CacheError> {
        // Clean up expired entries periodically
        self.cleanup_expired().await;
        
        let mut data = self.data.write().await;
        
        match data.get_mut(key) {
            Some(entry) => {
                // Check if expired
                if let Some(expires_at) = entry.expires_at {
                    if expires_at < Instant::now() {
                        return Err(CacheError::Miss(key.to_string()));
                    }
                }
                
                // Update access info
                entry.last_accessed = Instant::now();
                entry.access_count += 1;
                
                // Update access order for LRU
                if matches!(self.eviction_policy, EvictionPolicy::LRU) {
                    let mut access_order = self.access_order.write().await;
                    access_order.retain(|k| k != key);
                    access_order.push_back(key.to_string());
                }
                
                Ok(entry.value.clone())
            }
            None => Err(CacheError::Miss(key.to_string())),
        }
    }

    async fn set(&self, key: &str, value: Vec<u8>, ttl: Option<Duration>) -> Result<(), CacheError> {
        let size_bytes = value.len() + key.len() + 64; // Approximate overhead
        
        // Check if we need to evict
        self.evict_if_needed(size_bytes).await?;
        
        let entry = CacheEntry {
            value,
            expires_at: ttl.map(|d| Instant::now() + d),
            last_accessed: Instant::now(),
            access_count: 0,
            size_bytes,
        };
        
        let mut data = self.data.write().await;
        let mut current_size = self.current_size.write().await;
        
        // Remove old entry if exists
        if let Some(old_entry) = data.remove(key) {
            *current_size -= old_entry.size_bytes;
        }
        
        // Insert new entry
        data.insert(key.to_string(), entry);
        *current_size += size_bytes;
        
        // Update access order
        let mut access_order = self.access_order.write().await;
        access_order.retain(|k| k != key);
        access_order.push_back(key.to_string());
        
        Ok(())
    }

    async fn delete(&self, key: &str) -> Result<(), CacheError> {
        let mut data = self.data.write().await;
        let mut current_size = self.current_size.write().await;
        
        if let Some(entry) = data.remove(key) {
            *current_size -= entry.size_bytes;
            
            let mut access_order = self.access_order.write().await;
            access_order.retain(|k| k != key);
        }
        
        Ok(())
    }

    async fn exists(&self, key: &str) -> Result<bool, CacheError> {
        let data = self.data.read().await;
        
        match data.get(key) {
            Some(entry) => {
                // Check if expired
                if let Some(expires_at) = entry.expires_at {
                    Ok(expires_at >= Instant::now())
                } else {
                    Ok(true)
                }
            }
            None => Ok(false),
        }
    }

    async fn expire(&self, key: &str, ttl: Duration) -> Result<(), CacheError> {
        let mut data = self.data.write().await;
        
        if let Some(entry) = data.get_mut(key) {
            entry.expires_at = Some(Instant::now() + ttl);
            Ok(())
        } else {
            Err(CacheError::Miss(key.to_string()))
        }
    }

    async fn ttl(&self, key: &str) -> Result<Option<Duration>, CacheError> {
        let data = self.data.read().await;
        
        match data.get(key) {
            Some(entry) => {
                match entry.expires_at {
                    Some(expires_at) => {
                        let now = Instant::now();
                        if expires_at > now {
                            Ok(Some(expires_at - now))
                        } else {
                            Ok(None)
                        }
                    }
                    None => Ok(None),
                }
            }
            None => Err(CacheError::Miss(key.to_string())),
        }
    }

    async fn clear(&self) -> Result<(), CacheError> {
        let mut data = self.data.write().await;
        let mut access_order = self.access_order.write().await;
        let mut current_size = self.current_size.write().await;
        
        data.clear();
        access_order.clear();
        *current_size = 0;
        
        Ok(())
    }

    async fn size(&self) -> Result<usize, CacheError> {
        let data = self.data.read().await;
        Ok(data.len())
    }
}

// Additional statistics
impl MemoryCache {
    pub async fn get_stats(&self) -> MemoryCacheStats {
        let data = self.data.read().await;
        let current_size = self.current_size.read().await;
        
        let total_entries = data.len();
        let expired_entries = data.values()
            .filter(|e| e.expires_at.map_or(false, |exp| exp < Instant::now()))
            .count();
        
        let total_access_count: u64 = data.values()
            .map(|e| e.access_count)
            .sum();
        
        MemoryCacheStats {
            total_entries,
            expired_entries,
            total_size_bytes: *current_size,
            max_size_bytes: self.max_size_bytes,
            total_access_count,
            eviction_policy: self.eviction_policy.clone(),
        }
    }
}

#[derive(Debug, Clone)]
pub struct MemoryCacheStats {
    pub total_entries: usize,
    pub expired_entries: usize,
    pub total_size_bytes: usize,
    pub max_size_bytes: usize,
    pub total_access_count: u64,
    pub eviction_policy: EvictionPolicy,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    async fn test_memory_cache_basic() {
        let cache = MemoryCache::new(1); // 1MB max
        
        // Test set and get
        cache.set("key1", b"value1".to_vec(), None).await.unwrap();
        let value = cache.get("key1").await.unwrap();
        assert_eq!(value, b"value1");
        
        // Test exists
        assert!(cache.exists("key1").await.unwrap());
        assert!(!cache.exists("key2").await.unwrap());
        
        // Test delete
        cache.delete("key1").await.unwrap();
        assert!(!cache.exists("key1").await.unwrap());
    }

    #[tokio::test]
    async fn test_memory_cache_expiration() {
        let cache = MemoryCache::new(1);
        
        // Set with TTL
        cache.set("key1", b"value1".to_vec(), Some(Duration::from_millis(100))).await.unwrap();
        
        // Should exist immediately
        assert!(cache.exists("key1").await.unwrap());
        
        // Wait for expiration
        tokio::time::sleep(Duration::from_millis(150)).await;
        
        // Should be expired
        assert!(!cache.exists("key1").await.unwrap());
        assert!(cache.get("key1").await.is_err());
    }

    #[tokio::test]
    async fn test_memory_cache_eviction() {
        let cache = MemoryCache::new(1); // 1MB max
        
        // Fill cache with large values
        let large_value = vec![0u8; 100_000]; // 100KB
        
        for i in 0..15 {
            let key = format!("key{}", i);
            cache.set(&key, large_value.clone(), None).await.unwrap();
        }
        
        // Cache should have evicted some entries
        let stats = cache.get_stats().await;
        assert!(stats.total_entries < 15);
        assert!(stats.total_size_bytes <= stats.max_size_bytes);
    }

    #[tokio::test]
    async fn test_lru_eviction() {
        let cache = MemoryCache::with_policy(1, EvictionPolicy::LRU);
        
        // Add entries
        for i in 0..5 {
            let key = format!("key{}", i);
            let value = vec![0u8; 200_000]; // 200KB each
            cache.set(&key, value, None).await.unwrap();
        }
        
        // Access key1 and key2 to make them recently used
        let _ = cache.get("key1").await;
        let _ = cache.get("key2").await;
        
        // Add another large entry
        cache.set("key5", vec![0u8; 200_000], None).await.unwrap();
        
        // key0 should be evicted (least recently used)
        assert!(!cache.exists("key0").await.unwrap());
        
        // key1 and key2 should still exist (recently used)
        assert!(cache.exists("key1").await.unwrap() || cache.exists("key2").await.unwrap());
    }
}