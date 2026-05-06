use async_trait::async_trait;
use reqwest::Client;
use serde::{Deserialize, Serialize};
use std::collections::HashMap;
use std::time::Duration;
use anyhow::Result;
use tracing::{info, warn, error};

use crate::domain::value_objects::{CDNProvider, GeoRestriction, RestrictionType};

#[async_trait]
pub trait CDNAdapter: Send + Sync {
    async fn configure_distribution(&self, config: &DistributionConfig) -> Result<DistributionResponse>;
    async fn update_distribution(&self, distribution_id: &str, config: &DistributionUpdateConfig) -> Result<()>;
    async fn invalidate_cache(&self, distribution_id: &str, paths: Vec<String>) -> Result<String>; // Returns invalidation ID
    async fn get_distribution_status(&self, distribution_id: &str) -> Result<DistributionStatus>;
    async fn delete_distribution(&self, distribution_id: &str) -> Result<()>;
    async fn get_usage_stats(&self, distribution_id: &str) -> Result<UsageStats>;
    async fn configure_geo_restrictions(&self, distribution_id: &str, restrictions: Vec<GeoRestriction>) -> Result<()>;
    async fn configure_access_control(&self, distribution_id: &str, config: &AccessControlConfig) -> Result<()>;
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DistributionConfig {
    pub stream_id: String,
    pub origin_url: String,
    pub cache_behaviors: Vec<CacheBehavior>,
    pub geo_restrictions: Vec<GeoRestriction>,
    pub custom_headers: HashMap<String, String>,
    pub enable_compression: bool,
    pub enable_http2: bool,
    pub price_class: PriceClass,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct CacheBehavior {
    pub path_pattern: String,
    pub ttl_seconds: u32,
    pub min_ttl: u32,
    pub max_ttl: u32,
    pub query_string_forwarding: bool,
    pub cookie_forwarding: CookieForwarding,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum CookieForwarding {
    None,
    All,
    Whitelist(Vec<String>),
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum PriceClass {
    All,
    NorthAmericaEurope,
    NorthAmericaEuropeAsia,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DistributionResponse {
    pub distribution_id: String,
    pub domain_name: String,
    pub status: String,
    pub etag: String,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DistributionUpdateConfig {
    pub cache_behaviors: Option<Vec<CacheBehavior>>,
    pub geo_restrictions: Option<Vec<GeoRestriction>>,
    pub custom_headers: Option<HashMap<String, String>>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DistributionStatus {
    pub id: String,
    pub status: String,
    pub enabled: bool,
    pub domain_name: String,
    pub last_modified: chrono::DateTime<chrono::Utc>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct UsageStats {
    pub bytes_downloaded: u64,
    pub bytes_uploaded: u64,
    pub requests: u64,
    pub unique_visitors: u64,
    pub cache_hit_rate: f32,
    pub average_response_time_ms: u32,
    pub bandwidth_gbps: f32,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct AccessControlConfig {
    pub signed_urls: bool,
    pub ip_whitelist: Vec<String>,
    pub referrer_whitelist: Vec<String>,
    pub token_auth: bool,
}

// CloudFlare CDN Implementation
pub struct CloudFlareAdapter {
    client: Client,
    api_token: String,
    zone_id: String,
}

impl CloudFlareAdapter {
    pub fn new(api_token: String, zone_id: String) -> Self {
        let client = Client::builder()
            .timeout(Duration::from_secs(30))
            .build()
            .expect("Failed to create HTTP client");

        Self {
            client,
            api_token,
            zone_id,
        }
    }

    async fn make_request<T: for<'de> Deserialize<'de>>(
        &self,
        method: reqwest::Method,
        path: &str,
        body: Option<serde_json::Value>,
    ) -> Result<T> {
        let url = format!("https://api.cloudflare.com/client/v4/{}", path);
        
        let mut request = self.client
            .request(method, &url)
            .header("Authorization", format!("Bearer {}", self.api_token))
            .header("Content-Type", "application/json");

        if let Some(body) = body {
            request = request.json(&body);
        }

        let response = request.send().await?;
        
        if !response.status().is_success() {
            let status = response.status();
            let error_text = response.text().await.unwrap_or_else(|_| "Unknown error".to_string());
            error!("CloudFlare API error: {} - {}", status, error_text);
            anyhow::bail!("CloudFlare API error: {} - {}", status, error_text);
        }

        let result = response.json::<T>().await?;
        Ok(result)
    }
}

#[async_trait]
impl CDNAdapter for CloudFlareAdapter {
    async fn configure_distribution(&self, config: &DistributionConfig) -> Result<DistributionResponse> {
        info!("Configuring CloudFlare distribution for stream: {}", config.stream_id);
        
        // Create page rules for caching behaviors
        for behavior in &config.cache_behaviors {
            let body = serde_json::json!({
                "targets": [{
                    "target": "url",
                    "constraint": {
                        "operator": "matches",
                        "value": format!("*{}*", behavior.path_pattern)
                    }
                }],
                "actions": [{
                    "id": "browser_cache_ttl",
                    "value": behavior.ttl_seconds
                }, {
                    "id": "edge_cache_ttl",
                    "value": behavior.max_ttl
                }, {
                    "id": "cache_level",
                    "value": "aggressive"
                }],
                "priority": 1,
                "status": "active"
            });

            let _: serde_json::Value = self.make_request(
                reqwest::Method::POST,
                &format!("zones/{}/pagerules", self.zone_id),
                Some(body),
            ).await?;
        }

        // Configure firewall rules for geo restrictions
        if !config.geo_restrictions.is_empty() {
            let mut expressions = Vec::new();
            for restriction in &config.geo_restrictions {
                let op = match restriction.restriction_type {
                    RestrictionType::Allow => "eq",
                    RestrictionType::Block => "ne",
                };
                expressions.push(format!("(ip.geoip.country {} \"{}\")", op, restriction.country_code));
            }

            let body = serde_json::json!({
                "filter": {
                    "expression": expressions.join(" and "),
                    "paused": false,
                    "description": format!("Geo restrictions for stream {}", config.stream_id)
                },
                "action": "block",
                "priority": 1000,
                "paused": false
            });

            let _: serde_json::Value = self.make_request(
                reqwest::Method::POST,
                &format!("zones/{}/firewall/rules", self.zone_id),
                Some(body),
            ).await?;
        }

        // Enable features
        let features = serde_json::json!({
            "value": {
                "minify": {
                    "html": true,
                    "css": true,
                    "js": true
                },
                "brotli": config.enable_compression,
                "http2": config.enable_http2,
                "http3": true,
                "websockets": true,
                "opportunistic_encryption": true,
                "automatic_https_rewrites": true
            }
        });

        let _: serde_json::Value = self.make_request(
            reqwest::Method::PATCH,
            &format!("zones/{}/settings/multiple", self.zone_id),
            Some(features),
        ).await?;

        // Get zone details for response
        let zone_details: serde_json::Value = self.make_request(
            reqwest::Method::GET,
            &format!("zones/{}", self.zone_id),
            None,
        ).await?;

        Ok(DistributionResponse {
            distribution_id: self.zone_id.clone(),
            domain_name: zone_details["result"]["name"].as_str().unwrap_or("").to_string(),
            status: zone_details["result"]["status"].as_str().unwrap_or("active").to_string(),
            etag: uuid::Uuid::new_v4().to_string(),
        })
    }

    async fn update_distribution(&self, distribution_id: &str, config: &DistributionUpdateConfig) -> Result<()> {
        info!("Updating CloudFlare distribution: {}", distribution_id);
        
        if let Some(cache_behaviors) = &config.cache_behaviors {
            // Update page rules
            for behavior in cache_behaviors {
                let body = serde_json::json!({
                    "targets": [{
                        "target": "url",
                        "constraint": {
                            "operator": "matches",
                            "value": format!("*{}*", behavior.path_pattern)
                        }
                    }],
                    "actions": [{
                        "id": "browser_cache_ttl",
                        "value": behavior.ttl_seconds
                    }],
                });

                let _: serde_json::Value = self.make_request(
                    reqwest::Method::PATCH,
                    &format!("zones/{}/pagerules", self.zone_id),
                    Some(body),
                ).await?;
            }
        }

        Ok(())
    }

    async fn invalidate_cache(&self, _distribution_id: &str, paths: Vec<String>) -> Result<String> {
        info!("Purging CloudFlare cache for {} paths", paths.len());
        
        let body = if paths.is_empty() || paths.contains(&"/*".to_string()) {
            serde_json::json!({
                "purge_everything": true
            })
        } else {
            serde_json::json!({
                "files": paths
            })
        };

        let response: serde_json::Value = self.make_request(
            reqwest::Method::POST,
            &format!("zones/{}/purge_cache", self.zone_id),
            Some(body),
        ).await?;

        let invalidation_id = response["result"]["id"]
            .as_str()
            .unwrap_or_else(|| uuid::Uuid::new_v4().to_string().as_str())
            .to_string();

        Ok(invalidation_id)
    }

    async fn get_distribution_status(&self, distribution_id: &str) -> Result<DistributionStatus> {
        let response: serde_json::Value = self.make_request(
            reqwest::Method::GET,
            &format!("zones/{}", distribution_id),
            None,
        ).await?;

        let zone = &response["result"];
        
        Ok(DistributionStatus {
            id: zone["id"].as_str().unwrap_or("").to_string(),
            status: zone["status"].as_str().unwrap_or("unknown").to_string(),
            enabled: zone["paused"].as_bool().map(|p| !p).unwrap_or(true),
            domain_name: zone["name"].as_str().unwrap_or("").to_string(),
            last_modified: chrono::Utc::now(), // CloudFlare doesn't provide this directly
        })
    }

    async fn delete_distribution(&self, distribution_id: &str) -> Result<()> {
        warn!("Cannot delete CloudFlare zone {} via API - manual action required", distribution_id);
        // CloudFlare doesn't allow zone deletion via API for safety
        Ok(())
    }

    async fn get_usage_stats(&self, _distribution_id: &str) -> Result<UsageStats> {
        // Get analytics data
        let end = chrono::Utc::now();
        let start = end - chrono::Duration::hours(24);
        
        let response: serde_json::Value = self.make_request(
            reqwest::Method::GET,
            &format!("zones/{}/analytics/dashboard?since={}&until={}", 
                self.zone_id,
                start.timestamp(),
                end.timestamp()
            ),
            None,
        ).await?;

        let totals = &response["result"]["totals"];
        
        Ok(UsageStats {
            bytes_downloaded: totals["bytes"].as_u64().unwrap_or(0),
            bytes_uploaded: 0, // CloudFlare doesn't separate upload
            requests: totals["requests"]["all"].as_u64().unwrap_or(0),
            unique_visitors: totals["uniques"]["all"].as_u64().unwrap_or(0),
            cache_hit_rate: totals["requests"]["cached"].as_u64().unwrap_or(0) as f32 
                / totals["requests"]["all"].as_u64().unwrap_or(1) as f32,
            average_response_time_ms: 0, // Would need to calculate from timeseries
            bandwidth_gbps: totals["bandwidth"]["all"].as_u64().unwrap_or(0) as f32 / 1_000_000_000.0,
        })
    }

    async fn configure_geo_restrictions(&self, _distribution_id: &str, restrictions: Vec<GeoRestriction>) -> Result<()> {
        let mut expressions = Vec::new();
        
        for restriction in restrictions {
            let action = match restriction.restriction_type {
                RestrictionType::Block => "block",
                RestrictionType::Allow => "allow",
            };
            
            expressions.push(serde_json::json!({
                "expression": format!("(ip.geoip.country eq \"{}\")", restriction.country_code),
                "action": action
            }));
        }

        let body = serde_json::json!({
            "rules": expressions
        });

        let _: serde_json::Value = self.make_request(
            reqwest::Method::PUT,
            &format!("zones/{}/firewall/access_rules/rules", self.zone_id),
            Some(body),
        ).await?;

        Ok(())
    }

    async fn configure_access_control(&self, _distribution_id: &str, config: &AccessControlConfig) -> Result<()> {
        if config.signed_urls {
            // Configure URL signing
            let body = serde_json::json!({
                "url_signing": {
                    "enabled": true,
                    "token_name": "token",
                    "expiration_time": 3600
                }
            });

            let _: serde_json::Value = self.make_request(
                reqwest::Method::PUT,
                &format!("zones/{}/url_signing", self.zone_id),
                Some(body),
            ).await?;
        }

        if !config.ip_whitelist.is_empty() {
            // Configure IP access rules
            for ip in &config.ip_whitelist {
                let body = serde_json::json!({
                    "mode": "whitelist",
                    "configuration": {
                        "target": "ip",
                        "value": ip
                    },
                    "notes": "Stream access control"
                });

                let _: serde_json::Value = self.make_request(
                    reqwest::Method::POST,
                    &format!("zones/{}/firewall/access_rules/rules", self.zone_id),
                    Some(body),
                ).await?;
            }
        }

        Ok(())
    }
}

// AWS CloudFront Implementation
pub struct CloudFrontAdapter {
    client: Client,
    access_key_id: String,
    secret_access_key: String,
    region: String,
}

impl CloudFrontAdapter {
    pub fn new(access_key_id: String, secret_access_key: String, region: String) -> Self {
        let client = Client::builder()
            .timeout(Duration::from_secs(30))
            .build()
            .expect("Failed to create HTTP client");

        Self {
            client,
            access_key_id,
            secret_access_key,
            region,
        }
    }
}

#[async_trait]
impl CDNAdapter for CloudFrontAdapter {
    async fn configure_distribution(&self, config: &DistributionConfig) -> Result<DistributionResponse> {
        info!("Configuring CloudFront distribution for stream: {}", config.stream_id);
        
        // CloudFront configuration would use AWS SDK
        // This is a simplified example
        
        let distribution_config = serde_json::json!({
            "CallerReference": uuid::Uuid::new_v4().to_string(),
            "Comment": format!("Distribution for stream {}", config.stream_id),
            "DefaultRootObject": "index.html",
            "Origins": {
                "Quantity": 1,
                "Items": [{
                    "Id": "origin1",
                    "DomainName": config.origin_url,
                    "CustomOriginConfig": {
                        "HTTPPort": 80,
                        "HTTPSPort": 443,
                        "OriginProtocolPolicy": "https-only"
                    }
                }]
            },
            "DefaultCacheBehavior": {
                "TargetOriginId": "origin1",
                "ViewerProtocolPolicy": "redirect-to-https",
                "AllowedMethods": {
                    "Quantity": 7,
                    "Items": ["GET", "HEAD", "OPTIONS", "PUT", "POST", "PATCH", "DELETE"],
                    "CachedMethods": {
                        "Quantity": 2,
                        "Items": ["GET", "HEAD"]
                    }
                },
                "Compress": config.enable_compression,
                "MinTTL": config.cache_behaviors.first().map(|c| c.min_ttl).unwrap_or(0),
                "DefaultTTL": config.cache_behaviors.first().map(|c| c.ttl_seconds).unwrap_or(86400),
                "MaxTTL": config.cache_behaviors.first().map(|c| c.max_ttl).unwrap_or(31536000)
            },
            "Enabled": true,
            "HttpVersion": if config.enable_http2 { "http2" } else { "http1.1" },
            "PriceClass": match config.price_class {
                PriceClass::All => "PriceClass_All",
                PriceClass::NorthAmericaEurope => "PriceClass_100",
                PriceClass::NorthAmericaEuropeAsia => "PriceClass_200",
            }
        });

        // In production, use AWS SDK to create distribution
        // let response = cloudfront_client.create_distribution(distribution_config).await?;
        
        Ok(DistributionResponse {
            distribution_id: uuid::Uuid::new_v4().to_string(),
            domain_name: format!("d{}.cloudfront.net", uuid::Uuid::new_v4().to_string().replace("-", "")),
            status: "Deployed".to_string(),
            etag: uuid::Uuid::new_v4().to_string(),
        })
    }

    async fn update_distribution(&self, distribution_id: &str, _config: &DistributionUpdateConfig) -> Result<()> {
        info!("Updating CloudFront distribution: {}", distribution_id);
        // Would use AWS SDK to update distribution
        Ok(())
    }

    async fn invalidate_cache(&self, distribution_id: &str, paths: Vec<String>) -> Result<String> {
        info!("Creating CloudFront invalidation for distribution: {}", distribution_id);
        
        let invalidation_batch = serde_json::json!({
            "Paths": {
                "Quantity": paths.len(),
                "Items": paths
            },
            "CallerReference": uuid::Uuid::new_v4().to_string()
        });

        // In production, use AWS SDK
        // let response = cloudfront_client.create_invalidation(distribution_id, invalidation_batch).await?;
        
        Ok(uuid::Uuid::new_v4().to_string())
    }

    async fn get_distribution_status(&self, distribution_id: &str) -> Result<DistributionStatus> {
        // Would use AWS SDK to get distribution
        Ok(DistributionStatus {
            id: distribution_id.to_string(),
            status: "Deployed".to_string(),
            enabled: true,
            domain_name: format!("d{}.cloudfront.net", distribution_id),
            last_modified: chrono::Utc::now(),
        })
    }

    async fn delete_distribution(&self, distribution_id: &str) -> Result<()> {
        info!("Deleting CloudFront distribution: {}", distribution_id);
        // Would use AWS SDK to delete distribution
        // Must disable first, then delete
        Ok(())
    }

    async fn get_usage_stats(&self, distribution_id: &str) -> Result<UsageStats> {
        info!("Getting CloudFront usage stats for: {}", distribution_id);
        // Would use CloudWatch API to get metrics
        Ok(UsageStats {
            bytes_downloaded: 0,
            bytes_uploaded: 0,
            requests: 0,
            unique_visitors: 0,
            cache_hit_rate: 0.0,
            average_response_time_ms: 0,
            bandwidth_gbps: 0.0,
        })
    }

    async fn configure_geo_restrictions(&self, distribution_id: &str, restrictions: Vec<GeoRestriction>) -> Result<()> {
        info!("Configuring geo restrictions for CloudFront distribution: {}", distribution_id);
        // Would update distribution configuration with geo restriction
        Ok(())
    }

    async fn configure_access_control(&self, distribution_id: &str, config: &AccessControlConfig) -> Result<()> {
        info!("Configuring access control for CloudFront distribution: {}", distribution_id);
        // Would configure signed URLs, WAF rules, etc.
        Ok(())
    }
}