use chrono::{DateTime, Utc};
use std::fmt::Write;

use crate::domain::value_objects::{VideoQuality, Resolution};

#[derive(Debug, Clone)]
pub struct Segment {
    pub sequence: u64,
    pub duration: f64,
    pub uri: String,
    pub timestamp: DateTime<Utc>,
    pub discontinuity: bool,
}

#[derive(Debug, Clone)]
pub struct Part {
    pub index: u64,
    pub duration: f64,
    pub uri: String,
    pub independent: bool,
}

#[derive(Debug, Clone)]
pub struct QualityProfile {
    pub quality: VideoQuality,
    pub bandwidth: u32,
    pub resolution: Resolution,
    pub framerate: f32,
    pub codecs: String,
}

pub struct HLSManifestGenerator;

impl HLSManifestGenerator {
    pub fn new() -> Self {
        Self
    }

    pub fn generate_master_playlist(&self, stream_id: &str, qualities: Vec<QualityProfile>) -> String {
        let mut playlist = String::new();
        
        writeln!(&mut playlist, "#EXTM3U").unwrap();
        writeln!(&mut playlist, "#EXT-X-VERSION:6").unwrap();
        
        for quality in qualities {
            writeln!(
                &mut playlist,
                "#EXT-X-STREAM-INF:BANDWIDTH={},RESOLUTION={}x{},FRAME-RATE={:.1},CODECS=\"{}\"",
                quality.bandwidth,
                quality.resolution.width,
                quality.resolution.height,
                quality.framerate,
                quality.codecs
            ).unwrap();
            
            writeln!(
                &mut playlist,
                "/hls/{}/{}/playlist.m3u8",
                stream_id,
                quality_to_string(quality.quality)
            ).unwrap();
        }
        
        playlist
    }

    pub fn generate_media_playlist(
        &self,
        _stream_id: &str,
        _quality: VideoQuality,
        segments: Vec<Segment>,
        target_duration: u32,
    ) -> String {
        let mut playlist = String::new();
        
        writeln!(&mut playlist, "#EXTM3U").unwrap();
        writeln!(&mut playlist, "#EXT-X-VERSION:3").unwrap();
        writeln!(&mut playlist, "#EXT-X-TARGETDURATION:{}", target_duration).unwrap();
        
        if !segments.is_empty() {
            writeln!(&mut playlist, "#EXT-X-MEDIA-SEQUENCE:{}", segments[0].sequence).unwrap();
        }
        
        for segment in segments {
            if segment.discontinuity {
                writeln!(&mut playlist, "#EXT-X-DISCONTINUITY").unwrap();
            }
            
            writeln!(&mut playlist, "#EXTINF:{:.3},", segment.duration).unwrap();
            writeln!(&mut playlist, "{}", segment.uri).unwrap();
        }
        
        // For live streams, don't add EXT-X-ENDLIST
        // For VOD, add it
        // writeln!(&mut playlist, "#EXT-X-ENDLIST").unwrap();
        
        playlist
    }

    pub fn generate_ll_master_playlist(&self, stream_id: &str, qualities: Vec<QualityProfile>) -> String {
        let mut playlist = String::new();
        
        writeln!(&mut playlist, "#EXTM3U").unwrap();
        writeln!(&mut playlist, "#EXT-X-VERSION:9").unwrap();
        writeln!(&mut playlist, "#EXT-X-INDEPENDENT-SEGMENTS").unwrap();
        
        for quality in qualities {
            writeln!(
                &mut playlist,
                "#EXT-X-STREAM-INF:BANDWIDTH={},RESOLUTION={}x{},FRAME-RATE={:.1},CODECS=\"{}\"",
                quality.bandwidth,
                quality.resolution.width,
                quality.resolution.height,
                quality.framerate,
                quality.codecs
            ).unwrap();
            
            writeln!(
                &mut playlist,
                "/ll-hls/{}/{}/playlist.m3u8",
                stream_id,
                quality_to_string(quality.quality)
            ).unwrap();
        }
        
        playlist
    }

    pub fn generate_ll_media_playlist(
        &self,
        _stream_id: &str,
        _quality: VideoQuality,
        segments: Vec<Segment>,
        parts: Vec<Part>,
        _msn: Option<u64>,
        _part: Option<u64>,
    ) -> String {
        let mut playlist = String::new();
        
        writeln!(&mut playlist, "#EXTM3U").unwrap();
        writeln!(&mut playlist, "#EXT-X-VERSION:9").unwrap();
        writeln!(&mut playlist, "#EXT-X-TARGETDURATION:2").unwrap();
        writeln!(&mut playlist, "#EXT-X-PART-INF:PART-TARGET=0.2").unwrap();
        writeln!(&mut playlist, "#EXT-X-SERVER-CONTROL:CAN-BLOCK-RELOAD=YES,PART-HOLD-BACK=1.0").unwrap();
        
        if !segments.is_empty() {
            writeln!(&mut playlist, "#EXT-X-MEDIA-SEQUENCE:{}", segments[0].sequence).unwrap();
        }
        
        // Add segments with parts
        for (i, segment) in segments.iter().enumerate() {
            // Add parts for this segment
            let segment_parts: Vec<&Part> = parts.iter()
                .filter(|p| p.index / 5 == segment.sequence) // Assuming 5 parts per segment
                .collect();
            
            for part in segment_parts {
                write!(&mut playlist, "#EXT-X-PART:DURATION={:.3},URI=\"{}\"", 
                       part.duration, part.uri).unwrap();
                if part.independent {
                    write!(&mut playlist, ",INDEPENDENT=YES").unwrap();
                }
                writeln!(&mut playlist).unwrap();
            }
            
            // Add the segment
            writeln!(&mut playlist, "#EXTINF:{:.3},", segment.duration).unwrap();
            writeln!(&mut playlist, "{}", segment.uri).unwrap();
        }
        
        // Add preload hint for next part
        if let Some(last_part) = parts.last() {
            writeln!(&mut playlist, "#EXT-X-PRELOAD-HINT:TYPE=PART,URI=\"part-{}.ts\"", 
                     last_part.index + 1).unwrap();
        }
        
        playlist
    }
}

pub struct DASHManifestGenerator;

impl DASHManifestGenerator {
    pub fn new() -> Self {
        Self
    }

    pub fn generate_manifest(&self, stream_id: &str, qualities: Vec<QualityProfile>) -> String {
        let mut manifest = String::new();
        
        writeln!(&mut manifest, r#"<?xml version="1.0" encoding="UTF-8"?>"#).unwrap();
        writeln!(&mut manifest, r#"<MPD xmlns="urn:mpeg:dash:schema:mpd:2011""#).unwrap();
        writeln!(&mut manifest, r#"     type="dynamic""#).unwrap();
        writeln!(&mut manifest, r#"     minimumUpdatePeriod="PT2S""#).unwrap();
        writeln!(&mut manifest, r#"     availabilityStartTime="{}">"#, Utc::now().to_rfc3339()).unwrap();
        
        writeln!(&mut manifest, "  <Period id=\"0\" start=\"PT0S\">").unwrap();
        writeln!(&mut manifest, "    <AdaptationSet mimeType=\"video/mp4\" segmentAlignment=\"true\">").unwrap();
        
        for quality in qualities {
            writeln!(&mut manifest, 
                "      <Representation id=\"{}\" bandwidth=\"{}\" width=\"{}\" height=\"{}\" frameRate=\"{}\">",
                quality_to_string(quality.quality),
                quality.bandwidth,
                quality.resolution.width,
                quality.resolution.height,
                quality.framerate as u32
            ).unwrap();
            
            writeln!(&mut manifest, 
                "        <SegmentTemplate media=\"/dash/{}/{}/segment-$Number$.m4s\" initialization=\"/dash/{}/{}/init.mp4\" timescale=\"1000\">",
                stream_id,
                quality_to_string(quality.quality),
                stream_id,
                quality_to_string(quality.quality)
            ).unwrap();
            
            writeln!(&mut manifest, "          <SegmentTimeline>").unwrap();
            writeln!(&mut manifest, "            <S t=\"0\" d=\"2000\" r=\"-1\"/>").unwrap();
            writeln!(&mut manifest, "          </SegmentTimeline>").unwrap();
            writeln!(&mut manifest, "        </SegmentTemplate>").unwrap();
            writeln!(&mut manifest, "      </Representation>").unwrap();
        }
        
        writeln!(&mut manifest, "    </AdaptationSet>").unwrap();
        writeln!(&mut manifest, "  </Period>").unwrap();
        writeln!(&mut manifest, "</MPD>").unwrap();
        
        manifest
    }

    pub fn generate_ll_manifest(&self, stream_id: &str, qualities: Vec<QualityProfile>) -> String {
        let mut manifest = String::new();
        
        writeln!(&mut manifest, r#"<?xml version="1.0" encoding="UTF-8"?>"#).unwrap();
        writeln!(&mut manifest, r#"<MPD xmlns="urn:mpeg:dash:schema:mpd:2011""#).unwrap();
        writeln!(&mut manifest, r#"     type="dynamic""#).unwrap();
        writeln!(&mut manifest, r#"     minimumUpdatePeriod="PT0.5S""#).unwrap();
        writeln!(&mut manifest, r#"     suggestedPresentationDelay="PT1S""#).unwrap();
        writeln!(&mut manifest, r#"     availabilityStartTime="{}">"#, Utc::now().to_rfc3339()).unwrap();
        
        writeln!(&mut manifest, "  <Period id=\"0\" start=\"PT0S\">").unwrap();
        writeln!(&mut manifest, "    <AdaptationSet mimeType=\"video/mp4\" segmentAlignment=\"true\">").unwrap();
        
        for quality in qualities {
            writeln!(&mut manifest, 
                "      <Representation id=\"{}\" bandwidth=\"{}\" width=\"{}\" height=\"{}\" frameRate=\"{}\">",
                quality_to_string(quality.quality),
                quality.bandwidth,
                quality.resolution.width,
                quality.resolution.height,
                quality.framerate as u32
            ).unwrap();
            
            // Low-latency segment template with chunks
            writeln!(&mut manifest, 
                "        <SegmentTemplate media=\"/dash/{}/{}/chunk-$Number$-$SubNumber$.m4s\" initialization=\"/dash/{}/{}/init.mp4\" timescale=\"1000\" availabilityTimeOffset=\"0.2\">",
                stream_id,
                quality_to_string(quality.quality),
                stream_id,
                quality_to_string(quality.quality)
            ).unwrap();
            
            writeln!(&mut manifest, "          <SegmentTimeline>").unwrap();
            writeln!(&mut manifest, "            <S t=\"0\" d=\"200\" r=\"-1\"/>").unwrap(); // 200ms chunks
            writeln!(&mut manifest, "          </SegmentTimeline>").unwrap();
            writeln!(&mut manifest, "        </SegmentTemplate>").unwrap();
            writeln!(&mut manifest, "      </Representation>").unwrap();
        }
        
        writeln!(&mut manifest, "    </AdaptationSet>").unwrap();
        writeln!(&mut manifest, "  </Period>").unwrap();
        writeln!(&mut manifest, "</MPD>").unwrap();
        
        manifest
    }
}

fn quality_to_string(quality: VideoQuality) -> &'static str {
    match quality {
        VideoQuality::Q144p => "144p",
        VideoQuality::Q240p => "240p",
        VideoQuality::Q360p => "360p",
        VideoQuality::Q480p => "480p",
        VideoQuality::Q720p => "720p",
        VideoQuality::Q1080p => "1080p",
        VideoQuality::Q1440p => "1440p",
        VideoQuality::Q2160p => "2160p",
        VideoQuality::Q4320p => "4320p",
        VideoQuality::Auto => "auto",
    }
}