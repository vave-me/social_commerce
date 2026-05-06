use async_trait::async_trait;
use crate::domain::events::{StreamEvent, LiveStreamEvent};

#[async_trait]
pub trait EventHandler: Send + Sync {
    type Event;
    async fn handle(&self, event: Self::Event) -> Result<(), Box<dyn std::error::Error>>;
}

pub struct StreamEventHandler;

#[async_trait]
impl EventHandler for StreamEventHandler {
    type Event = StreamEvent;
    
    async fn handle(&self, event: Self::Event) -> Result<(), Box<dyn std::error::Error>> {
        match event {
            StreamEvent::StreamPublished { stream_id, .. } => {
                tracing::info!("Stream published: {}", stream_id);
                // Send notification, update cache, etc.
            }
            _ => {}
        }
        Ok(())
    }
}