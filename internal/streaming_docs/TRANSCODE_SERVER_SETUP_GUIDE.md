# Transcode Server Setup Guide

## Quick Answer: Yes, They Need Special Configuration

Transcode servers require significant setup beyond just running an application. Here's what's involved:

## 1. Hardware-Level Setup

### GPU Configuration
```bash
# Install NVIDIA drivers (Ubuntu/Debian)
sudo apt update
sudo apt install nvidia-driver-470 nvidia-cuda-toolkit

# Verify GPU detection
nvidia-smi

# Expected output:
# +-----------------------------------------------------------------------------+
# | NVIDIA-SMI 470.129.06   Driver Version: 470.129.06   CUDA Version: 11.4    |
# |-------------------------------+----------------------+----------------------+
# | GPU  Name        Persistence-M| Bus-Id        Disp.A | Volatile Uncorr. ECC |
# | Fan  Temp  Perf  Pwr:Usage/Cap|         Memory-Usage | GPU-Util  Compute M. |
# |   0  NVIDIA A40          On   | 00000000:17:00.0 Off |                    0 |
# |  0%   35C    P8    29W / 300W |      0MiB / 45634MiB |      0%      Default |
# +-----------------------------------------------------------------------------+
```

### Enable GPU Persistence Mode
```bash
# Keeps GPU initialized for lower latency
sudo nvidia-smi -pm 1

# Set GPU to maximum performance mode
sudo nvidia-smi -ac 1215,1410  # For A40
```

### CPU Performance Tuning
```bash
# Disable CPU frequency scaling for consistent performance
echo performance | sudo tee /sys/devices/system/cpu/cpu*/cpufreq/scaling_governor

# Set CPU affinity for NUMA optimization
numactl --hardware  # Check NUMA topology
```

## 2. Operating System Setup

### Kernel Parameters (/etc/sysctl.conf)
```bash
# Network optimizations for streaming
net.core.rmem_max = 134217728
net.core.wmem_max = 134217728
net.ipv4.tcp_rmem = 4096 87380 134217728
net.ipv4.tcp_wmem = 4096 65536 134217728
net.core.netdev_max_backlog = 5000
net.ipv4.tcp_congestion_control = bbr

# Memory and file handling
vm.swappiness = 10
fs.file-max = 2097152
vm.max_map_count = 262144

# Apply settings
sudo sysctl -p
```

### Install Required Software
```bash
# FFmpeg with NVIDIA support
sudo apt install ffmpeg

# Verify NVENC support
ffmpeg -encoders | grep nvenc
# Should show: h264_nvenc, hevc_nvenc

# Additional tools
sudo apt install \
  htop \
  iotop \
  nvtop \  # GPU monitoring
  prometheus-node-exporter
```

## 3. Storage Configuration

### Fast Temporary Storage Setup
```bash
# Create RAM disk for ultra-fast segment writes
sudo mkdir -p /mnt/transcode-temp
sudo mount -t tmpfs -o size=64G tmpfs /mnt/transcode-temp

# Or use NVMe with optimized settings
sudo mkfs.xfs -f /dev/nvme0n1
sudo mount -o noatime,nodiratime /dev/nvme0n1 /mnt/transcode-temp

# Add to /etc/fstab for persistence
echo "tmpfs /mnt/transcode-temp tmpfs size=64G,mode=1777 0 0" | sudo tee -a /etc/fstab
```

## 4. Transcoding Software Setup

### Option A: Simple FFmpeg Script
```bash
#!/bin/bash
# basic-transcode.sh

INPUT_STREAM=$1
STREAM_ID=$2

# Create multiple quality outputs
ffmpeg -hwaccel cuda -hwaccel_output_format cuda \
  -i "$INPUT_STREAM" \
  -c:a aac -ar 48000 \
  -filter_complex "[0:v]split=4[v1][v2][v3][v4]; \
    [v1]scale_npp=3840:2160[v1out]; \
    [v2]scale_npp=1920:1080[v2out]; \
    [v3]scale_npp=1280:720[v3out]; \
    [v4]scale_npp=854:480[v4out]" \
  -map "[v1out]" -c:v h264_nvenc -preset p4 -b:v 25M -maxrate 30M -bufsize 50M /output/${STREAM_ID}_4k.m3u8 \
  -map "[v2out]" -c:v h264_nvenc -preset p4 -b:v 8M -maxrate 10M -bufsize 16M /output/${STREAM_ID}_1080p.m3u8 \
  -map "[v3out]" -c:v h264_nvenc -preset p4 -b:v 4M -maxrate 5M -bufsize 8M /output/${STREAM_ID}_720p.m3u8 \
  -map "[v4out]" -c:v h264_nvenc -preset p4 -b:v 2M -maxrate 2.5M -bufsize 4M /output/${STREAM_ID}_480p.m3u8 \
  -map 0:a -c:a aac -b:a 128k /output/${STREAM_ID}_audio.m3u8
```

### Option B: Production Transcode Application
```go
// transcode-server/main.go
package main

import (
    "context"
    "fmt"
    "os/exec"
    "sync"
)

type TranscodeServer struct {
    maxConcurrent int
    gpuIndex      int
    jobs          chan *TranscodeJob
    wg            sync.WaitGroup
}

type TranscodeJob struct {
    StreamID   string
    InputURL   string
    Qualities  []Quality
    OutputPath string
}

type Quality struct {
    Name       string
    Resolution string
    Bitrate    string
    Preset     string
}

func (ts *TranscodeServer) Start() {
    for i := 0; i < ts.maxConcurrent; i++ {
        ts.wg.Add(1)
        go ts.worker(i)
    }
}

func (ts *TranscodeServer) worker(workerID int) {
    defer ts.wg.Done()
    
    for job := range ts.jobs {
        ts.transcodeStream(job, workerID)
    }
}

func (ts *TranscodeServer) transcodeStream(job *TranscodeJob, workerID int) error {
    // Build FFmpeg command with GPU allocation
    args := []string{
        "-hwaccel", "cuda",
        "-hwaccel_device", fmt.Sprintf("%d", workerID % 2), // Distribute across GPUs
        "-i", job.InputURL,
    }
    
    // Add output for each quality
    for _, q := range job.Qualities {
        args = append(args,
            "-map", "0:v",
            "-map", "0:a",
            "-c:v", "h264_nvenc",
            "-preset", q.Preset,
            "-b:v", q.Bitrate,
            "-s", q.Resolution,
            "-c:a", "aac",
            "-b:a", "128k",
            fmt.Sprintf("%s/%s_%s.m3u8", job.OutputPath, job.StreamID, q.Name),
        )
    }
    
    cmd := exec.Command("ffmpeg", args...)
    return cmd.Run()
}
```

### Option C: Professional Solutions

1. **Wowza Streaming Engine**
```bash
# Install Wowza
sudo dpkg -i WowzaStreamingEngine-4.8.14+4-linux-x64-installer.run

# Configure transcoder
# Edit /usr/local/WowzaStreamingEngine/conf/Server.xml
# Add GPU acceleration settings
```

2. **NVIDIA Video Codec SDK**
```cpp
// Direct NVENC API usage for maximum performance
#include <nvEncodeAPI.h>

class NVENCTranscoder {
    NV_ENCODE_API_FUNCTION_LIST nvenc;
    void* encoder;
    
    void Initialize() {
        // Initialize NVENC
        NvEncodeAPICreateInstance(&nvenc);
        // Create encoder session
        nvenc.nvEncOpenEncodeSessionEx(&params, &encoder);
    }
};
```

## 5. Load Balancing Across GPUs

### GPU Assignment Script
```python
#!/usr/bin/env python3
import subprocess
import psutil
import GPUtil

def get_least_loaded_gpu():
    gpus = GPUtil.getGPUs()
    min_load = 100
    best_gpu = 0
    
    for i, gpu in enumerate(gpus):
        if gpu.load < min_load:
            min_load = gpu.load
            best_gpu = i
    
    return best_gpu

def assign_stream_to_gpu(stream_id):
    gpu_id = get_least_loaded_gpu()
    
    # Update assignment database
    # Start transcode with specific GPU
    cmd = f"./transcode.sh {stream_id} {gpu_id}"
    subprocess.Popen(cmd, shell=True)
```

## 6. Monitoring and Management

### Prometheus Metrics Collection
```yaml
# prometheus.yml
scrape_configs:
  - job_name: 'transcode-gpu'
    static_configs:
      - targets: ['localhost:9400']  # nvidia_gpu_exporter
  
  - job_name: 'transcode-app'
    static_configs:
      - targets: ['localhost:8080']  # Your app metrics
```

### GPU Monitoring Script
```bash
#!/bin/bash
# monitor-gpus.sh

while true; do
    clear
    echo "=== GPU Utilization ==="
    nvidia-smi --query-gpu=index,name,utilization.gpu,utilization.memory,memory.used,memory.total,temperature.gpu --format=csv
    
    echo -e "\n=== Active Transcoding Sessions ==="
    ps aux | grep ffmpeg | grep -v grep | wc -l
    
    echo -e "\n=== Network Throughput ==="
    iftop -t -s 1
    
    sleep 5
done
```

## 7. Service Configuration

### Systemd Service File
```ini
# /etc/systemd/system/transcode-server.service
[Unit]
Description=GPU Transcode Server
After=network.target

[Service]
Type=simple
User=transcode
Group=transcode
WorkingDirectory=/opt/transcode-server
ExecStartPre=/usr/bin/nvidia-smi -pm 1
ExecStart=/opt/transcode-server/bin/transcode-server
Restart=always
RestartSec=5
StandardOutput=append:/var/log/transcode/server.log
StandardError=append:/var/log/transcode/error.log

# Resource limits
LimitNOFILE=1048576
LimitNPROC=65535

# Environment
Environment="CUDA_DEVICE_ORDER=PCI_BUS_ID"
Environment="CUDA_VISIBLE_DEVICES=0,1"

[Install]
WantedBy=multi-user.target
```

### Start and Enable Service
```bash
sudo systemctl daemon-reload
sudo systemctl enable transcode-server
sudo systemctl start transcode-server
sudo systemctl status transcode-server
```

## 8. Optimization Checklist

### Pre-Production Checklist
- [ ] NVIDIA drivers installed and updated
- [ ] GPUs in persistence mode
- [ ] CPU governor set to performance
- [ ] Kernel parameters optimized
- [ ] Fast temporary storage configured
- [ ] Monitoring stack deployed
- [ ] Service configured for auto-start
- [ ] GPU load balancing implemented
- [ ] Error handling and recovery
- [ ] Metrics and alerting setup

### Performance Validation
```bash
# Test single stream transcoding
./benchmark-transcode.sh sample-4k.mp4

# Expected results:
# 4K → Multi-quality: 0.2x realtime (5x faster than realtime)
# GPU utilization: 70-80%
# Memory usage: < 4GB per stream
```

## 9. Common Issues and Solutions

### Issue: "No capable devices found"
```bash
# Solution: Reinstall NVIDIA drivers
sudo apt remove --purge nvidia-*
sudo apt autoremove
sudo reboot
# Reinstall following section 1
```

### Issue: GPU memory errors
```bash
# Solution: Limit concurrent streams
# Edit config to reduce max_concurrent
# Monitor with: nvidia-smi dmon -s m
```

### Issue: Poor performance
```bash
# Check for thermal throttling
nvidia-smi -q -d TEMPERATURE

# Increase GPU fan speed
nvidia-settings -a "[gpu:0]/GPUFanControlState=1"
nvidia-settings -a "[fan:0]/GPUTargetFanSpeed=80"
```

## Summary

**No, you can't just run an application** - transcode servers need:

1. **GPU drivers and CUDA setup**
2. **Kernel and OS optimization**
3. **Fast storage configuration**
4. **Transcoding software (FFmpeg or commercial)**
5. **Load balancing across GPUs**
6. **Monitoring and management**
7. **Service configuration**
8. **Performance tuning**

The setup typically takes 2-3 days per server for initial configuration, then can be automated for additional servers. Most organizations use configuration management tools like Ansible to automate this process.