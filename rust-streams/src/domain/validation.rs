use std::net::IpAddr;
use url::Url;
use regex::Regex;
use once_cell::sync::Lazy;

use crate::domain::errors::DomainError;

static URL_REGEX: Lazy<Regex> = Lazy::new(|| {
    Regex::new(r"^https?://[a-zA-Z0-9\-._~:/?#[\]@!$&'()*+,;=]+$").unwrap()
});

static EMAIL_REGEX: Lazy<Regex> = Lazy::new(|| {
    Regex::new(r"^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$").unwrap()
});

static STREAM_KEY_REGEX: Lazy<Regex> = Lazy::new(|| {
    Regex::new(r"^[a-zA-Z0-9\-_]{8,64}$").unwrap()
});

pub struct Validator;

impl Validator {
    pub fn validate_title(title: &str) -> Result<(), DomainError> {
        if title.is_empty() {
            return Err(DomainError::ValidationError {
                field: "title".to_string(),
                message: "Title cannot be empty".to_string(),
            });
        }
        
        if title.len() > 500 {
            return Err(DomainError::ValidationError {
                field: "title".to_string(),
                message: "Title cannot exceed 500 characters".to_string(),
            });
        }
        
        // Check for invalid characters
        if title.contains('\0') || title.contains('\r') {
            return Err(DomainError::ValidationError {
                field: "title".to_string(),
                message: "Title contains invalid characters".to_string(),
            });
        }
        
        Ok(())
    }
    
    pub fn validate_url(url: &str) -> Result<(), DomainError> {
        if url.is_empty() {
            return Err(DomainError::ValidationError {
                field: "url".to_string(),
                message: "URL cannot be empty".to_string(),
            });
        }
        
        // Parse URL
        let parsed = Url::parse(url).map_err(|_| DomainError::ValidationError {
            field: "url".to_string(),
            message: "Invalid URL format".to_string(),
        })?;
        
        // Check scheme
        if parsed.scheme() != "http" && parsed.scheme() != "https" && 
           parsed.scheme() != "rtmp" && parsed.scheme() != "srt" {
            return Err(DomainError::ValidationError {
                field: "url".to_string(),
                message: "URL must use http, https, rtmp, or srt protocol".to_string(),
            });
        }
        
        // Security check - prevent SSRF attacks
        if let Some(host) = parsed.host_str() {
            if Self::is_private_ip(host) {
                return Err(DomainError::ValidationError {
                    field: "url".to_string(),
                    message: "URL points to private/internal network".to_string(),
                });
            }
            
            // Block metadata endpoints
            if host.contains("169.254.169.254") || host.contains("metadata") {
                return Err(DomainError::ValidationError {
                    field: "url".to_string(),
                    message: "URL points to blocked endpoint".to_string(),
                });
            }
        }
        
        Ok(())
    }
    
    pub fn validate_stream_key(key: &str) -> Result<(), DomainError> {
        if !STREAM_KEY_REGEX.is_match(key) {
            return Err(DomainError::ValidationError {
                field: "stream_key".to_string(),
                message: "Stream key must be 8-64 characters and contain only alphanumeric, hyphen, or underscore".to_string(),
            });
        }
        Ok(())
    }
    
    pub fn validate_email(email: &str) -> Result<(), DomainError> {
        if !EMAIL_REGEX.is_match(email) {
            return Err(DomainError::ValidationError {
                field: "email".to_string(),
                message: "Invalid email format".to_string(),
            });
        }
        Ok(())
    }
    
    pub fn validate_duration(seconds: u64) -> Result<(), DomainError> {
        const MAX_DURATION: u64 = 14_400; // 4 hours
        
        if seconds == 0 {
            return Err(DomainError::ValidationError {
                field: "duration".to_string(),
                message: "Duration must be greater than 0".to_string(),
            });
        }
        
        if seconds > MAX_DURATION {
            return Err(DomainError::ValidationError {
                field: "duration".to_string(),
                message: format!("Duration cannot exceed {} seconds", MAX_DURATION),
            });
        }
        
        Ok(())
    }
    
    pub fn validate_file_size(bytes: u64) -> Result<(), DomainError> {
        const MAX_FILE_SIZE: u64 = 10_737_418_240; // 10 GB
        
        if bytes == 0 {
            return Err(DomainError::ValidationError {
                field: "file_size".to_string(),
                message: "File size must be greater than 0".to_string(),
            });
        }
        
        if bytes > MAX_FILE_SIZE {
            return Err(DomainError::ValidationError {
                field: "file_size".to_string(),
                message: format!("File size cannot exceed {} bytes", MAX_FILE_SIZE),
            });
        }
        
        Ok(())
    }
    
    pub fn validate_bitrate(bitrate: u32) -> Result<(), DomainError> {
        const MIN_BITRATE: u32 = 100_000; // 100 kbps
        const MAX_BITRATE: u32 = 50_000_000; // 50 Mbps
        
        if bitrate < MIN_BITRATE {
            return Err(DomainError::ValidationError {
                field: "bitrate".to_string(),
                message: format!("Bitrate must be at least {} bps", MIN_BITRATE),
            });
        }
        
        if bitrate > MAX_BITRATE {
            return Err(DomainError::ValidationError {
                field: "bitrate".to_string(),
                message: format!("Bitrate cannot exceed {} bps", MAX_BITRATE),
            });
        }
        
        Ok(())
    }
    
    pub fn validate_resolution(width: u32, height: u32) -> Result<(), DomainError> {
        const MAX_WIDTH: u32 = 7680; // 8K
        const MAX_HEIGHT: u32 = 4320; // 8K
        
        if width == 0 || height == 0 {
            return Err(DomainError::ValidationError {
                field: "resolution".to_string(),
                message: "Resolution dimensions must be greater than 0".to_string(),
            });
        }
        
        if width > MAX_WIDTH || height > MAX_HEIGHT {
            return Err(DomainError::ValidationError {
                field: "resolution".to_string(),
                message: format!("Resolution cannot exceed {}x{}", MAX_WIDTH, MAX_HEIGHT),
            });
        }
        
        // Check aspect ratio
        let aspect_ratio = width as f32 / height as f32;
        if aspect_ratio < 0.5 || aspect_ratio > 3.0 {
            return Err(DomainError::ValidationError {
                field: "resolution".to_string(),
                message: "Invalid aspect ratio".to_string(),
            });
        }
        
        Ok(())
    }
    
    pub fn validate_price(amount: i64, currency: &str) -> Result<(), DomainError> {
        if amount < 0 {
            return Err(DomainError::ValidationError {
                field: "price".to_string(),
                message: "Price cannot be negative".to_string(),
            });
        }
        
        const MAX_PRICE: i64 = 1_000_000_00; // $10,000 in cents
        if amount > MAX_PRICE {
            return Err(DomainError::ValidationError {
                field: "price".to_string(),
                message: "Price exceeds maximum allowed".to_string(),
            });
        }
        
        // Validate currency code
        const VALID_CURRENCIES: &[&str] = &["USD", "EUR", "GBP", "JPY", "CAD", "AUD"];
        if !VALID_CURRENCIES.contains(&currency) {
            return Err(DomainError::ValidationError {
                field: "currency".to_string(),
                message: format!("Invalid currency code: {}", currency),
            });
        }
        
        Ok(())
    }
    
    fn is_private_ip(host: &str) -> bool {
        if let Ok(ip) = host.parse::<IpAddr>() {
            match ip {
                IpAddr::V4(ipv4) => {
                    ipv4.is_private() ||
                    ipv4.is_loopback() ||
                    ipv4.is_link_local() ||
                    ipv4.is_unspecified()
                }
                IpAddr::V6(ipv6) => {
                    ipv6.is_loopback() ||
                    ipv6.is_unspecified()
                }
            }
        } else {
            // Check for localhost and internal hostnames
            host == "localhost" ||
            host.ends_with(".local") ||
            host.ends_with(".internal") ||
            host.starts_with("10.") ||
            host.starts_with("192.168.") ||
            host.starts_with("172.")
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    
    #[test]
    fn test_validate_title() {
        assert!(Validator::validate_title("Valid Title").is_ok());
        assert!(Validator::validate_title("").is_err());
        assert!(Validator::validate_title(&"a".repeat(501)).is_err());
        assert!(Validator::validate_title("Title\0with\rnull").is_err());
    }
    
    #[test]
    fn test_validate_url() {
        assert!(Validator::validate_url("https://example.com/stream").is_ok());
        assert!(Validator::validate_url("rtmp://stream.example.com/live").is_ok());
        assert!(Validator::validate_url("").is_err());
        assert!(Validator::validate_url("invalid-url").is_err());
        assert!(Validator::validate_url("http://localhost/stream").is_err());
        assert!(Validator::validate_url("http://192.168.1.1/stream").is_err());
        assert!(Validator::validate_url("http://169.254.169.254/latest").is_err());
    }
    
    #[test]
    fn test_validate_stream_key() {
        assert!(Validator::validate_stream_key("valid-key-123").is_ok());
        assert!(Validator::validate_stream_key("short").is_err());
        assert!(Validator::validate_stream_key(&"a".repeat(65)).is_err());
        assert!(Validator::validate_stream_key("invalid key!").is_err());
    }
    
    #[test]
    fn test_validate_resolution() {
        assert!(Validator::validate_resolution(1920, 1080).is_ok());
        assert!(Validator::validate_resolution(3840, 2160).is_ok());
        assert!(Validator::validate_resolution(0, 1080).is_err());
        assert!(Validator::validate_resolution(10000, 10000).is_err());
        assert!(Validator::validate_resolution(100, 1000).is_err()); // Bad aspect ratio
    }
}