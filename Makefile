.PHONY: build clean run

# Build the Go application
build:
	@echo "Building ROS Helper GUI..."
	go build -o bin/ros_helper_gui cmd/main.go

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	go clean

# Run the application
run: build
	@echo "Starting ROS Helper GUI..."
	./bin/ros_helper_gui

# Install dependencies
deps:
	@echo "Installing Go dependencies..."
	go mod download
	go mod tidy

# Run tests
test:
	@echo "Running tests..."
	go test ./...

# Format code
fmt:
	@echo "Formatting Go code..."
	go fmt ./...
