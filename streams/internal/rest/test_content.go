package rest

import (
	"fmt"
	"os"
	"path/filepath"
)

// GenerateTestHLSContent generates test HLS content for development
func GenerateTestHLSContent(storagePath string, streamID string) error {
	// Create directories for different qualities
	qualities := []string{"1080p", "720p", "480p"}
	
	for _, quality := range qualities {
		dir := filepath.Join(storagePath, streamID, quality)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
		
		// Generate a simple media playlist
		playlist := generateTestMediaPlaylist(streamID, quality, 10)
		playlistPath := filepath.Join(dir, "playlist.m3u8")
		if err := os.WriteFile(playlistPath, []byte(playlist), 0644); err != nil {
			return fmt.Errorf("failed to write playlist: %w", err)
		}
		
		// Create dummy segment files (empty for now)
		for i := 0; i < 10; i++ {
			segmentPath := filepath.Join(dir, fmt.Sprintf("segment%d.ts", i))
			// Create a small dummy file with some content
			dummyContent := []byte{0x47, 0x40, 0x00, 0x10, 0x00} // Basic TS packet header
			if err := os.WriteFile(segmentPath, dummyContent, 0644); err != nil {
				return fmt.Errorf("failed to write segment: %w", err)
			}
		}
	}
	
	// Generate master playlist
	masterPlaylist := generateTestMasterPlaylist(streamID)
	masterPath := filepath.Join(storagePath, streamID, "master.m3u8")
	if err := os.WriteFile(masterPath, []byte(masterPlaylist), 0644); err != nil {
		return fmt.Errorf("failed to write master playlist: %w", err)
	}
	
	return nil
}

func generateTestMasterPlaylist(streamID string) string {
	return fmt.Sprintf(`#EXTM3U
#EXT-X-VERSION:3
#EXT-X-STREAM-INF:BANDWIDTH=5000000,RESOLUTION=1920x1080,CODECS="avc1.42c01f,mp4a.40.2"
/hls/%s/1080p/playlist.m3u8
#EXT-X-STREAM-INF:BANDWIDTH=2800000,RESOLUTION=1280x720,CODECS="avc1.42c01f,mp4a.40.2"
/hls/%s/720p/playlist.m3u8
#EXT-X-STREAM-INF:BANDWIDTH=1400000,RESOLUTION=854x480,CODECS="avc1.42c01f,mp4a.40.2"
/hls/%s/480p/playlist.m3u8`, streamID, streamID, streamID)
}

func generateTestMediaPlaylist(streamID, quality string, segmentCount int) string {
	playlist := `#EXTM3U
#EXT-X-VERSION:3
#EXT-X-TARGETDURATION:10
#EXT-X-MEDIA-SEQUENCE:0
#EXT-X-PLAYLIST-TYPE:VOD
`
	
	for i := 0; i < segmentCount; i++ {
		playlist += fmt.Sprintf("#EXTINF:10.0,\nsegment%d.ts\n", i)
	}
	
	playlist += "#EXT-X-ENDLIST\n"
	return playlist
}

// EnsureTestContent ensures test content exists for development
func EnsureTestContent(storagePath string) error {
	// Create test content for a few test streams
	testStreams := []string{"test-stream", "live-test-1", "live-test-2", "vod-test-1"}
	
	for _, streamID := range testStreams {
		// Check if content already exists
		masterPath := filepath.Join(storagePath, streamID, "master.m3u8")
		if _, err := os.Stat(masterPath); os.IsNotExist(err) {
			fmt.Printf("[TEST-CONTENT] Generating test HLS content for stream: %s\n", streamID)
			if err := GenerateTestHLSContent(storagePath, streamID); err != nil {
				return fmt.Errorf("failed to generate test content for %s: %w", streamID, err)
			}
		}
	}
	
	return nil
}