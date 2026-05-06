use tonic::{Request, Status};
use jsonwebtoken::{decode, DecodingKey, Validation, Algorithm};
use serde::{Deserialize, Serialize};
use tracing::{info, warn};

#[derive(Debug, Serialize, Deserialize)]
pub struct Claims {
    pub sub: String,
    pub user_id: String,
    pub email: String,
    pub roles: Vec<String>,
    pub exp: usize,
}

pub fn check_auth(req: Request<()>) -> Result<Request<()>, Status> {
    let metadata = req.metadata();
    
    // Check for authorization header
    let auth_header = metadata
        .get("authorization")
        .ok_or_else(|| Status::unauthenticated("Missing authorization header"))?;
    
    let auth_str = auth_header
        .to_str()
        .map_err(|_| Status::unauthenticated("Invalid authorization header"))?;
    
    // Extract bearer token
    let token = auth_str
        .strip_prefix("Bearer ")
        .ok_or_else(|| Status::unauthenticated("Invalid authorization format"))?;
    
    // Validate JWT - require secret to be set in production
    let jwt_secret = std::env::var("JWT_SECRET")
        .map_err(|_| {
            error!("JWT_SECRET environment variable not set");
            Status::internal("Authentication configuration error")
        })?;
    
    if jwt_secret.len() < 32 {
        error!("JWT_SECRET is too short (minimum 32 characters required)");
        return Err(Status::internal("Authentication configuration error"));
    }
    
    let decoding_key = DecodingKey::from_secret(jwt_secret.as_bytes());
    let validation = Validation::new(Algorithm::HS256);
    
    let token_data = decode::<Claims>(token, &decoding_key, &validation)
        .map_err(|e| {
            warn!("JWT validation failed: {}", e);
            Status::unauthenticated("Invalid token")
        })?;
    
    info!("Authenticated user: {}", token_data.claims.user_id);
    
    Ok(req)
}

pub fn extract_user_id(req: &Request<impl std::fmt::Debug>) -> Result<String, Status> {
    let metadata = req.metadata();
    
    let auth_header = metadata
        .get("authorization")
        .ok_or_else(|| Status::unauthenticated("Missing authorization header"))?;
    
    let auth_str = auth_header
        .to_str()
        .map_err(|_| Status::unauthenticated("Invalid authorization header"))?;
    
    let token = auth_str
        .strip_prefix("Bearer ")
        .ok_or_else(|| Status::unauthenticated("Invalid authorization format"))?;
    
    let jwt_secret = std::env::var("JWT_SECRET")
        .map_err(|_| {
            error!("JWT_SECRET environment variable not set");
            Status::internal("Authentication configuration error")
        })?;
    
    if jwt_secret.len() < 32 {
        error!("JWT_SECRET is too short (minimum 32 characters required)");
        return Err(Status::internal("Authentication configuration error"));
    }
    
    let decoding_key = DecodingKey::from_secret(jwt_secret.as_bytes());
    let validation = Validation::new(Algorithm::HS256);
    
    let token_data = decode::<Claims>(token, &decoding_key, &validation)
        .map_err(|_| Status::unauthenticated("Invalid token"))?;
    
    Ok(token_data.claims.user_id)
}

pub fn is_public_method(method_name: &str) -> bool {
    matches!(
        method_name,
        "/streams.v1.StreamsService/GetStream" |
        "/streams.v1.StreamsService/GetStreams" |
        "/streams.v1.StreamsService/GetTrendingStreams" |
        "/streams.v1.StreamsService/SearchStreams" |
        "/streams.v1.StreamsService/GetActiveLiveStreams" |
        "/streams.v1.StreamsService/GetScheduledLiveStreams"
    )
}