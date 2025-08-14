# Project Structure

```
ros_helper_gui/
├── cmd/
│   └── main.go              # Application entry point
├── internal/
│   ├── config/              # Configuration management
│   ├── handlers/            # HTTP request handlers
│   ├── ros/                 # ROS2 operations
│   ├── server/              # HTTP server setup
│   ├── storage/             # Data persistence
│   └── websocket/           # Real-time communication
├── static/                  # Static assets (CSS, JS)
├── templates/               # HTML templates
├── bin/                     # Build output directory
├── go.mod                   # Go module definition
├── go.sum                   # Go module checksums
├── Makefile                 # Build and run commands
└── README.md                # Project documentation
```

## Core Components

- **cmd/main.go**: Main application entry point
- **internal/server**: HTTP server and routing
- **internal/handlers**: HTTP request handlers
- **internal/ros**: ROS2 system integration
- **internal/websocket**: Real-time communication
- **internal/storage**: Data persistence layer
- **internal/config**: Configuration management

## Build and Run

```bash
# Build the application
make build

# Run the application
make run

# Clean build artifacts
make clean
```
