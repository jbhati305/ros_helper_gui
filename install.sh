#!/bin/bash

# ROS2 Helper GUI Installation Script

echo "🚀 Installing ROS2 Helper GUI..."

# Get the directory where this script is located
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
WORKSPACE_DIR="$(dirname "$SCRIPT_DIR")"

# Check if we're in a ROS2 workspace
if [ ! -d "$WORKSPACE_DIR/src" ]; then
    echo "❌ Error: This script must be run from a ROS2 workspace src directory"
    echo "   Expected structure: /path/to/ros2_ws/src/ros_helper_gui/"
    exit 1
fi

# Go to workspace root
cd "$WORKSPACE_DIR"

echo "📦 Building ROS2 Helper GUI package..."

# Build the package
if colcon build --packages-select ros_helper_gui; then
    echo "✅ Package built successfully!"
else
    echo "❌ Failed to build package"
    exit 1
fi

# Source the workspace
echo "🔧 Sourcing workspace..."
source install/setup.bash

echo "🎉 Installation complete!"
echo ""
echo "To launch the GUI, use one of these methods:"
echo "1. ros2 launch ros_helper_gui ros_helper_gui.launch.py"
echo "2. python3 src/ros_helper_gui/src/ros_helper_gui.py"
echo "3. ros_helper_gui (if available in PATH)"
echo ""
echo "Happy ROS2 development! 🦾" 