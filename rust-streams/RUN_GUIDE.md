# 🚀 Complete Guide to Run the Streams Service

## Option 1: Quick Start with Docker (Recommended)

### 1. Prerequisites
```bash
# Install Docker and Docker Compose if not already installed
# Ubuntu/Debian:
sudo apt-get update
sudo apt-get install docker.io docker-compose

# macOS:
# Install Docker Desktop from https://www.docker.com/products/docker-desktop

# Verify installation
docker --version
docker-compose --version
```

### 2. Quick Start
```bash
# Clone or navigate to the project
cd <workspace-root>/classified/rust-streams

# Run the quick start script
./quickstart.sh
```

That's it! The service is now running. Skip to "Testing the Service" section.

## Option 2: Step-by-Step Docker Setup

### 1. Setup Environment
```bash
# Copy environment file
cp .env.example .env

# Edit .env if needed (optional)
nano .env
```

### 2. Start All Services
```bash
# Start all services in the background
docker-compose up -d

# Check if services are running
docker-compose ps

# View logs
docker-compose logs -f
```

### 3. Verify Services
```bash
# Check health endpoint
curl http://localhost:8081/health

# Expected response:
# {"status":"healthy","service":"streams-service","version":"0.1.0"}
```

## Option 3: Local Development (Without Docker)

### 1. Install Rust
```bash
# Install Rust
curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | sh
source $HOME/.cargo/env

# Verify installation
rustc --version
cargo --version
```

### 2. Install Dependencies
```bash
# Install PostgreSQL
sudo apt-get install postgresql postgresql-contrib

# Install NATS
wget https://github.com/nats-io/nats-server/releases/download/v2.10.0/nats-server-v2.10.0-linux-amd64.tar.gz
tar -xzf nats-server-v2.10.0-linux-amd64.tar.gz
sudo mv nats-server-v2.10.0-linux-amd64/nats-server /usr/local/bin/

# Install SQLx CLI for migrations
cargo install sqlx-cli --no-default-features --features postgres
```

### 3. Setup Database
```bash
# Start PostgreSQL
sudo systemctl start postgresql

# Create database
sudo -u postgres psql -c "CREATE DATABASE streams;"
sudo -u postgres psql -c "ALTER USER postgres PASSWORD 'password';"

# Run migrations
export DATABASE_URL="postgres://postgres:password@localhost/streams"
sqlx migrate run
```

### 4. Start NATS
```bash
# Start NATS with JetStream
nats-server -js
```

### 5. Build and Run the Service
```bash
# Build the service
cargo build --release

# Run the service
./target/release/streams-service

# Or run in development mode with auto-reload
cargo install cargo-watch
cargo watch -x run
```

## Testing the Service

### 1. Test Health Endpoints
```bash
# Health check
curl http://localhost:8081/health | jq

# Readiness check
curl http://localhost:8081/ready | jq
```

### 2. Test gRPC with grpcurl
```bash
# Install grpcurl
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest

# List available services
grpcurl -plaintext localhost:50051 list

# Get streams (public endpoint)
grpcurl -plaintext localhost:50051 streams.v1.StreamsService/GetStreams

# Create a stream (requires auth token)
grpcurl -plaintext \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{"title": "My Test Stream", "stream_type": 1}' \
  localhost:50051 streams.v1.StreamsService/CreateStream
```

### 3. Test with Rust Client
```bash
# Run the example gRPC client
cargo run --example grpc_client
```

### 4. Test Live Streaming

#### Using the test script:
```bash
cd examples
./test_streaming.sh
```

#### Using FFmpeg manually:
```bash
# Stream a video file
ffmpeg -re -i video.mp4 \
  -c:v libx264 -preset veryfast \
  -c:a aac -b:a 128k \
  -f flv rtmp://localhost:1935/live/mystream

# View the stream
vlc http://localhost:8080/hls/mystream.m3u8
# or
mpv http://localhost:8080/hls/mystream.m3u8
```

#### Using OBS Studio:
1. Open OBS Studio
2. Settings → Stream
3. Service: Custom
4. Server: `rtmp://localhost:1935/live`
5. Stream Key: `mystream`
6. Start Streaming

### 5. Test with Postman/Insomnia

Import this gRPC reflection URL:
```
localhost:50051
```

## Using Make Commands

```bash
# Show all available commands
make help

# Quick development setup
make setup

# Run in development mode
make dev

# Run tests
make test

# Start with Docker
make docker-up

# Stop Docker services
make docker-down

# View logs
make docker-logs

# Reset database
make db-reset
```

## Common Operations

### View Logs
```bash
# Docker logs
docker-compose logs -f streams-service

# All services
docker-compose logs -f

# Specific service
docker-compose logs -f postgres
docker-compose logs -f nats
```

### Connect to Database
```bash
# Connect to PostgreSQL
docker-compose exec postgres psql -U postgres -d streams

# Some useful queries
SELECT * FROM events LIMIT 10;
SELECT * FROM streams;
SELECT * FROM live_streams;
```

### Monitor Services
```bash
# Monitor health in real-time
watch -n 2 'curl -s http://localhost:8081/health | jq'

# Check NATS
curl http://localhost:8222/varz

# Check nginx-rtmp stats
curl http://localhost:8080/stat
```

## Troubleshooting

### Port Already in Use
```bash
# Find process using port
sudo lsof -i :50051
sudo lsof -i :8081

# Kill process
kill -9 <PID>
```

### Docker Issues
```bash
# Clean up everything
docker-compose down -v
docker system prune -a

# Restart Docker
sudo systemctl restart docker
```

### Database Connection Issues
```bash
# Check PostgreSQL is running
docker-compose ps postgres

# Test connection
docker-compose exec postgres pg_isready -U postgres

# View PostgreSQL logs
docker-compose logs postgres
```

### Build Issues
```bash
# Clean and rebuild
cargo clean
cargo build --release

# Update dependencies
cargo update
```

## Production Deployment

### Using Docker
```bash
# Build production image
docker build -t streams-service:latest .

# Run with production config
docker run -d \
  --name streams-service \
  -p 50051:50051 \
  -p 8081:8081 \
  -e DATABASE_URL=postgres://user:pass@db:5432/streams \
  -e JWT_SECRET=production-secret \
  streams-service:latest
```

### Using Kubernetes
```yaml
# Save as k8s-deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: streams-service
spec:
  replicas: 3
  selector:
    matchLabels:
      app: streams-service
  template:
    metadata:
      labels:
        app: streams-service
    spec:
      containers:
      - name: streams-service
        image: streams-service:latest
        ports:
        - containerPort: 50051
        - containerPort: 8081
        env:
        - name: DATABASE_URL
          valueFrom:
            secretKeyRef:
              name: db-secret
              key: url
```

```bash
# Deploy to Kubernetes
kubectl apply -f k8s-deployment.yaml
```

## Performance Testing

### Load Testing with ghz
```bash
# Install ghz
go install github.com/bojand/ghz/cmd/ghz@latest

# Run load test
ghz --insecure \
  --proto proto/streams.proto \
  --call streams.v1.StreamsService/GetStreams \
  -d '{"limit": 10}' \
  -n 1000 -c 10 \
  localhost:50051
```

## Monitoring

### Prometheus Metrics
```bash
# Metrics are available at
curl http://localhost:8081/metrics
```

### Grafana Dashboard
1. Add Prometheus data source: `http://localhost:9090`
2. Import dashboard from `monitoring/grafana-dashboard.json`

## Support

If you encounter any issues:
1. Check the logs: `docker-compose logs -f`
2. Verify all services are running: `docker-compose ps`
3. Check the health endpoint: `curl http://localhost:8081/health`
4. Review the README.md for more details

## Quick Command Reference

```bash
# Start everything
./quickstart.sh

# Stop everything
docker-compose down

# View logs
docker-compose logs -f

# Test gRPC
grpcurl -plaintext localhost:50051 list

# Test streaming
./examples/test_streaming.sh

# Run tests
cargo test

# Format code
cargo fmt

# Check code
cargo clippy
```

That's it! The service should now be running and ready for use. 🎉