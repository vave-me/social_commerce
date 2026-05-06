package transcoding

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"
)

// GPUTranscoder handles hardware-accelerated video transcoding
type GPUTranscoder struct {
	config       *GPUConfig
	logger       zerolog.Logger
	jobs         chan *TranscodeJob
	workers      int
	gpuAllocator *GPUAllocator
	mu           sync.RWMutex
}

// GPUConfig contains GPU transcoding configuration
type GPUConfig struct {
	// Hardware acceleration type
	Acceleration AccelerationType
	
	// GPU devices (for multi-GPU systems)
	GPUDevices []GPUDevice
	
	// Encoder settings
	EncoderPreset   string // ultrafast, superfast, veryfast, faster, fast, medium, slow
	EncoderProfile  string // baseline, main, high
	EncoderLevel    string // 3.0, 3.1, 4.0, 4.1, 5.0, 5.1
	
	// Quality settings
	CRF             int    // Constant Rate Factor (0-51, lower is better)
	MaxBitrate      int    // Maximum bitrate in kbps
	BufferSize      int    // VBV buffer size in kbps
	
	// Performance settings
	MaxParallelJobs int
	GPUMemoryLimit  int64 // In MB
	
	// Output formats
	OutputFormats []OutputFormat
}

// AccelerationType defines hardware acceleration types
type AccelerationType string

const (
	AccelerationNVENC     AccelerationType = "nvenc"      // NVIDIA NVENC
	AccelerationQSV       AccelerationType = "qsv"        // Intel Quick Sync
	AccelerationVAAPI     AccelerationType = "vaapi"      // VA-API (Linux)
	AccelerationVideoToolbox AccelerationType = "videotoolbox" // macOS VideoToolbox
	AccelerationAMF       AccelerationType = "amf"        // AMD AMF
	AccelerationNone      AccelerationType = "none"       // Software encoding
)

// GPUDevice represents a GPU device
type GPUDevice struct {
	ID           int
	Name         string
	Type         string // nvidia, amd, intel
	MemoryTotal  int64  // In MB
	MemoryUsed   int64  // In MB
	Utilization  int    // Percentage
	Temperature  int    // Celsius
	PowerDraw    int    // Watts
	Available    bool
}

// TranscodeJob represents a transcoding job
type TranscodeJob struct {
	ID           string
	InputPath    string
	OutputPath   string
	Profile      *TranscodeProfile
	Priority     int
	StartTime    time.Time
	EndTime      time.Time
	Status       JobStatus
	Progress     float64
	Error        error
	GPUDevice    int
	CallbackFunc func(job *TranscodeJob)
}

// JobStatus represents job status
type JobStatus string

const (
	JobStatusQueued     JobStatus = "queued"
	JobStatusProcessing JobStatus = "processing"
	JobStatusCompleted  JobStatus = "completed"
	JobStatusFailed     JobStatus = "failed"
	JobStatusCancelled  JobStatus = "cancelled"
)

// TranscodeProfile defines transcoding parameters
type TranscodeProfile struct {
	Name       string
	Width      int
	Height     int
	Bitrate    int    // Target bitrate in kbps
	MaxBitrate int    // Maximum bitrate in kbps
	Framerate  int    // Target framerate
	Codec      string // h264, h265, av1, vp9
	PixelFormat string // yuv420p, yuv422p, yuv444p
	AudioCodec string // aac, opus, mp3
	AudioBitrate int   // Audio bitrate in kbps
	TwoPass    bool   // Enable two-pass encoding
	HDR        bool   // Preserve HDR metadata
}

// OutputFormat defines output format settings
type OutputFormat struct {
	Container   string // mp4, webm, ts
	Segments    bool   // Generate segments for HLS/DASH
	SegmentTime int    // Segment duration in seconds
}

// GPUAllocator manages GPU resource allocation
type GPUAllocator struct {
	devices      []GPUDevice
	allocations  map[int]int // GPU ID -> active jobs count
	memoryUsage  map[int]int64 // GPU ID -> memory usage in MB
	mu           sync.Mutex
}

// NewGPUTranscoder creates a new GPU transcoder
func NewGPUTranscoder(config *GPUConfig, logger zerolog.Logger) (*GPUTranscoder, error) {
	// Detect available GPUs
	gpuDevices, err := detectGPUs(config.Acceleration)
	if err != nil {
		logger.Warn().Err(err).Msg("Failed to detect GPUs, falling back to software encoding")
		config.Acceleration = AccelerationNone
	}
	
	if len(gpuDevices) > 0 {
		config.GPUDevices = gpuDevices
	}
	
	// Determine worker count
	workers := config.MaxParallelJobs
	if workers == 0 {
		if len(gpuDevices) > 0 {
			workers = len(gpuDevices) * 2 // 2 jobs per GPU
		} else {
			workers = runtime.NumCPU() / 2
		}
	}
	
	allocator := &GPUAllocator{
		devices:     gpuDevices,
		allocations: make(map[int]int),
		memoryUsage: make(map[int]int64),
	}
	
	return &GPUTranscoder{
		config:       config,
		logger:       logger,
		jobs:         make(chan *TranscodeJob, workers*2),
		workers:      workers,
		gpuAllocator: allocator,
	}, nil
}

// Start starts the GPU transcoder
func (gt *GPUTranscoder) Start(ctx context.Context) {
	// Start worker pool
	for i := 0; i < gt.workers; i++ {
		go gt.worker(ctx, i)
	}
	
	// Start GPU monitor
	go gt.monitorGPUs(ctx)
	
	gt.logger.Info().
		Int("workers", gt.workers).
		Int("gpus", len(gt.config.GPUDevices)).
		Str("acceleration", string(gt.config.Acceleration)).
		Msg("GPU transcoder started")
}

// SubmitJob submits a transcoding job
func (gt *GPUTranscoder) SubmitJob(job *TranscodeJob) error {
	job.Status = JobStatusQueued
	job.StartTime = time.Now()
	
	select {
	case gt.jobs <- job:
		gt.logger.Info().Str("job_id", job.ID).Msg("Transcoding job queued")
		return nil
	default:
		return fmt.Errorf("job queue full")
	}
}

// worker processes transcoding jobs
func (gt *GPUTranscoder) worker(ctx context.Context, workerID int) {
	for {
		select {
		case <-ctx.Done():
			return
		case job := <-gt.jobs:
			gt.processJob(ctx, job, workerID)
		}
	}
}

// processJob processes a single transcoding job
func (gt *GPUTranscoder) processJob(ctx context.Context, job *TranscodeJob, workerID int) {
	job.Status = JobStatusProcessing
	
	// Allocate GPU if available
	gpuID := gt.gpuAllocator.AllocateGPU(job)
	job.GPUDevice = gpuID
	defer gt.gpuAllocator.ReleaseGPU(gpuID)
	
	gt.logger.Info().
		Str("job_id", job.ID).
		Int("worker", workerID).
		Int("gpu", gpuID).
		Msg("Starting transcoding job")
	
	// Build FFmpeg command
	cmd := gt.buildFFmpegCommand(job, gpuID)
	
	// Execute transcoding
	if err := gt.executeTranscode(ctx, cmd, job); err != nil {
		job.Status = JobStatusFailed
		job.Error = err
		gt.logger.Error().Err(err).Str("job_id", job.ID).Msg("Transcoding failed")
	} else {
		job.Status = JobStatusCompleted
		job.Progress = 100.0
		gt.logger.Info().Str("job_id", job.ID).Dur("duration", time.Since(job.StartTime)).Msg("Transcoding completed")
	}
	
	job.EndTime = time.Now()
	
	// Execute callback if provided
	if job.CallbackFunc != nil {
		job.CallbackFunc(job)
	}
}

// buildFFmpegCommand builds the FFmpeg command for transcoding
func (gt *GPUTranscoder) buildFFmpegCommand(job *TranscodeJob, gpuID int) *exec.Cmd {
	args := []string{
		"-i", job.InputPath,
		"-y", // Overwrite output file
	}
	
	// Add hardware acceleration flags
	switch gt.config.Acceleration {
	case AccelerationNVENC:
		args = append(args, gt.buildNVENCArgs(job, gpuID)...)
	case AccelerationQSV:
		args = append(args, gt.buildQSVArgs(job, gpuID)...)
	case AccelerationVAAPI:
		args = append(args, gt.buildVAAPIArgs(job, gpuID)...)
	case AccelerationVideoToolbox:
		args = append(args, gt.buildVideoToolboxArgs(job)...)
	case AccelerationAMF:
		args = append(args, gt.buildAMFArgs(job, gpuID)...)
	default:
		args = append(args, gt.buildSoftwareArgs(job)...)
	}
	
	// Add output path
	args = append(args, job.OutputPath)
	
	return exec.Command("ffmpeg", args...)
}

// buildNVENCArgs builds NVENC-specific FFmpeg arguments
func (gt *GPUTranscoder) buildNVENCArgs(job *TranscodeJob, gpuID int) []string {
	profile := job.Profile
	args := []string{
		"-hwaccel", "cuda",
		"-hwaccel_device", fmt.Sprintf("%d", gpuID),
		"-c:v", fmt.Sprintf("%s_nvenc", profile.Codec), // h264_nvenc, hevc_nvenc
	}
	
	// Video settings
	if profile.Width > 0 && profile.Height > 0 {
		args = append(args, "-vf", fmt.Sprintf("scale_cuda=%d:%d", profile.Width, profile.Height))
	}
	
	args = append(args,
		"-preset", gt.config.EncoderPreset,
		"-profile:v", gt.config.EncoderProfile,
		"-level", gt.config.EncoderLevel,
		"-b:v", fmt.Sprintf("%dk", profile.Bitrate),
		"-maxrate", fmt.Sprintf("%dk", profile.MaxBitrate),
		"-bufsize", fmt.Sprintf("%dk", gt.config.BufferSize),
		"-g", fmt.Sprintf("%d", profile.Framerate*2), // GOP size
		"-r", fmt.Sprintf("%d", profile.Framerate),
	)
	
	// Enable B-frames for better compression
	args = append(args, "-bf", "2", "-b_ref_mode", "middle")
	
	// Audio settings
	args = append(args,
		"-c:a", profile.AudioCodec,
		"-b:a", fmt.Sprintf("%dk", profile.AudioBitrate),
	)
	
	// HDR preservation if needed
	if profile.HDR {
		args = append(args,
			"-color_primaries", "bt2020",
			"-color_trc", "smpte2084",
			"-colorspace", "bt2020nc",
		)
	}
	
	return args
}

// buildQSVArgs builds Intel Quick Sync arguments
func (gt *GPUTranscoder) buildQSVArgs(job *TranscodeJob, gpuID int) []string {
	profile := job.Profile
	args := []string{
		"-hwaccel", "qsv",
		"-c:v", fmt.Sprintf("%s_qsv", profile.Codec), // h264_qsv, hevc_qsv
	}
	
	// Video settings
	if profile.Width > 0 && profile.Height > 0 {
		args = append(args, "-vf", fmt.Sprintf("scale_qsv=%d:%d", profile.Width, profile.Height))
	}
	
	args = append(args,
		"-preset", gt.config.EncoderPreset,
		"-profile:v", gt.config.EncoderProfile,
		"-level", gt.config.EncoderLevel,
		"-b:v", fmt.Sprintf("%dk", profile.Bitrate),
		"-maxrate", fmt.Sprintf("%dk", profile.MaxBitrate),
		"-bufsize", fmt.Sprintf("%dk", gt.config.BufferSize),
		"-g", fmt.Sprintf("%d", profile.Framerate*2),
		"-r", fmt.Sprintf("%d", profile.Framerate),
	)
	
	// Audio settings
	args = append(args,
		"-c:a", profile.AudioCodec,
		"-b:a", fmt.Sprintf("%dk", profile.AudioBitrate),
	)
	
	return args
}

// buildVAAPIArgs builds VA-API arguments for Linux
func (gt *GPUTranscoder) buildVAAPIArgs(job *TranscodeJob, gpuID int) []string {
	profile := job.Profile
	args := []string{
		"-hwaccel", "vaapi",
		"-hwaccel_device", fmt.Sprintf("/dev/dri/renderD%d", 128+gpuID),
		"-hwaccel_output_format", "vaapi",
		"-c:v", fmt.Sprintf("%s_vaapi", profile.Codec), // h264_vaapi, hevc_vaapi
	}
	
	// Video settings with VA-API filter
	if profile.Width > 0 && profile.Height > 0 {
		args = append(args, "-vf", fmt.Sprintf("scale_vaapi=%d:%d", profile.Width, profile.Height))
	}
	
	args = append(args,
		"-profile:v", gt.config.EncoderProfile,
		"-level", gt.config.EncoderLevel,
		"-b:v", fmt.Sprintf("%dk", profile.Bitrate),
		"-maxrate", fmt.Sprintf("%dk", profile.MaxBitrate),
		"-bufsize", fmt.Sprintf("%dk", gt.config.BufferSize),
		"-g", fmt.Sprintf("%d", profile.Framerate*2),
		"-r", fmt.Sprintf("%d", profile.Framerate),
	)
	
	// Audio settings
	args = append(args,
		"-c:a", profile.AudioCodec,
		"-b:a", fmt.Sprintf("%dk", profile.AudioBitrate),
	)
	
	return args
}

// buildVideoToolboxArgs builds VideoToolbox arguments for macOS
func (gt *GPUTranscoder) buildVideoToolboxArgs(job *TranscodeJob) []string {
	profile := job.Profile
	args := []string{
		"-c:v", fmt.Sprintf("%s_videotoolbox", profile.Codec), // h264_videotoolbox, hevc_videotoolbox
	}
	
	// Video settings
	if profile.Width > 0 && profile.Height > 0 {
		args = append(args, "-vf", fmt.Sprintf("scale=%d:%d", profile.Width, profile.Height))
	}
	
	args = append(args,
		"-profile:v", gt.config.EncoderProfile,
		"-level", gt.config.EncoderLevel,
		"-b:v", fmt.Sprintf("%dk", profile.Bitrate),
		"-maxrate", fmt.Sprintf("%dk", profile.MaxBitrate),
		"-bufsize", fmt.Sprintf("%dk", gt.config.BufferSize),
		"-g", fmt.Sprintf("%d", profile.Framerate*2),
		"-r", fmt.Sprintf("%d", profile.Framerate),
	)
	
	// Audio settings
	args = append(args,
		"-c:a", profile.AudioCodec,
		"-b:a", fmt.Sprintf("%dk", profile.AudioBitrate),
	)
	
	return args
}

// buildAMFArgs builds AMD AMF arguments
func (gt *GPUTranscoder) buildAMFArgs(job *TranscodeJob, gpuID int) []string {
	profile := job.Profile
	args := []string{
		"-c:v", fmt.Sprintf("%s_amf", profile.Codec), // h264_amf, hevc_amf
	}
	
	// Video settings
	if profile.Width > 0 && profile.Height > 0 {
		args = append(args, "-vf", fmt.Sprintf("scale=%d:%d", profile.Width, profile.Height))
	}
	
	args = append(args,
		"-profile:v", gt.config.EncoderProfile,
		"-level", gt.config.EncoderLevel,
		"-b:v", fmt.Sprintf("%dk", profile.Bitrate),
		"-maxrate", fmt.Sprintf("%dk", profile.MaxBitrate),
		"-bufsize", fmt.Sprintf("%dk", gt.config.BufferSize),
		"-g", fmt.Sprintf("%d", profile.Framerate*2),
		"-r", fmt.Sprintf("%d", profile.Framerate),
	)
	
	// Audio settings
	args = append(args,
		"-c:a", profile.AudioCodec,
		"-b:a", fmt.Sprintf("%dk", profile.AudioBitrate),
	)
	
	return args
}

// buildSoftwareArgs builds software encoding arguments
func (gt *GPUTranscoder) buildSoftwareArgs(job *TranscodeJob) []string {
	profile := job.Profile
	args := []string{
		"-c:v", profile.Codec, // libx264, libx265, libvpx-vp9, libaom-av1
	}
	
	// Video settings
	if profile.Width > 0 && profile.Height > 0 {
		args = append(args, "-vf", fmt.Sprintf("scale=%d:%d", profile.Width, profile.Height))
	}
	
	args = append(args,
		"-preset", gt.config.EncoderPreset,
		"-profile:v", gt.config.EncoderProfile,
		"-level", gt.config.EncoderLevel,
		"-crf", fmt.Sprintf("%d", gt.config.CRF),
		"-b:v", fmt.Sprintf("%dk", profile.Bitrate),
		"-maxrate", fmt.Sprintf("%dk", profile.MaxBitrate),
		"-bufsize", fmt.Sprintf("%dk", gt.config.BufferSize),
		"-g", fmt.Sprintf("%d", profile.Framerate*2),
		"-r", fmt.Sprintf("%d", profile.Framerate),
		"-pix_fmt", profile.PixelFormat,
	)
	
	// Enable multi-threading
	args = append(args, "-threads", fmt.Sprintf("%d", runtime.NumCPU()))
	
	// Audio settings
	args = append(args,
		"-c:a", profile.AudioCodec,
		"-b:a", fmt.Sprintf("%dk", profile.AudioBitrate),
	)
	
	// Two-pass encoding for better quality
	if profile.TwoPass {
		// This would need special handling for two-pass
		args = append(args, "-pass", "1", "-passlogfile", "/tmp/ffmpeg-pass")
	}
	
	return args
}

// executeTranscode executes the transcoding command
func (gt *GPUTranscoder) executeTranscode(ctx context.Context, cmd *exec.Cmd, job *TranscodeJob) error {
	// Create output directory if it doesn't exist
	outputDir := filepath.Dir(job.OutputPath)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}
	
	// Start the command
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start ffmpeg: %w", err)
	}
	
	// Wait for completion or cancellation
	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()
	
	select {
	case <-ctx.Done():
		cmd.Process.Kill()
		return ctx.Err()
	case err := <-done:
		return err
	}
}

// monitorGPUs monitors GPU status
func (gt *GPUTranscoder) monitorGPUs(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			gt.updateGPUStatus()
		}
	}
}

// updateGPUStatus updates GPU device status
func (gt *GPUTranscoder) updateGPUStatus() {
	for i := range gt.config.GPUDevices {
		device := &gt.config.GPUDevices[i]
		
		// Update GPU metrics based on acceleration type
		switch gt.config.Acceleration {
		case AccelerationNVENC:
			gt.updateNVIDIAStatus(device)
		case AccelerationQSV:
			gt.updateIntelStatus(device)
		case AccelerationAMF:
			gt.updateAMDStatus(device)
		}
	}
}

// updateNVIDIAStatus updates NVIDIA GPU status using nvidia-smi
func (gt *GPUTranscoder) updateNVIDIAStatus(device *GPUDevice) {
	cmd := exec.Command("nvidia-smi",
		"--query-gpu=memory.used,memory.total,utilization.gpu,temperature.gpu,power.draw",
		"--format=csv,noheader,nounits",
		"-i", fmt.Sprintf("%d", device.ID))
	
	output, err := cmd.Output()
	if err != nil {
		device.Available = false
		return
	}
	
	// Parse nvidia-smi output
	fields := strings.Split(strings.TrimSpace(string(output)), ", ")
	if len(fields) >= 5 {
		fmt.Sscanf(fields[0], "%d", &device.MemoryUsed)
		fmt.Sscanf(fields[1], "%d", &device.MemoryTotal)
		fmt.Sscanf(fields[2], "%d", &device.Utilization)
		fmt.Sscanf(fields[3], "%d", &device.Temperature)
		fmt.Sscanf(fields[4], "%d", &device.PowerDraw)
		device.Available = true
	}
}

// updateIntelStatus updates Intel GPU status
func (gt *GPUTranscoder) updateIntelStatus(device *GPUDevice) {
	// Intel GPU monitoring would use intel_gpu_top or similar
	// This is a placeholder
	device.Available = true
}

// updateAMDStatus updates AMD GPU status
func (gt *GPUTranscoder) updateAMDStatus(device *GPUDevice) {
	// AMD GPU monitoring would use rocm-smi or similar
	// This is a placeholder
	device.Available = true
}

// AllocateGPU allocates a GPU for a job
func (ga *GPUAllocator) AllocateGPU(job *TranscodeJob) int {
	ga.mu.Lock()
	defer ga.mu.Unlock()
	
	// Find GPU with lowest utilization
	selectedGPU := -1
	minJobs := int(^uint(0) >> 1) // Max int
	
	for i, device := range ga.devices {
		if !device.Available {
			continue
		}
		
		jobs := ga.allocations[i]
		if jobs < minJobs {
			minJobs = jobs
			selectedGPU = i
		}
	}
	
	// If no GPU available, use CPU (return -1)
	if selectedGPU == -1 {
		return -1
	}
	
	ga.allocations[selectedGPU]++
	return selectedGPU
}

// ReleaseGPU releases a GPU allocation
func (ga *GPUAllocator) ReleaseGPU(gpuID int) {
	if gpuID < 0 {
		return // CPU job
	}
	
	ga.mu.Lock()
	defer ga.mu.Unlock()
	
	if ga.allocations[gpuID] > 0 {
		ga.allocations[gpuID]--
	}
}

// detectGPUs detects available GPUs based on acceleration type
func detectGPUs(acceleration AccelerationType) ([]GPUDevice, error) {
	var devices []GPUDevice
	
	switch acceleration {
	case AccelerationNVENC:
		devices = detectNVIDIAGPUs()
	case AccelerationQSV:
		devices = detectIntelGPUs()
	case AccelerationAMF:
		devices = detectAMDGPUs()
	case AccelerationVAAPI:
		devices = detectVAAPIDevices()
	case AccelerationVideoToolbox:
		// VideoToolbox doesn't expose individual GPUs
		if runtime.GOOS == "darwin" {
			devices = []GPUDevice{{
				ID:        0,
				Name:      "VideoToolbox",
				Type:      "apple",
				Available: true,
			}}
		}
	}
	
	if len(devices) == 0 {
		return nil, fmt.Errorf("no compatible GPUs found for %s", acceleration)
	}
	
	return devices, nil
}

// detectNVIDIAGPUs detects NVIDIA GPUs
func detectNVIDIAGPUs() []GPUDevice {
	cmd := exec.Command("nvidia-smi", "--query-gpu=index,name", "--format=csv,noheader")
	output, err := cmd.Output()
	if err != nil {
		return nil
	}
	
	var devices []GPUDevice
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	
	for _, line := range lines {
		fields := strings.Split(line, ", ")
		if len(fields) >= 2 {
			var id int
			fmt.Sscanf(fields[0], "%d", &id)
			devices = append(devices, GPUDevice{
				ID:        id,
				Name:      fields[1],
				Type:      "nvidia",
				Available: true,
			})
		}
	}
	
	return devices
}

// detectIntelGPUs detects Intel GPUs
func detectIntelGPUs() []GPUDevice {
	// Check for Intel GPU render nodes
	var devices []GPUDevice
	
	// On Linux, check /dev/dri/renderD*
	if runtime.GOOS == "linux" {
		for i := 128; i < 144; i++ {
			path := fmt.Sprintf("/dev/dri/renderD%d", i)
			if _, err := os.Stat(path); err == nil {
				devices = append(devices, GPUDevice{
					ID:        i - 128,
					Name:      fmt.Sprintf("Intel GPU %d", i-128),
					Type:      "intel",
					Available: true,
				})
			}
		}
	}
	
	return devices
}

// detectAMDGPUs detects AMD GPUs
func detectAMDGPUs() []GPUDevice {
	// Similar to Intel, check for AMD render nodes
	// This would use rocm-smi for more detailed info
	return detectIntelGPUs() // Simplified for now
}

// detectVAAPIDevices detects VA-API devices
func detectVAAPIDevices() []GPUDevice {
	// VA-API uses the same render nodes as Intel/AMD
	return detectIntelGPUs()
}

// GetJobStatus returns the status of a transcoding job
func (gt *GPUTranscoder) GetJobStatus(jobID string) *JobStatus {
	// This would query from a job tracking system
	return nil
}

// CancelJob cancels a transcoding job
func (gt *GPUTranscoder) CancelJob(jobID string) error {
	// This would cancel the job if it's running
	return nil
}

// GetGPUStats returns GPU statistics
func (gt *GPUTranscoder) GetGPUStats() []GPUDevice {
	return gt.config.GPUDevices
}