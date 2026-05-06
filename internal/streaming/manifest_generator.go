package streaming

import (
	"fmt"
	"strings"
	"time"
)

// ManifestGenerator generates HLS and DASH manifests
type ManifestGenerator struct {
	config *StreamingConfig
}

// NewManifestGenerator creates a new manifest generator
func NewManifestGenerator(config *StreamingConfig) *ManifestGenerator {
	return &ManifestGenerator{
		config: config,
	}
}

// GenerateMasterPlaylist generates HLS master playlist
func (m *ManifestGenerator) GenerateMasterPlaylist(streamID string, profiles []QualityProfile) string {
	var builder strings.Builder
	
	builder.WriteString("#EXTM3U\n")
	builder.WriteString("#EXT-X-VERSION:7\n")
	
	// Add each quality variant
	for _, profile := range profiles {
		bandwidth := profile.Bitrate * 1000 // Convert kbps to bps
		resolution := fmt.Sprintf("%dx%d", profile.Width, profile.Height)
		frameRate := fmt.Sprintf("%.2f", float64(profile.Framerate))
		
		builder.WriteString(fmt.Sprintf("#EXT-X-STREAM-INF:BANDWIDTH=%d,RESOLUTION=%s,FRAME-RATE=%s,CODECS=\"avc1.%s,mp4a.40.2\"\n",
			bandwidth, resolution, frameRate, getCodecString(profile)))
		builder.WriteString(fmt.Sprintf("%s/playlist.m3u8\n", profile.Name))
	}
	
	return builder.String()
}

// GenerateMediaPlaylist generates HLS media playlist
func (m *ManifestGenerator) GenerateMediaPlaylist(segments []SegmentInfo, isLive bool) string {
	var builder strings.Builder
	
	builder.WriteString("#EXTM3U\n")
	builder.WriteString("#EXT-X-VERSION:7\n")
	builder.WriteString(fmt.Sprintf("#EXT-X-TARGETDURATION:%d\n", m.config.SegmentDuration+1))
	
	if isLive {
		// Live playlist
		builder.WriteString("#EXT-X-PLAYLIST-TYPE:EVENT\n")
		
		// Calculate media sequence
		if len(segments) > 0 {
			mediaSequence := segments[0].SequenceNumber
			builder.WriteString(fmt.Sprintf("#EXT-X-MEDIA-SEQUENCE:%d\n", mediaSequence))
		}
		
		// Add segments
		for _, segment := range segments {
			builder.WriteString(fmt.Sprintf("#EXTINF:%.3f,\n", segment.Duration))
			builder.WriteString(fmt.Sprintf("%s\n", segment.Filename))
		}
		
		// Don't add EXT-X-ENDLIST for live streams
	} else {
		// VOD playlist
		builder.WriteString("#EXT-X-PLAYLIST-TYPE:VOD\n")
		builder.WriteString("#EXT-X-MEDIA-SEQUENCE:0\n")
		
		// Add all segments
		for _, segment := range segments {
			builder.WriteString(fmt.Sprintf("#EXTINF:%.3f,\n", segment.Duration))
			builder.WriteString(fmt.Sprintf("%s\n", segment.Filename))
		}
		
		builder.WriteString("#EXT-X-ENDLIST\n")
	}
	
	return builder.String()
}

// GenerateDASHManifest generates DASH MPD manifest
func (m *ManifestGenerator) GenerateDASHManifest(streamID string, profiles []QualityProfile, isLive bool) string {
	var builder strings.Builder
	
	// MPD header
	builder.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	builder.WriteString(`<MPD xmlns="urn:mpeg:dash:schema:mpd:2011" `)
	builder.WriteString(`profiles="urn:mpeg:dash:profile:isoff-live:2011" `)
	
	if isLive {
		builder.WriteString(`type="dynamic" `)
		builder.WriteString(fmt.Sprintf(`publishTime="%s" `, time.Now().Format(time.RFC3339)))
		builder.WriteString(fmt.Sprintf(`minimumUpdatePeriod="PT%dS" `, m.config.SegmentDuration))
		builder.WriteString(fmt.Sprintf(`timeShiftBufferDepth="PT%dM" `, m.config.DVRWindowMinutes))
	} else {
		builder.WriteString(`type="static" `)
	}
	
	builder.WriteString(fmt.Sprintf(`minBufferTime="PT%dS">`, m.config.SegmentDuration*2))
	builder.WriteString("\n")
	
	// Base URL
	builder.WriteString(fmt.Sprintf(`  <BaseURL>%s/</BaseURL>`, streamID))
	builder.WriteString("\n")
	
	// Period
	builder.WriteString(`  <Period id="0" start="PT0S">`)
	builder.WriteString("\n")
	
	// Video AdaptationSet
	builder.WriteString(`    <AdaptationSet mimeType="video/mp4" segmentAlignment="true" startWithSAP="1">`)
	builder.WriteString("\n")
	
	for _, profile := range profiles {
		builder.WriteString(fmt.Sprintf(`      <Representation id="%s" bandwidth="%d" width="%d" height="%d" frameRate="%d">`,
			profile.Name, profile.Bitrate*1000, profile.Width, profile.Height, profile.Framerate))
		builder.WriteString("\n")
		
		if isLive {
			builder.WriteString(`        <SegmentTemplate media="$RepresentationID$/segment_$Number$.m4s" `)
			builder.WriteString(`initialization="$RepresentationID$/init.mp4" `)
			builder.WriteString(fmt.Sprintf(`duration="%d"/>`, m.config.SegmentDuration*1000))
		} else {
			builder.WriteString(`        <SegmentList>`)
			builder.WriteString("\n")
			// Add segment list for VOD
			builder.WriteString(`        </SegmentList>`)
		}
		
		builder.WriteString("\n")
		builder.WriteString(`      </Representation>`)
		builder.WriteString("\n")
	}
	
	builder.WriteString(`    </AdaptationSet>`)
	builder.WriteString("\n")
	
	// Audio AdaptationSet (simplified)
	builder.WriteString(`    <AdaptationSet mimeType="audio/mp4" segmentAlignment="true">`)
	builder.WriteString("\n")
	builder.WriteString(`      <Representation id="audio" bandwidth="128000">`)
	builder.WriteString("\n")
	
	if isLive {
		builder.WriteString(`        <SegmentTemplate media="audio/segment_$Number$.m4s" `)
		builder.WriteString(`initialization="audio/init.mp4" `)
		builder.WriteString(fmt.Sprintf(`duration="%d"/>`, m.config.SegmentDuration*1000))
	}
	
	builder.WriteString("\n")
	builder.WriteString(`      </Representation>`)
	builder.WriteString("\n")
	builder.WriteString(`    </AdaptationSet>`)
	builder.WriteString("\n")
	
	builder.WriteString(`  </Period>`)
	builder.WriteString("\n")
	builder.WriteString(`</MPD>`)
	
	return builder.String()
}

// GenerateLowLatencyPlaylist generates LL-HLS playlist
func (m *ManifestGenerator) GenerateLowLatencyPlaylist(segments []SegmentInfo, parts []PartInfo) string {
	var builder strings.Builder
	
	builder.WriteString("#EXTM3U\n")
	builder.WriteString("#EXT-X-VERSION:9\n")
	builder.WriteString(fmt.Sprintf("#EXT-X-TARGETDURATION:%d\n", m.config.SegmentDuration))
	builder.WriteString("#EXT-X-SERVER-CONTROL:CAN-BLOCK-RELOAD=YES\n")
	builder.WriteString("#EXT-X-PART-INF:PART-TARGET=0.33334\n")
	
	// Add segments with parts
	for _, segment := range segments {
		// Add parts for this segment
		for _, part := range parts {
			if part.SegmentNumber == int64(segment.SequenceNumber) {
				builder.WriteString(fmt.Sprintf("#EXT-X-PART:DURATION=%.5f,URI=\"%s\"\n",
					part.Duration, part.Filename))
			}
		}
		
		// Add segment
		builder.WriteString(fmt.Sprintf("#EXTINF:%.3f,\n", segment.Duration))
		builder.WriteString(fmt.Sprintf("%s\n", segment.Filename))
	}
	
	// Add preload hint for next part
	if len(parts) > 0 {
		lastPart := parts[len(parts)-1]
		nextPartNumber := lastPart.PartNumber + 1
		builder.WriteString(fmt.Sprintf("#EXT-X-PRELOAD-HINT:TYPE=PART,URI=\"part_%d_%d.m4s\"\n",
			lastPart.SegmentNumber, nextPartNumber))
	}
	
	return builder.String()
}

// PartInfo contains information about a partial segment (for LL-HLS)
type PartInfo struct {
	Filename      string
	SegmentNumber int64
	PartNumber    int
	Duration      float64
	Independent   bool
}

// getCodecString returns the codec string for a profile
func getCodecString(profile QualityProfile) string {
	// Map profile and level to codec string
	switch profile.Profile {
	case "baseline":
		return "42e01e" // Baseline 3.0
	case "main":
		switch profile.Level {
		case "3.1":
			return "4d401f"
		case "4.0":
			return "4d4028"
		case "4.1":
			return "4d4029"
		default:
			return "4d401f"
		}
	case "high":
		switch profile.Level {
		case "4.0":
			return "640028"
		case "4.1":
			return "640029"
		case "4.2":
			return "64002a"
		case "5.0":
			return "640032"
		case "5.1":
			return "640033"
		default:
			return "640028"
		}
	default:
		return "42e01e"
	}
}