#!/bin/bash

# Example script to test live streaming functionality

set -e

# Colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

STREAM_KEY=REDACTED
RTMP_URL="rtmp://localhost:1935/live/${STREAM_KEY}"
HLS_URL="http://localhost:8080/hls/${STREAM_KEY}.m3u8"

echo -e "${GREEN}🎬 Live Streaming Test${NC}"
echo ""
echo "Stream Key: ${STREAM_KEY}"
echo "RTMP URL:   ${RTMP_URL}"
echo "HLS URL:    ${HLS_URL}"
echo ""

# Check if FFmpeg is installed
if ! command -v ffmpeg &> /dev/null; then
    echo -e "${YELLOW}FFmpeg is not installed. Install it with:${NC}"
    echo "  Ubuntu/Debian: sudo apt-get install ffmpeg"
    echo "  macOS: brew install ffmpeg"
    echo "  Fedora: sudo dnf install ffmpeg"
    exit 1
fi

# Generate test video if it doesn't exist
if [ ! -f "test_video.mp4" ]; then
    echo -e "${YELLOW}Generating test video...${NC}"
    ffmpeg -f lavfi -i testsrc=duration=60:size=1280x720:rate=30 \
           -f lavfi -i sine=frequency=1000:duration=60 \
           -c:v libx264 -preset ultrafast -c:a aac \
           test_video.mp4 -y
    echo -e "${GREEN}✅ Test video created${NC}"
fi

echo ""
echo -e "${GREEN}Starting stream...${NC}"
echo "Press Ctrl+C to stop"
echo ""

# Stream the test video
ffmpeg -re -i test_video.mp4 \
       -c:v libx264 -preset veryfast -maxrate 3000k -bufsize 6000k \
       -pix_fmt yuv420p -g 50 -c:a aac -b:a 128k -ac 2 -ar 44100 \
       -f flv "${RTMP_URL}" \
       -loglevel warning

echo ""
echo -e "${GREEN}Stream ended${NC}"