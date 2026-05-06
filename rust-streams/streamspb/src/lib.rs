// Protocol buffer generated code for streams service
pub mod api {
    tonic::include_proto!("streams.v1");
}

pub mod common {
    tonic::include_proto!("streams.common");
}

pub mod events {
    tonic::include_proto!("streams.events");
}

// Re-export commonly used types
pub use api::*;
pub use common::*;
pub use events::*;