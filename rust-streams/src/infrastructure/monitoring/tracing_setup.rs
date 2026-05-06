use opentelemetry::{
    global,
    sdk::{
        export::trace::stdout,
        propagation::TraceContextPropagator,
        trace::{self, RandomIdGenerator, Sampler},
        Resource,
    },
    KeyValue,
};
use opentelemetry_otlp::{WithExportConfig, WithTonicConfig};
use tracing::{info, error};
use tracing_subscriber::{
    fmt,
    layer::SubscriberExt,
    util::SubscriberInitExt,
    EnvFilter,
    Registry,
};
use tracing_opentelemetry::OpenTelemetryLayer;
use std::time::Duration;

#[derive(Debug, Clone)]
pub struct TracingConfig {
    pub service_name: String,
    pub service_version: String,
    pub environment: String,
    pub otlp_endpoint: Option<String>,
    pub jaeger_endpoint: Option<String>,
    pub sampling_rate: f64,
    pub log_level: String,
    pub enable_console_logging: bool,
    pub enable_json_logging: bool,
}

impl Default for TracingConfig {
    fn default() -> Self {
        Self {
            service_name: "rust-streams".to_string(),
            service_version: env!("CARGO_PKG_VERSION").to_string(),
            environment: "development".to_string(),
            otlp_endpoint: None,
            jaeger_endpoint: None,
            sampling_rate: 1.0,
            log_level: "info".to_string(),
            enable_console_logging: true,
            enable_json_logging: false,
        }
    }
}

pub fn init_tracing(config: TracingConfig) -> Result<(), Box<dyn std::error::Error>> {
    // Set global propagator
    global::set_text_map_propagator(TraceContextPropagator::new());

    // Create resource
    let resource = Resource::new(vec![
        KeyValue::new("service.name", config.service_name.clone()),
        KeyValue::new("service.version", config.service_version.clone()),
        KeyValue::new("deployment.environment", config.environment.clone()),
    ]);

    // Create tracer
    let tracer = if let Some(endpoint) = config.otlp_endpoint {
        // OTLP exporter
        opentelemetry_otlp::new_pipeline()
            .tracing()
            .with_exporter(
                opentelemetry_otlp::new_exporter()
                    .tonic()
                    .with_endpoint(endpoint)
                    .with_timeout(Duration::from_secs(3))
                    .with_compression(opentelemetry_otlp::Compression::Gzip),
            )
            .with_trace_config(
                trace::config()
                    .with_sampler(Sampler::TraceIdRatioBased(config.sampling_rate))
                    .with_id_generator(RandomIdGenerator::default())
                    .with_resource(resource),
            )
            .install_batch(opentelemetry::runtime::Tokio)?
    } else if let Some(endpoint) = config.jaeger_endpoint {
        // Jaeger exporter
        opentelemetry_jaeger::new_pipeline()
            .with_service_name(&config.service_name)
            .with_agent_endpoint(endpoint)
            .with_trace_config(
                trace::config()
                    .with_sampler(Sampler::TraceIdRatioBased(config.sampling_rate))
                    .with_id_generator(RandomIdGenerator::default())
                    .with_resource(resource),
            )
            .install_batch(opentelemetry::runtime::Tokio)?
    } else {
        // Stdout exporter for development
        opentelemetry::sdk::export::trace::stdout::new_pipeline()
            .with_trace_config(
                trace::config()
                    .with_sampler(Sampler::TraceIdRatioBased(config.sampling_rate))
                    .with_id_generator(RandomIdGenerator::default())
                    .with_resource(resource),
            )
            .install_simple()?
    };

    // Create OpenTelemetry layer
    let telemetry_layer = OpenTelemetryLayer::new(tracer);

    // Create env filter
    let env_filter = EnvFilter::try_from_default_env()
        .unwrap_or_else(|_| EnvFilter::new(&config.log_level));

    // Build subscriber
    let subscriber = Registry::default()
        .with(env_filter)
        .with(telemetry_layer);

    // Add console logging layer
    if config.enable_console_logging {
        let fmt_layer = if config.enable_json_logging {
            fmt::layer()
                .json()
                .with_current_span(true)
                .with_span_list(true)
                .boxed()
        } else {
            fmt::layer()
                .pretty()
                .with_thread_ids(true)
                .with_thread_names(true)
                .with_current_span(true)
                .boxed()
        };
        
        subscriber.with(fmt_layer).init();
    } else {
        subscriber.init();
    }

    info!(
        service_name = config.service_name,
        version = config.service_version,
        environment = config.environment,
        "Tracing initialized"
    );

    Ok(())
}

pub fn shutdown_tracing() {
    global::shutdown_tracer_provider();
}

// Tracing utilities
use tracing::{Instrument, Span};
use std::future::Future;

pub trait TracingExt: Sized {
    fn with_tracing<S>(self, span_name: S) -> Instrumented<Self>
    where
        S: Into<String>;
}

impl<F> TracingExt for F
where
    F: Future,
{
    fn with_tracing<S>(self, span_name: S) -> Instrumented<Self>
    where
        S: Into<String>,
    {
        let span = tracing::info_span!(
            "operation",
            name = span_name.into(),
            trace_id = tracing::field::Empty,
            span_id = tracing::field::Empty,
        );
        
        self.instrument(span)
    }
}

pub struct Instrumented<F> {
    future: F,
    span: Span,
}

impl<F> Future for Instrumented<F>
where
    F: Future,
{
    type Output = F::Output;

    fn poll(
        self: std::pin::Pin<&mut Self>,
        cx: &mut std::task::Context<'_>,
    ) -> std::task::Poll<Self::Output> {
        let this = unsafe { self.get_unchecked_mut() };
        let _enter = this.span.enter();
        unsafe { std::pin::Pin::new_unchecked(&mut this.future) }.poll(cx)
    }
}

// Custom span attributes for streaming
pub mod streaming_attrs {
    use tracing::field;

    pub const STREAM_ID: &str = "stream.id";
    pub const STREAM_TYPE: &str = "stream.type";
    pub const VIEWER_ID: &str = "viewer.id";
    pub const VIEWER_SESSION: &str = "viewer.session";
    pub const QUALITY: &str = "stream.quality";
    pub const BITRATE: &str = "stream.bitrate";
    pub const SEGMENT_NUMBER: &str = "segment.number";
    pub const SEGMENT_DURATION: &str = "segment.duration";
    pub const BUFFER_HEALTH: &str = "buffer.health";
    pub const CDN_PROVIDER: &str = "cdn.provider";
    pub const CACHE_HIT: &str = "cache.hit";
    pub const ERROR_TYPE: &str = "error.type";
    pub const ERROR_MESSAGE: &str = "error.message";
}

// Macros for common tracing patterns
#[macro_export]
macro_rules! trace_stream_event {
    ($event:expr, $stream_id:expr, $($field:tt)*) => {
        tracing::info!(
            event = $event,
            stream_id = $stream_id,
            $($field)*
        );
    };
}

#[macro_export]
macro_rules! trace_viewer_event {
    ($event:expr, $viewer_id:expr, $stream_id:expr, $($field:tt)*) => {
        tracing::info!(
            event = $event,
            viewer_id = $viewer_id,
            stream_id = $stream_id,
            $($field)*
        );
    };
}

#[macro_export]
macro_rules! trace_error {
    ($error_type:expr, $message:expr, $($field:tt)*) => {
        tracing::error!(
            error_type = $error_type,
            error_message = $message,
            $($field)*
        );
    };
}

// Middleware for HTTP tracing
use axum::{
    middleware::Next,
    extract::Request,
    response::Response,
};
use http::HeaderMap;
use uuid::Uuid;

pub async fn tracing_middleware(
    headers: HeaderMap,
    request: Request,
    next: Next,
) -> Response {
    let request_id = headers
        .get("x-request-id")
        .and_then(|v| v.to_str().ok())
        .map(String::from)
        .unwrap_or_else(|| Uuid::new_v4().to_string());

    let method = request.method().to_string();
    let uri = request.uri().to_string();
    
    let span = tracing::info_span!(
        "http_request",
        request_id = %request_id,
        method = %method,
        uri = %uri,
        status = tracing::field::Empty,
        duration_ms = tracing::field::Empty,
    );

    let start = std::time::Instant::now();
    
    let response = {
        let _enter = span.enter();
        next.run(request).await
    };
    
    let duration = start.elapsed().as_millis() as u64;
    let status = response.status().as_u16();
    
    span.record("status", status);
    span.record("duration_ms", duration);
    
    if status >= 500 {
        error!(
            request_id = %request_id,
            method = %method,
            uri = %uri,
            status = status,
            duration_ms = duration,
            "Request failed with server error"
        );
    } else if status >= 400 {
        info!(
            request_id = %request_id,
            method = %method,
            uri = %uri,
            status = status,
            duration_ms = duration,
            "Request failed with client error"
        );
    } else {
        info!(
            request_id = %request_id,
            method = %method,
            uri = %uri,
            status = status,
            duration_ms = duration,
            "Request completed successfully"
        );
    }
    
    response
}

// Context propagation helpers
use opentelemetry::propagation::{Extractor, Injector};

pub struct HeaderExtractor<'a>(&'a HeaderMap);

impl<'a> Extractor for HeaderExtractor<'a> {
    fn get(&self, key: &str) -> Option<&str> {
        self.0.get(key).and_then(|v| v.to_str().ok())
    }

    fn keys(&self) -> Vec<&str> {
        self.0.keys().map(|k| k.as_str()).collect()
    }
}

pub struct HeaderInjector<'a>(&'a mut HeaderMap);

impl<'a> Injector for HeaderInjector<'a> {
    fn set(&mut self, key: &str, value: String) {
        if let Ok(header_name) = http::header::HeaderName::from_bytes(key.as_bytes()) {
            if let Ok(header_value) = http::header::HeaderValue::from_str(&value) {
                self.0.insert(header_name, header_value);
            }
        }
    }
}

pub fn extract_context(headers: &HeaderMap) -> opentelemetry::Context {
    let extractor = HeaderExtractor(headers);
    global::get_text_map_propagator(|propagator| {
        propagator.extract(&extractor)
    })
}

pub fn inject_context(context: &opentelemetry::Context, headers: &mut HeaderMap) {
    let mut injector = HeaderInjector(headers);
    global::get_text_map_propagator(|propagator| {
        propagator.inject_context(context, &mut injector);
    });
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_tracing_config_default() {
        let config = TracingConfig::default();
        assert_eq!(config.service_name, "rust-streams");
        assert_eq!(config.sampling_rate, 1.0);
        assert!(config.enable_console_logging);
    }

    #[tokio::test]
    async fn test_tracing_initialization() {
        let config = TracingConfig {
            enable_console_logging: false,
            ..Default::default()
        };
        
        let result = init_tracing(config);
        assert!(result.is_ok());
        
        // Clean up
        shutdown_tracing();
    }
}