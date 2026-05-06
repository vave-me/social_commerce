// Example gRPC client for testing the streams service

use tonic::Request;

// Include the generated proto code
pub mod streams_proto {
    tonic::include_proto!("streams.v1");
}

use streams_proto::{
    streams_service_client::StreamsServiceClient,
    CreateStreamRequest, GetStreamsRequest, StreamType,
};

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    // Connect to the gRPC server
    let mut client = StreamsServiceClient::connect("http://localhost:50051").await?;

    // Create a new stream
    println!("Creating a new stream...");
    let create_request = Request::new(CreateStreamRequest {
        title: "Test Movie Stream".to_string(),
        stream_type: StreamType::Movie as i32,
    });

    let response = client.create_stream(create_request).await?;
    let stream_id = response.into_inner().stream_id;
    println!("Created stream with ID: {}", stream_id);

    // Get all streams
    println!("\nFetching all streams...");
    let get_request = Request::new(GetStreamsRequest {
        stream_type: StreamType::Unspecified as i32,
        limit: 10,
        offset: 0,
    });

    let response = client.get_streams(get_request).await?;
    let streams = response.into_inner().streams;
    
    println!("Found {} streams:", streams.len());
    for stream in streams {
        println!("  - {} (ID: {})", stream.title, stream.id);
    }

    Ok(())
}