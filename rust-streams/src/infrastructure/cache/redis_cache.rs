use async_trait::async_trait;
use redis::{aio::ConnectionManager, AsyncCommands, RedisError};
use std::time::Duration;
use tracing::{debug, warn, error};

use super::cache_manager::{CacheBackend, CacheError};

pub struct RedisCache {
    connection: ConnectionManager,
    key_prefix: String,
}

impl RedisCache {
    pub async fn new(redis_url: &str, key_prefix: Option<String>) -> Result<Self, CacheError> {
        let client = redis::Client::open(redis_url)
            .map_err(|e| CacheError::ConnectionError(e.to_string()))?;
        
        let connection = ConnectionManager::new(client).await
            .map_err(|e| CacheError::ConnectionError(e.to_string()))?;
        
        Ok(Self {
            connection,
            key_prefix: key_prefix.unwrap_or_else(|| "rust_streams".to_string()),
        })
    }

    fn full_key(&self, key: &str) -> String {
        format!("{}:{}", self.key_prefix, key)
    }
}

#[async_trait]
impl CacheBackend for RedisCache {
    async fn get(&self, key: &str) -> Result<Vec<u8>, CacheError> {
        let full_key = self.full_key(key);
        debug!("Redis GET: {}", full_key);
        
        let mut conn = self.connection.clone();
        match conn.get::<_, Vec<u8>>(&full_key).await {
            Ok(data) => Ok(data),
            Err(e) => {
                if e.kind() == redis::ErrorKind::TypeError {
                    // Key doesn't exist
                    Err(CacheError::Miss(key.to_string()))
                } else {
                    error!("Redis GET error: {}", e);
                    Err(CacheError::InternalError(e.to_string()))
                }
            }
        }
    }

    async fn set(&self, key: &str, value: Vec<u8>, ttl: Option<Duration>) -> Result<(), CacheError> {
        let full_key = self.full_key(key);
        debug!("Redis SET: {} ({}bytes, ttl={:?})", full_key, value.len(), ttl);
        
        let mut conn = self.connection.clone();
        
        if let Some(ttl) = ttl {
            conn.set_ex(&full_key, value, ttl.as_secs() as usize).await
                .map_err(|e| {
                    error!("Redis SET error: {}", e);
                    CacheError::InternalError(e.to_string())
                })
        } else {
            conn.set(&full_key, value).await
                .map_err(|e| {
                    error!("Redis SET error: {}", e);
                    CacheError::InternalError(e.to_string())
                })
        }
    }

    async fn delete(&self, key: &str) -> Result<(), CacheError> {
        let full_key = self.full_key(key);
        debug!("Redis DEL: {}", full_key);
        
        let mut conn = self.connection.clone();
        conn.del(&full_key).await
            .map_err(|e| {
                error!("Redis DEL error: {}", e);
                CacheError::InternalError(e.to_string())
            })
    }

    async fn exists(&self, key: &str) -> Result<bool, CacheError> {
        let full_key = self.full_key(key);
        
        let mut conn = self.connection.clone();
        conn.exists(&full_key).await
            .map_err(|e| CacheError::InternalError(e.to_string()))
    }

    async fn expire(&self, key: &str, ttl: Duration) -> Result<(), CacheError> {
        let full_key = self.full_key(key);
        debug!("Redis EXPIRE: {} {:?}", full_key, ttl);
        
        let mut conn = self.connection.clone();
        conn.expire(&full_key, ttl.as_secs() as usize).await
            .map_err(|e| CacheError::InternalError(e.to_string()))?;
        Ok(())
    }

    async fn ttl(&self, key: &str) -> Result<Option<Duration>, CacheError> {
        let full_key = self.full_key(key);
        
        let mut conn = self.connection.clone();
        let ttl: i64 = conn.ttl(&full_key).await
            .map_err(|e| CacheError::InternalError(e.to_string()))?;
        
        if ttl < 0 {
            Ok(None) // Key doesn't exist or has no expiry
        } else {
            Ok(Some(Duration::from_secs(ttl as u64)))
        }
    }

    async fn clear(&self) -> Result<(), CacheError> {
        warn!("Redis FLUSHDB requested - clearing all keys with prefix {}", self.key_prefix);
        
        let mut conn = self.connection.clone();
        
        // Use SCAN to find and delete all keys with our prefix
        let pattern = format!("{}:*", self.key_prefix);
        let keys: Vec<String> = conn.scan_match(&pattern).await
            .map_err(|e| CacheError::InternalError(e.to_string()))?;
        
        if !keys.is_empty() {
            conn.del(keys).await
                .map_err(|e| CacheError::InternalError(e.to_string()))?;
        }
        
        Ok(())
    }

    async fn size(&self) -> Result<usize, CacheError> {
        let mut conn = self.connection.clone();
        
        // Count keys with our prefix
        let pattern = format!("{}:*", self.key_prefix);
        let keys: Vec<String> = conn.scan_match(&pattern).await
            .map_err(|e| CacheError::InternalError(e.to_string()))?;
        
        Ok(keys.len())
    }
}

// Extended Redis operations for advanced caching patterns
impl RedisCache {
    pub async fn increment(&mut self, key: &str, delta: i64) -> Result<i64, CacheError> {
        let full_key = self.full_key(key);
        
        self.connection.incr(&full_key, delta).await
            .map_err(|e| CacheError::InternalError(e.to_string()))
    }

    pub async fn hash_get(&mut self, key: &str, field: &str) -> Result<Vec<u8>, CacheError> {
        let full_key = self.full_key(key);
        
        match self.connection.hget::<_, _, Vec<u8>>(&full_key, field).await {
            Ok(data) => Ok(data),
            Err(e) => {
                if e.kind() == redis::ErrorKind::TypeError {
                    Err(CacheError::Miss(format!("{}:{}", key, field)))
                } else {
                    Err(CacheError::InternalError(e.to_string()))
                }
            }
        }
    }

    pub async fn hash_set(&mut self, key: &str, field: &str, value: Vec<u8>) -> Result<(), CacheError> {
        let full_key = self.full_key(key);
        
        self.connection.hset(&full_key, field, value).await
            .map_err(|e| CacheError::InternalError(e.to_string()))
    }

    pub async fn list_push(&mut self, key: &str, value: Vec<u8>) -> Result<(), CacheError> {
        let full_key = self.full_key(key);
        
        self.connection.lpush(&full_key, value).await
            .map_err(|e| CacheError::InternalError(e.to_string()))
    }

    pub async fn list_pop(&mut self, key: &str) -> Result<Option<Vec<u8>>, CacheError> {
        let full_key = self.full_key(key);
        
        self.connection.rpop(&full_key, None).await
            .map_err(|e| CacheError::InternalError(e.to_string()))
    }

    pub async fn set_add(&mut self, key: &str, member: Vec<u8>) -> Result<(), CacheError> {
        let full_key = self.full_key(key);
        
        self.connection.sadd(&full_key, member).await
            .map_err(|e| CacheError::InternalError(e.to_string()))?;
        Ok(())
    }

    pub async fn set_members(&mut self, key: &str) -> Result<Vec<Vec<u8>>, CacheError> {
        let full_key = self.full_key(key);
        
        self.connection.smembers(&full_key).await
            .map_err(|e| CacheError::InternalError(e.to_string()))
    }

    pub async fn sorted_set_add(&mut self, key: &str, member: Vec<u8>, score: f64) -> Result<(), CacheError> {
        let full_key = self.full_key(key);
        
        self.connection.zadd(&full_key, member, score).await
            .map_err(|e| CacheError::InternalError(e.to_string()))?;
        Ok(())
    }

    pub async fn sorted_set_range(&mut self, key: &str, start: isize, stop: isize) -> Result<Vec<Vec<u8>>, CacheError> {
        let full_key = self.full_key(key);
        
        self.connection.zrange(&full_key, start, stop).await
            .map_err(|e| CacheError::InternalError(e.to_string()))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    #[ignore] // Requires Redis to be running
    async fn test_redis_operations() {
        let cache = RedisCache::new("redis://localhost:6379", Some("test".to_string()))
            .await
            .unwrap();

        // Test set and get
        cache.set("test_key", b"test_value".to_vec(), Some(Duration::from_secs(60)))
            .await
            .unwrap();

        let value = cache.get("test_key").await.unwrap();
        assert_eq!(value, b"test_value");

        // Test exists
        assert!(cache.exists("test_key").await.unwrap());
        assert!(!cache.exists("non_existent").await.unwrap());

        // Test TTL
        let ttl = cache.ttl("test_key").await.unwrap();
        assert!(ttl.is_some());

        // Test delete
        cache.delete("test_key").await.unwrap();
        assert!(!cache.exists("test_key").await.unwrap());
    }
}