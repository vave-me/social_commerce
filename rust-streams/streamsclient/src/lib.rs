use tonic::transport::Channel;
use streamspb::streams_service_client::StreamsServiceClient;

pub struct StreamsClient {
    client: StreamsServiceClient<Channel>,
}

impl StreamsClient {
    pub async fn connect(addr: String) -> Result<Self, tonic::transport::Error> {
        let client = StreamsServiceClient::connect(addr).await?;
        Ok(Self { client })
    }
    
    // Add methods for each RPC call
}