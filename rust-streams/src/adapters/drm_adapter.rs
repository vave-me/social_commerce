use async_trait::async_trait;
use reqwest::Client;
use serde::{Deserialize, Serialize};
use std::collections::HashMap;
use std::time::Duration;
use anyhow::Result;
use base64::{Engine as _, engine::general_purpose::STANDARD as BASE64};
use tracing::{info, error};
use uuid::Uuid;

use crate::domain::value_objects::DRMProvider;

#[async_trait]
pub trait DRMAdapter: Send + Sync {
    async fn generate_license(&self, request: &LicenseRequest) -> Result<LicenseResponse>;
    async fn encrypt_content(&self, request: &EncryptionRequest) -> Result<EncryptionResponse>;
    async fn generate_keys(&self, content_id: &str) -> Result<ContentKeys>;
    async fn revoke_license(&self, license_id: &str) -> Result<()>;
    async fn get_license_status(&self, license_id: &str) -> Result<LicenseStatus>;
    async fn configure_policy(&self, policy: &DRMPolicy) -> Result<String>; // Returns policy ID
    async fn generate_manifest(&self, request: &ManifestRequest) -> Result<ManifestResponse>;
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct LicenseRequest {
    pub content_id: String,
    pub user_id: String,
    pub device_id: String,
    pub session_id: String,
    pub challenge: Vec<u8>,
    pub policy_id: Option<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct LicenseResponse {
    pub license_id: String,
    pub license: Vec<u8>,
    pub expires_at: chrono::DateTime<chrono::Utc>,
    pub renewable: bool,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct EncryptionRequest {
    pub content_id: String,
    pub input_path: String,
    pub output_path: String,
    pub encryption_mode: EncryptionMode,
    pub key_rotation_interval: Option<u32>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum EncryptionMode {
    AES128,
    AES256,
    SampleAES,
    CBCS,
    CENC,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct EncryptionResponse {
    pub encrypted_path: String,
    pub key_id: String,
    pub initialization_vector: String,
    pub manifest_updates: HashMap<String, String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ContentKeys {
    pub key_id: String,
    pub content_key: Vec<u8>,
    pub iv: Vec<u8>,
    pub pssh_boxes: HashMap<String, String>, // Provider -> PSSH box
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct LicenseStatus {
    pub license_id: String,
    pub status: String,
    pub issued_at: chrono::DateTime<chrono::Utc>,
    pub expires_at: chrono::DateTime<chrono::Utc>,
    pub playback_count: u32,
    pub max_playback_count: Option<u32>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DRMPolicy {
    pub name: String,
    pub rental_duration_hours: Option<u32>,
    pub playback_duration_hours: Option<u32>,
    pub allow_offline: bool,
    pub max_devices: u32,
    pub hdcp_required: bool,
    pub resolution_limit: Option<String>,
    pub geo_restrictions: Vec<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ManifestRequest {
    pub content_id: String,
    pub stream_type: String, // HLS or DASH
    pub drm_systems: Vec<DRMProvider>,
    pub key_ids: Vec<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ManifestResponse {
    pub manifest: String,
    pub license_urls: HashMap<String, String>,
    pub certificates: HashMap<String, String>,
}

// Widevine DRM Implementation
pub struct WidevineAdapter {
    client: Client,
    license_server_url: String,
    provider: String,
    content_id: String,
    signing_key: Vec<u8>,
    signing_iv: Vec<u8>,
}

impl WidevineAdapter {
    pub fn new(
        license_server_url: String,
        provider: String,
        content_id: String,
        signing_key: String,
        signing_iv: String,
    ) -> Result<Self> {
        let client = Client::builder()
            .timeout(Duration::from_secs(30))
            .build()?;

        let signing_key = BASE64.decode(signing_key)?;
        let signing_iv = BASE64.decode(signing_iv)?;

        Ok(Self {
            client,
            license_server_url,
            provider,
            content_id,
            signing_key,
            signing_iv,
        })
    }

    fn generate_pssh(&self, key_id: &str) -> String {
        // Generate Widevine PSSH box
        // This is a simplified version - real implementation would use protobuf
        let pssh_data = format!(
            r#"<WRMHEADER xmlns="http://schemas.microsoft.com/DRM/2007/03/PlayReadyHeader" version="4.0.0.0">
                <DATA>
                    <PROTECTINFO>
                        <KEYLEN>16</KEYLEN>
                        <ALGID>AESCTR</ALGID>
                    </PROTECTINFO>
                    <KID>{}</KID>
                    <CONTENTID>{}</CONTENTID>
                </DATA>
            </WRMHEADER>"#,
            key_id, self.content_id
        );

        BASE64.encode(pssh_data.as_bytes())
    }
}

#[async_trait]
impl DRMAdapter for WidevineAdapter {
    async fn generate_license(&self, request: &LicenseRequest) -> Result<LicenseResponse> {
        info!("Generating Widevine license for content: {}", request.content_id);
        
        // Build license request
        let license_request = serde_json::json!({
            "payload": BASE64.encode(&request.challenge),
            "content_id": BASE64.encode(request.content_id.as_bytes()),
            "provider": self.provider,
            "allowed_track_types": "SD_HD",
            "use_policy_overrides_exclusively": true,
            "policy_overrides": {
                "can_play": true,
                "can_persist": true,
                "can_renew": true,
                "rental_duration_seconds": 2592000, // 30 days
                "playback_duration_seconds": 86400, // 24 hours
                "license_duration_seconds": 2592000
            },
            "session_init": {
                "session_id": request.session_id,
                "user_id": request.user_id,
                "device_id": request.device_id
            }
        });

        let response = self.client
            .post(&self.license_server_url)
            .json(&license_request)
            .header("Content-Type", "application/json")
            .send()
            .await?;

        if !response.status().is_success() {
            let error_text = response.text().await?;
            error!("Widevine license server error: {}", error_text);
            anyhow::bail!("Failed to generate license: {}", error_text);
        }

        let license_data: serde_json::Value = response.json().await?;
        let license = BASE64.decode(license_data["license"].as_str().unwrap_or(""))?;
        
        Ok(LicenseResponse {
            license_id: Uuid::new_v4().to_string(),
            license,
            expires_at: chrono::Utc::now() + chrono::Duration::days(30),
            renewable: true,
        })
    }

    async fn encrypt_content(&self, request: &EncryptionRequest) -> Result<EncryptionResponse> {
        info!("Encrypting content: {}", request.content_id);
        
        // Use shaka-packager or similar tool for actual encryption
        // This is a simplified example
        
        let key_id = Uuid::new_v4().to_string();
        let iv = Uuid::new_v4().to_string();
        
        // In production, would call external encryption tool
        let encrypted_path = format!("{}.encrypted", request.output_path);
        
        let mut manifest_updates = HashMap::new();
        manifest_updates.insert(
            "EXT-X-KEY".to_string(),
            format!(
                "METHOD=AES-128,URI=\"{}/keys/{}\",IV=0x{}",
                self.license_server_url,
                key_id,
                iv
            ),
        );

        Ok(EncryptionResponse {
            encrypted_path,
            key_id,
            initialization_vector: iv,
            manifest_updates,
        })
    }

    async fn generate_keys(&self, content_id: &str) -> Result<ContentKeys> {
        info!("Generating content keys for: {}", content_id);
        
        // Generate cryptographically secure keys
        let key_id = Uuid::new_v4().to_string();
        let mut content_key = vec![0u8; 16];
        let mut iv = vec![0u8; 16];
        
        // In production, use proper crypto library
        use rand::RngCore;
        let mut rng = rand::thread_rng();
        rng.fill_bytes(&mut content_key);
        rng.fill_bytes(&mut iv);
        
        let mut pssh_boxes = HashMap::new();
        pssh_boxes.insert("widevine".to_string(), self.generate_pssh(&key_id));
        
        Ok(ContentKeys {
            key_id,
            content_key,
            iv,
            pssh_boxes,
        })
    }

    async fn revoke_license(&self, license_id: &str) -> Result<()> {
        info!("Revoking Widevine license: {}", license_id);
        
        let revoke_request = serde_json::json!({
            "license_id": license_id,
            "revocation_reason": "user_requested"
        });

        let response = self.client
            .post(&format!("{}/revoke", self.license_server_url))
            .json(&revoke_request)
            .send()
            .await?;

        if !response.status().is_success() {
            anyhow::bail!("Failed to revoke license");
        }

        Ok(())
    }

    async fn get_license_status(&self, license_id: &str) -> Result<LicenseStatus> {
        let response = self.client
            .get(&format!("{}/status/{}", self.license_server_url, license_id))
            .send()
            .await?;

        if !response.status().is_success() {
            anyhow::bail!("Failed to get license status");
        }

        let status_data: serde_json::Value = response.json().await?;
        
        Ok(LicenseStatus {
            license_id: license_id.to_string(),
            status: status_data["status"].as_str().unwrap_or("unknown").to_string(),
            issued_at: chrono::Utc::now() - chrono::Duration::hours(1), // Mock data
            expires_at: chrono::Utc::now() + chrono::Duration::days(30),
            playback_count: status_data["playback_count"].as_u64().unwrap_or(0) as u32,
            max_playback_count: None,
        })
    }

    async fn configure_policy(&self, policy: &DRMPolicy) -> Result<String> {
        info!("Configuring Widevine policy: {}", policy.name);
        
        let policy_request = serde_json::json!({
            "name": policy.name,
            "rental_duration_seconds": policy.rental_duration_hours.map(|h| h * 3600),
            "playback_duration_seconds": policy.playback_duration_hours.map(|h| h * 3600),
            "can_persist": policy.allow_offline,
            "max_devices": policy.max_devices,
            "hdcp_required": policy.hdcp_required,
            "resolution_limit": policy.resolution_limit,
            "geo_restrictions": policy.geo_restrictions
        });

        let response = self.client
            .post(&format!("{}/policies", self.license_server_url))
            .json(&policy_request)
            .send()
            .await?;

        if !response.status().is_success() {
            anyhow::bail!("Failed to configure policy");
        }

        let policy_data: serde_json::Value = response.json().await?;
        Ok(policy_data["policy_id"].as_str().unwrap_or("").to_string())
    }

    async fn generate_manifest(&self, request: &ManifestRequest) -> Result<ManifestResponse> {
        info!("Generating DRM manifest for: {}", request.content_id);
        
        let mut license_urls = HashMap::new();
        let mut certificates = HashMap::new();
        
        for drm_system in &request.drm_systems {
            match drm_system {
                DRMProvider::Widevine => {
                    license_urls.insert(
                        "widevine".to_string(),
                        self.license_server_url.clone(),
                    );
                    certificates.insert(
                        "widevine".to_string(),
                        BASE64.encode(&self.signing_key),
                    );
                }
                DRMProvider::FairPlay => {
                    license_urls.insert(
                        "fairplay".to_string(),
                        "https://fairplay.example.com/license".to_string(),
                    );
                }
                DRMProvider::PlayReady => {
                    license_urls.insert(
                        "playready".to_string(),
                        "https://playready.example.com/license".to_string(),
                    );
                }
                _ => {}
            }
        }

        let manifest = if request.stream_type == "HLS" {
            // Generate HLS manifest with DRM
            format!(
                "#EXTM3U\n#EXT-X-VERSION:6\n#EXT-X-KEY:METHOD=SAMPLE-AES,URI=\"{}\",KEYFORMAT=\"com.widevine\"\n",
                self.license_server_url
            )
        } else {
            // Generate DASH manifest with DRM
            format!(
                r#"<?xml version="1.0" encoding="UTF-8"?>
                <MPD xmlns="urn:mpeg:dash:schema:mpd:2011">
                    <ContentProtection schemeIdUri="urn:uuid:edef8ba9-79d6-4ace-a3c8-27dcd51d21ed">
                        <cenc:pssh>{}</cenc:pssh>
                    </ContentProtection>
                </MPD>"#,
                self.generate_pssh(&request.key_ids[0])
            )
        };

        Ok(ManifestResponse {
            manifest,
            license_urls,
            certificates,
        })
    }
}

// FairPlay DRM Implementation
pub struct FairPlayAdapter {
    client: Client,
    certificate_url: String,
    license_server_url: String,
    app_cert: Vec<u8>,
}

impl FairPlayAdapter {
    pub fn new(
        certificate_url: String,
        license_server_url: String,
        app_cert: String,
    ) -> Result<Self> {
        let client = Client::builder()
            .timeout(Duration::from_secs(30))
            .build()?;

        let app_cert = BASE64.decode(app_cert)?;

        Ok(Self {
            client,
            certificate_url,
            license_server_url,
            app_cert,
        })
    }
}

#[async_trait]
impl DRMAdapter for FairPlayAdapter {
    async fn generate_license(&self, request: &LicenseRequest) -> Result<LicenseResponse> {
        info!("Generating FairPlay license for content: {}", request.content_id);
        
        // FairPlay SPC (Server Playback Context) processing
        let spc_data = BASE64.encode(&request.challenge);
        
        let license_request = serde_json::json!({
            "spc": spc_data,
            "assetId": request.content_id,
            "userId": request.user_id,
            "sessionId": request.session_id
        });

        let response = self.client
            .post(&self.license_server_url)
            .json(&license_request)
            .send()
            .await?;

        if !response.status().is_success() {
            anyhow::bail!("Failed to generate FairPlay license");
        }

        let ckc_data: serde_json::Value = response.json().await?;
        let ckc = BASE64.decode(ckc_data["ckc"].as_str().unwrap_or(""))?;
        
        Ok(LicenseResponse {
            license_id: Uuid::new_v4().to_string(),
            license: ckc,
            expires_at: chrono::Utc::now() + chrono::Duration::days(30),
            renewable: false,
        })
    }

    async fn encrypt_content(&self, request: &EncryptionRequest) -> Result<EncryptionResponse> {
        info!("Encrypting content with FairPlay: {}", request.content_id);
        
        // FairPlay uses SAMPLE-AES encryption for HLS
        let key_id = Uuid::new_v4().to_string();
        let iv = Uuid::new_v4().to_string();
        
        let encrypted_path = format!("{}.fps", request.output_path);
        
        let mut manifest_updates = HashMap::new();
        manifest_updates.insert(
            "EXT-X-KEY".to_string(),
            format!(
                "METHOD=SAMPLE-AES,URI=\"skd://{}\",KEYFORMAT=\"com.apple.streamingkeydelivery\",KEYFORMATVERSIONS=\"1\"",
                key_id
            ),
        );

        Ok(EncryptionResponse {
            encrypted_path,
            key_id,
            initialization_vector: iv,
            manifest_updates,
        })
    }

    async fn generate_keys(&self, content_id: &str) -> Result<ContentKeys> {
        info!("Generating FairPlay content keys for: {}", content_id);
        
        let key_id = Uuid::new_v4().to_string();
        let mut content_key = vec![0u8; 16];
        let mut iv = vec![0u8; 16];
        
        use rand::RngCore;
        let mut rng = rand::thread_rng();
        rng.fill_bytes(&mut content_key);
        rng.fill_bytes(&mut iv);
        
        let mut pssh_boxes = HashMap::new();
        pssh_boxes.insert("fairplay".to_string(), BASE64.encode(&content_key));
        
        Ok(ContentKeys {
            key_id,
            content_key,
            iv,
            pssh_boxes,
        })
    }

    async fn revoke_license(&self, license_id: &str) -> Result<()> {
        info!("FairPlay doesn't support license revocation: {}", license_id);
        // FairPlay doesn't have a revocation mechanism
        Ok(())
    }

    async fn get_license_status(&self, license_id: &str) -> Result<LicenseStatus> {
        // FairPlay doesn't provide license status tracking
        Ok(LicenseStatus {
            license_id: license_id.to_string(),
            status: "active".to_string(),
            issued_at: chrono::Utc::now(),
            expires_at: chrono::Utc::now() + chrono::Duration::days(30),
            playback_count: 0,
            max_playback_count: None,
        })
    }

    async fn configure_policy(&self, policy: &DRMPolicy) -> Result<String> {
        info!("Configuring FairPlay policy: {}", policy.name);
        // FairPlay policies are configured in the app, not on the server
        Ok(Uuid::new_v4().to_string())
    }

    async fn generate_manifest(&self, request: &ManifestRequest) -> Result<ManifestResponse> {
        info!("Generating FairPlay manifest for: {}", request.content_id);
        
        let mut license_urls = HashMap::new();
        let mut certificates = HashMap::new();
        
        license_urls.insert(
            "fairplay".to_string(),
            self.license_server_url.clone(),
        );
        certificates.insert(
            "fairplay".to_string(),
            BASE64.encode(&self.app_cert),
        );

        let manifest = format!(
            "#EXTM3U\n#EXT-X-VERSION:6\n#EXT-X-KEY:METHOD=SAMPLE-AES,URI=\"skd://{}\",KEYFORMAT=\"com.apple.streamingkeydelivery\",KEYFORMATVERSIONS=\"1\"\n",
            request.content_id
        );

        Ok(ManifestResponse {
            manifest,
            license_urls,
            certificates,
        })
    }
}