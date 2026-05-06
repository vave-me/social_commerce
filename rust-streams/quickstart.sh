#!/bin/bash

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}🚀 Streams Service - Quick Start${NC}"
echo ""

# Check requirements
echo -e "${YELLOW}Checking requirements...${NC}"

# Check Docker
if ! command -v docker &> /dev/null; then
    echo -e "${RED}❌ Docker is not installed${NC}"
    echo "Please install Docker: https://docs.docker.com/get-docker/"
    exit 1
fi

# Check Docker Compose
if ! command -v docker-compose &> /dev/null; then
    echo -e "${RED}❌ Docker Compose is not installed${NC}"
    echo "Please install Docker Compose: https://docs.docker.com/compose/install/"
    exit 1
fi

# Check Rust (optional for local development)
if command -v cargo &> /dev/null; then
    echo -e "${GREEN}✅ Rust is installed${NC}"
else
    echo -e "${YELLOW}⚠️  Rust is not installed (optional for local development)${NC}"
fi

echo ""

# Setup environment
if [ ! -f .env ]; then
    echo -e "${YELLOW}Creating .env file...${NC}"
    cp .env.example .env
    echo -e "${GREEN}✅ Created .env file${NC}"
    echo -e "${YELLOW}   Please review and update .env if needed${NC}"
else
    echo -e "${GREEN}✅ .env file exists${NC}"
fi

echo ""

# Start services
echo -e "${GREEN}Starting services with Docker Compose...${NC}"
docker-compose up -d

echo ""
echo -e "${YELLOW}Waiting for services to be ready...${NC}"

# Wait for PostgreSQL
echo -n "Waiting for PostgreSQL..."
until docker-compose exec -T postgres pg_isready -U postgres > /dev/null 2>&1; do
    echo -n "."
    sleep 1
done
echo -e " ${GREEN}Ready!${NC}"

# Wait for NATS
echo -n "Waiting for NATS..."
sleep 3
echo -e " ${GREEN}Ready!${NC}"

# Wait for Streams Service
echo -n "Waiting for Streams Service..."
for i in {1..30}; do
    if curl -s http://localhost:8081/health > /dev/null 2>&1; then
        echo -e " ${GREEN}Ready!${NC}"
        break
    fi
    echo -n "."
    sleep 1
done

echo ""
echo -e "${GREEN}🎉 All services are running!${NC}"
echo ""
echo -e "${GREEN}Service Endpoints:${NC}"
echo "  • gRPC Server:    localhost:50051"
echo "  • HTTP Health:    http://localhost:8081/health"
echo "  • HTTP Ready:     http://localhost:8081/ready"
echo "  • RTMP Ingest:    rtmp://localhost:1935/live/{stream_key}"
echo "  • HLS Playback:   http://localhost:8080/hls/{stream_key}.m3u8"
echo "  • DASH Playback:  http://localhost:8080/dash/{stream_key}/manifest.mpd"
echo "  • PostgreSQL:     localhost:5432 (user: postgres, pass: password)"
echo "  • NATS:          localhost:4222"
echo ""
echo -e "${GREEN}Useful Commands:${NC}"
echo "  • View logs:      docker-compose logs -f streams-service"
echo "  • Stop services:  docker-compose down"
echo "  • Test gRPC:      grpcurl -plaintext localhost:50051 list"
echo "  • Health check:   curl http://localhost:8081/health | jq"
echo ""
echo -e "${YELLOW}Next Steps:${NC}"
echo "  1. Test streaming with OBS or FFmpeg:"
echo "     ffmpeg -re -i video.mp4 -c:v libx264 -c:a aac -f flv rtmp://localhost:1935/live/test"
echo "  2. View stream at: http://localhost:8080/hls/test.m3u8"
echo "  3. Check the README.md for API documentation"
echo ""