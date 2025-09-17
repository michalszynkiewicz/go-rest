#!/bin/bash

# Exit immediately if a command exits with a non-zero status.
set -e

# Define the image name and tag
IMAGE_NAME="michal-go-rest"
IMAGE_TAG="latest"

echo "Step 1: Building the Go binary..."
# Use CGO_ENABLED=0 to ensure a static binary
# This makes it independent of the OS libraries of the container
CGO_ENABLED=0 go build -o go-web-app main.go

echo "Step 2: Building the Docker image..."
# The . at the end tells docker to use the current directory as the build context
docker build -t ${IMAGE_NAME}:${IMAGE_TAG} .

echo "Step 3: Cleaning up the local binary..."
# Remove the binary to keep the directory clean
rm go-web-app

echo "Image ${IMAGE_NAME}:${IMAGE_TAG} built successfully."
echo "You can now run it with: docker run -p 8080:8080 ${IMAGE_NAME}:${IMAGE_TAG}"
echo "Or push it to a registry for Kubernetes deployment."