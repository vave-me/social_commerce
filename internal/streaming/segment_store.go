package streaming

import (
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"
)

// SegmentStore manages video segments on disk
type SegmentStore struct {
	basePath      string
	logger        *zap.Logger
	segmentsMutex sync.RWMutex
	segments      map[string][]SegmentMetadata // streamID -> segments
}

// SegmentMetadata contains metadata about a segment
type SegmentMetadata struct {
	StreamID       string
	Quality        string
	SequenceNumber int64
	Filename       string
	FilePath       string
	Duration       float64
	Size           int64
	CreatedAt      time.Time
	Uploaded       bool
	UploadedAt     time.Time
}

// NewSegmentStore creates a new segment store
func NewSegmentStore(basePath string, logger *zap.Logger) *SegmentStore {
	return &SegmentStore{
		basePath: basePath,
		logger:   logger,
		segments: make(map[string][]SegmentMetadata),
	}
}

// AddSegment adds a new segment to the store
func (s *SegmentStore) AddSegment(metadata SegmentMetadata) error {
	s.segmentsMutex.Lock()
	defer s.segmentsMutex.Unlock()

	// Verify file exists
	if _, err := os.Stat(metadata.FilePath); err != nil {
		return fmt.Errorf("segment file not found: %w", err)
	}

	// Get file info
	fileInfo, err := os.Stat(metadata.FilePath)
	if err != nil {
		return fmt.Errorf("failed to stat segment file: %w", err)
	}
	metadata.Size = fileInfo.Size()

	// Add to segments map
	key := fmt.Sprintf("%s:%s", metadata.StreamID, metadata.Quality)
	s.segments[key] = append(s.segments[key], metadata)

	// Keep segments sorted by sequence number
	sort.Slice(s.segments[key], func(i, j int) bool {
		return s.segments[key][i].SequenceNumber < s.segments[key][j].SequenceNumber
	})

	s.logger.Debug("Segment added to store",
		zap.String("stream_id", metadata.StreamID),
		zap.String("quality", metadata.Quality),
		zap.Int64("sequence", metadata.SequenceNumber),
		zap.String("filename", metadata.Filename),
		zap.Int64("size", metadata.Size))

	return nil
}

// GetSegments returns segments for a stream and quality
func (s *SegmentStore) GetSegments(streamID, quality string, limit int) []SegmentMetadata {
	s.segmentsMutex.RLock()
	defer s.segmentsMutex.RUnlock()

	key := fmt.Sprintf("%s:%s", streamID, quality)
	segments := s.segments[key]

	if limit > 0 && len(segments) > limit {
		// Return last 'limit' segments
		return segments[len(segments)-limit:]
	}

	return segments
}

// GetSegmentByFilename returns a specific segment by filename
func (s *SegmentStore) GetSegmentByFilename(streamID, quality, filename string) (*SegmentMetadata, error) {
	s.segmentsMutex.RLock()
	defer s.segmentsMutex.RUnlock()

	key := fmt.Sprintf("%s:%s", streamID, quality)
	segments := s.segments[key]

	for _, segment := range segments {
		if segment.Filename == filename {
			return &segment, nil
		}
	}

	return nil, fmt.Errorf("segment not found: %s", filename)
}

// MarkSegmentUploaded marks a segment as uploaded
func (s *SegmentStore) MarkSegmentUploaded(streamID, quality, filename string) error {
	s.segmentsMutex.Lock()
	defer s.segmentsMutex.Unlock()

	key := fmt.Sprintf("%s:%s", streamID, quality)
	segments := s.segments[key]

	for i, segment := range segments {
		if segment.Filename == filename {
			segments[i].Uploaded = true
			segments[i].UploadedAt = time.Now()
			s.segments[key] = segments
			return nil
		}
	}

	return fmt.Errorf("segment not found: %s", filename)
}

// GetNewSegments returns segments that haven't been processed yet
func (s *SegmentStore) GetNewSegments(outputDir string) ([]string, error) {
	files, err := ioutil.ReadDir(outputDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read directory: %w", err)
	}

	var newSegments []string
	for _, file := range files {
		if !file.IsDir() && isSegmentFile(file.Name()) {
			segmentPath := filepath.Join(outputDir, file.Name())
			newSegments = append(newSegments, segmentPath)
		}
	}

	return newSegments, nil
}

// CleanupOldSegments removes segments older than the specified duration
func (s *SegmentStore) CleanupOldSegments(dvrWindowMinutes int) {
	s.segmentsMutex.Lock()
	defer s.segmentsMutex.Unlock()

	cutoffTime := time.Now().Add(-time.Duration(dvrWindowMinutes) * time.Minute)
	deletedCount := 0

	for key, segments := range s.segments {
		var updatedSegments []SegmentMetadata
		
		for _, segment := range segments {
			if segment.CreatedAt.After(cutoffTime) {
				// Keep this segment
				updatedSegments = append(updatedSegments, segment)
			} else if segment.Uploaded {
				// Delete old segment if it's been uploaded
				if err := s.deleteSegmentFile(segment.FilePath); err != nil {
					s.logger.Error("Failed to delete segment file",
						zap.String("file", segment.FilePath),
						zap.Error(err))
				} else {
					deletedCount++
				}
			} else {
				// Keep segment if not uploaded yet, but log warning
				s.logger.Warn("Old segment not uploaded",
					zap.String("stream_id", segment.StreamID),
					zap.String("file", segment.Filename),
					zap.Duration("age", time.Since(segment.CreatedAt)))
				updatedSegments = append(updatedSegments, segment)
			}
		}
		
		if len(updatedSegments) > 0 {
			s.segments[key] = updatedSegments
		} else {
			// No segments left for this key
			delete(s.segments, key)
		}
	}

	if deletedCount > 0 {
		s.logger.Info("Cleaned up old segments",
			zap.Int("deleted_count", deletedCount))
	}
}

// CleanupStream removes all segments for a stream
func (s *SegmentStore) CleanupStream(streamID string) error {
	s.segmentsMutex.Lock()
	defer s.segmentsMutex.Unlock()

	// Find all keys for this stream
	var keysToDelete []string
	for key := range s.segments {
		if strings.HasPrefix(key, streamID+":") {
			keysToDelete = append(keysToDelete, key)
		}
	}

	// Delete segments
	deletedCount := 0
	for _, key := range keysToDelete {
		segments := s.segments[key]
		for _, segment := range segments {
			if err := s.deleteSegmentFile(segment.FilePath); err != nil {
				s.logger.Error("Failed to delete segment file",
					zap.String("file", segment.FilePath),
					zap.Error(err))
			} else {
				deletedCount++
			}
		}
		delete(s.segments, key)
	}

	// Try to remove stream directory
	streamDir := filepath.Join(s.basePath, streamID)
	if err := os.RemoveAll(streamDir); err != nil {
		s.logger.Error("Failed to remove stream directory",
			zap.String("dir", streamDir),
			zap.Error(err))
	}

	s.logger.Info("Cleaned up stream",
		zap.String("stream_id", streamID),
		zap.Int("deleted_segments", deletedCount))

	return nil
}

// GetStreamStats returns statistics for a stream
func (s *SegmentStore) GetStreamStats(streamID string) SegmentStoreStats {
	s.segmentsMutex.RLock()
	defer s.segmentsMutex.RUnlock()

	stats := SegmentStoreStats{
		StreamID:        streamID,
		QualityStats:    make(map[string]QualityStats),
		LastSegmentTime: time.Time{},
	}

	for key, segments := range s.segments {
		if !strings.HasPrefix(key, streamID+":") {
			continue
		}

		quality := strings.TrimPrefix(key, streamID+":")
		qualityStats := QualityStats{
			SegmentCount: len(segments),
		}

		for _, segment := range segments {
			qualityStats.TotalSize += segment.Size
			qualityStats.TotalDuration += segment.Duration
			
			if segment.Uploaded {
				qualityStats.UploadedCount++
			}
			
			if segment.CreatedAt.After(stats.LastSegmentTime) {
				stats.LastSegmentTime = segment.CreatedAt
			}
		}

		if qualityStats.SegmentCount > 0 {
			qualityStats.AverageSize = qualityStats.TotalSize / int64(qualityStats.SegmentCount)
			qualityStats.AverageDuration = qualityStats.TotalDuration / float64(qualityStats.SegmentCount)
		}

		stats.QualityStats[quality] = qualityStats
		stats.TotalSegments += qualityStats.SegmentCount
		stats.TotalSize += qualityStats.TotalSize
	}

	return stats
}

// SegmentStoreStats contains statistics for a stream's segments
type SegmentStoreStats struct {
	StreamID        string
	TotalSegments   int
	TotalSize       int64
	QualityStats    map[string]QualityStats
	LastSegmentTime time.Time
}

// QualityStats contains statistics for a quality level
type QualityStats struct {
	SegmentCount    int
	UploadedCount   int
	TotalSize       int64
	TotalDuration   float64
	AverageSize     int64
	AverageDuration float64
}

// deleteSegmentFile safely deletes a segment file
func (s *SegmentStore) deleteSegmentFile(filePath string) error {
	// Verify the file is within our base path (security check)
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}

	absBasePath, err := filepath.Abs(s.basePath)
	if err != nil {
		return fmt.Errorf("failed to get absolute base path: %w", err)
	}

	if !strings.HasPrefix(absPath, absBasePath) {
		return fmt.Errorf("file path outside base directory: %s", filePath)
	}

	// Delete the file
	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	return nil
}

// isSegmentFile checks if a filename is a video segment
func isSegmentFile(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	return ext == ".ts" || ext == ".m4s" || ext == ".mp4"
}

// WatchDirectory watches a directory for new segments
func (s *SegmentStore) WatchDirectory(streamID, quality, directory string) (<-chan string, error) {
	// Verify directory exists
	if _, err := os.Stat(directory); err != nil {
		return nil, fmt.Errorf("directory not found: %w", err)
	}

	segmentChan := make(chan string, 100)

	go func() {
		defer close(segmentChan)
		
		knownFiles := make(map[string]bool)
		ticker := time.NewTicker(100 * time.Millisecond) // Poll every 100ms for low latency
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				files, err := ioutil.ReadDir(directory)
				if err != nil {
					s.logger.Error("Failed to read directory",
						zap.String("dir", directory),
						zap.Error(err))
					return
				}

				for _, file := range files {
					if file.IsDir() || !isSegmentFile(file.Name()) {
						continue
					}

					if !knownFiles[file.Name()] {
						knownFiles[file.Name()] = true
						segmentPath := filepath.Join(directory, file.Name())
						
						// Add to store
						metadata := SegmentMetadata{
							StreamID:   streamID,
							Quality:    quality,
							Filename:   file.Name(),
							FilePath:   segmentPath,
							CreatedAt:  time.Now(),
						}
						
						if err := s.AddSegment(metadata); err != nil {
							s.logger.Error("Failed to add segment to store",
								zap.String("file", file.Name()),
								zap.Error(err))
						}
						
						// Send to channel
						select {
						case segmentChan <- segmentPath:
						default:
							s.logger.Warn("Segment channel full, dropping segment",
								zap.String("file", file.Name()))
						}
					}
				}
			}
		}
	}()

	return segmentChan, nil
}

// HealthCheck verifies that the segment store is healthy
func (s *SegmentStore) HealthCheck() error {
	// Check if base path is accessible
	if _, err := os.Stat(s.basePath); err != nil {
		return fmt.Errorf("segment store base path not accessible: %w", err)
	}
	
	// Try to create a test file to verify write permissions
	testFile := filepath.Join(s.basePath, ".health_check")
	if err := ioutil.WriteFile(testFile, []byte("health check"), 0644); err != nil {
		return fmt.Errorf("segment store not writable: %w", err)
	}
	
	// Clean up test file
	os.Remove(testFile)
	
	return nil
}