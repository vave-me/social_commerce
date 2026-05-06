#!/bin/bash

# Generate Test HLS Content for Streams Service
# This script creates test video content and converts it to HLS format

set -e

# Configuration
HLS_STORAGE_PATH="${HLS_STORAGE_PATH:-./hls_content}"
TOKEN="eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhdWQiOiJ3d3cuZXhhbXBsZS5jb20iLCJleHAiOjE3NTUzNDI3MjUsImlhdCI6MTc1NTMzOTEyNSwiaXNzIjoidXNlcnNfc2VydmljZSIsImxhdCI6MCwibG9uZyI6MCwibmFtZSI6InN0cmluZyBzdHJpbmciLCJyb2xlIjoiYWRtaW4iLCJzdWIiOiJlOTA3ZDM3Zi1kMzA1LTRlNzAtYjNmZi04MDg3OGZhMzQxZGMiLCJ1c2VybmFtZSI6InN0cmluZyJ9.XXsm8tX3sT-CgS-KZJb79aX4NsfvWsSpH7UZFi_-1Q8"
USER_ID="e907d37f-d305-4e70-b3ff-80878fa341dc"
API_URL="${STREAMS_API_URL:-http://localhost:8080}"

echo "=== Generating Test HLS Content ==="
echo "Storage path: $HLS_STORAGE_PATH"
echo "API URL: $API_URL"

# Create storage directory if it doesn't exist
mkdir -p "$HLS_STORAGE_PATH"

# Function to generate test video using FFmpeg
generate_test_video() {
    local stream_id="$1"
    local title="$2"
    local duration="${3:-60}" # Default 60 seconds
    local resolution="${4:-720p}"
    
    echo "Generating test video for stream: $stream_id ($title)"
    
    # Create stream directory
    local stream_dir="$HLS_STORAGE_PATH/$stream_id"
    mkdir -p "$stream_dir"
    
    # Determine resolution parameters
    case $resolution in
        "1080p")
            width=1920
            height=1080
            bitrate="5000k"
            ;;
        "720p")
            width=1280
            height=720
            bitrate="2500k"
            ;;
        "480p")
            width=854
            height=480
            bitrate="1000k"
            ;;
        *)
            width=640
            height=360
            bitrate="500k"
            ;;
    esac
    
    # Generate test video with color bars and timer using FFmpeg
    ffmpeg -f lavfi -i "testsrc2=size=${width}x${height}:rate=30,format=yuv420p" \
           -f lavfi -i "sine=frequency=1000:sample_rate=48000" \
           -c:v libx264 -preset fast -profile:v main -level 4.0 \
           -b:v $bitrate -maxrate $bitrate -bufsize $((bitrate*2)) \
           -c:a aac -b:a 128k -ar 48000 \
           -t $duration \
           -g 30 -keyint_min 30 -sc_threshold 0 \
           -hls_time 6 \
           -hls_list_size 0 \
           -hls_segment_filename "$stream_dir/segment_%03d.ts" \
           -hls_flags delete_segments+append_list \
           -master_pl_name "master.m3u8" \
           -var_stream_map "v:0,a:0" \
           -y "$stream_dir/playlist.m3u8" 2>/dev/null
    
    # Create master playlist for adaptive streaming
    cat > "$stream_dir/master.m3u8" << EOF
#EXTM3U
#EXT-X-VERSION:3
#EXT-X-STREAM-INF:BANDWIDTH=$((bitrate*1000)),RESOLUTION=${width}x${height}
playlist.m3u8
EOF
    
    echo "✓ Generated HLS content in $stream_dir"
    
    # Also create quality-specific playlists for compatibility
    for quality in 360p 480p 720p 1080p; do
        local quality_dir="$stream_dir/$quality"
        mkdir -p "$quality_dir"
        
        # Link or copy the playlist to quality-specific directory
        if [ "$quality" == "$resolution" ]; then
            cp "$stream_dir/playlist.m3u8" "$quality_dir/playlist.m3u8"
            cp "$stream_dir"/segment_*.ts "$quality_dir/" 2>/dev/null || true
        else
            # Create a simple redirect playlist
            echo "#EXTM3U" > "$quality_dir/playlist.m3u8"
            echo "#EXT-X-VERSION:3" >> "$quality_dir/playlist.m3u8"
            echo "#EXT-X-TARGETDURATION:6" >> "$quality_dir/playlist.m3u8"
            echo "#EXT-X-ENDLIST" >> "$quality_dir/playlist.m3u8"
        fi
    done
}

# Function to create stream via API
create_stream_in_db() {
    local title="$1"
    local description="$2"
    local stream_type="${3:-STREAM_TYPE_MOVIE}"
    local duration="${4:-3600}"
    
    echo "Creating stream in database: $title"
    
    response=$(curl -s -X POST \
        -H "Authorization: Bearer $TOKEN" \
        -H "Content-Type: application/json" \
        -d "{
            \"userId\": \"$USER_ID\",
            \"title\": \"$title\",
            \"description\": \"$description\",
            \"streamType\": \"$stream_type\",
            \"streamUrl\": \"hls://local\",
            \"duration\": $duration,
            \"thumbnailUrl\": \"https://via.placeholder.com/640x360.png?text=$title\"
        }" \
        "$API_URL/api/streams/video/create")
    
    stream_id=$(echo "$response" | grep -o '"streamId":"[^"]*' | cut -d'"' -f4)
    
    if [ -n "$stream_id" ]; then
        echo "✓ Created stream with ID: $stream_id"
        echo "$stream_id"
    else
        echo "✗ Failed to create stream: $response"
        echo ""
    fi
}

# Check if FFmpeg is installed
if ! command -v ffmpeg &> /dev/null; then
    echo "Error: FFmpeg is not installed. Please install FFmpeg first."
    echo "Run: apt-get install ffmpeg"
    exit 1
fi

# Generate test content for different types of streams
echo ""
echo "=== Creating Test Streams ==="

# 1. Movie Stream
stream_id=$(create_stream_in_db \
    "Test Movie: Action Adventure" \
    "An exciting test movie with stunning visuals" \
    "STREAM_TYPE_MOVIE" \
    "7200")
if [ -n "$stream_id" ]; then
    generate_test_video "$stream_id" "Test Movie" 120 "720p"
fi

# 2. Sports Stream
stream_id=$(create_stream_in_db \
    "Live Football: Team A vs Team B" \
    "Premier League match highlights" \
    "STREAM_TYPE_SPORTS" \
    "5400")
if [ -n "$stream_id" ]; then
    generate_test_video "$stream_id" "Football Match" 90 "1080p"
fi

# 3. Documentary Stream
stream_id=$(create_stream_in_db \
    "Nature Documentary: Ocean Life" \
    "Explore the mysteries of the deep ocean" \
    "STREAM_TYPE_DOCUMENTARY" \
    "3600")
if [ -n "$stream_id" ]; then
    generate_test_video "$stream_id" "Ocean Documentary" 60 "720p"
fi

# 4. Educational Stream
stream_id=$(create_stream_in_db \
    "Learn Programming: HLS Streaming" \
    "Complete guide to implementing HLS streaming" \
    "STREAM_TYPE_EDUCATIONAL" \
    "2400")
if [ -n "$stream_id" ]; then
    generate_test_video "$stream_id" "Programming Tutorial" 60 "480p"
fi

# 5. Music Stream
stream_id=$(create_stream_in_db \
    "Live Concert: Rock Festival 2024" \
    "Best performances from the rock festival" \
    "STREAM_TYPE_MUSIC" \
    "10800")
if [ -n "$stream_id" ]; then
    generate_test_video "$stream_id" "Rock Concert" 90 "720p"
fi

echo ""
echo "=== Test Content Generation Complete ==="
echo "You can now access streams at: $API_URL/api/streams/catalog/list"
echo ""
echo "To watch a stream:"
echo "1. Go to http://localhost:3000/streams"
echo "2. Click on any stream card"
echo "3. The HLS player will load the video"
echo ""
echo "HLS endpoints are available at:"
echo "- VOD: $API_URL/api/streams/hls/{streamId}/master.m3u8"
echo "- Segments: $API_URL/api/streams/hls/{streamId}/{quality}/segment_XXX.ts"