#!/bin/bash

# Log Sniper Build Script
# Runs the release builder to create platform binaries

echo "🔨 Log Sniper Build Script"
echo "=========================="
echo ""

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.21 or later."
    exit 1
fi

# Show Go version
echo "Go version: $(go version)"
echo ""

# Run the builder
echo "Running release builder..."
cd builder
go run release.go

echo ""
echo "✅ Build complete!"
echo "📦 Check the dist/ folder for binaries"
