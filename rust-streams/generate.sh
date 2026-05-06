#!/bin/bash

set -e

echo "Generating Rust code from protobuf files..."

# Build the streamspb package which will generate the protobuf code
cd streamspb
cargo build
cd ..

echo "Protobuf generation complete!"

# Optional: Generate mocks if needed
# cargo install mockall_cli
# mockall --output src/mocks ...