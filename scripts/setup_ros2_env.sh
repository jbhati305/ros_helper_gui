#!/bin/bash

# ROS2 Environment Setup Script

echo "🔧 Setting up ROS2 environment for ROS Helper GUI..."

# Function to source ROS2
source_ros2() {
    # Try different ROS2 installations
    if [ -f "/opt/ros/humble/setup.bash" ]; then
        echo "📦 Sourcing ROS2 Humble..."
        source /opt/ros/humble/setup.bash
        return 0
    elif [ -f "/opt/ros/iron/setup.bash" ]; then
        echo "📦 Sourcing ROS2 Iron..."
        source /opt/ros/iron/setup.bash
        return 0
    elif [ -f "/opt/ros/jazzy/setup.bash" ]; then
        echo "📦 Sourcing ROS2 Jazzy..."
        source /opt/ros/jazzy/setup.bash
        return 0
    else
        echo "❌ No ROS2 installation found in /opt/ros/"
        return 1
    fi
}

# Function to check if ros2 command is available
check_ros2() {
    if command -v ros2 &> /dev/null; then
        echo "✅ ROS2 command found: $(which ros2)"
        return 0
    else
        echo "❌ ROS2 command not found"
        return 1
    fi
}

# Try to source ROS2
if source_ros2; then
    echo "✅ ROS2 environment sourced successfully"
else
    echo "⚠️  Could not source ROS2 automatically"
    echo "   Please run: source /opt/ros/[humble|iron|jazzy]/setup.bash"
fi

# Check if ros2 command is available
if check_ros2; then
    echo "🎉 ROS2 is ready to use!"
    echo ""
    echo "To launch the ROS Helper GUI:"
    echo "1. Web GUI: python3 src/ros_helper_gui/src/ros_helper_gui_web.py"
    echo "2. Desktop GUI: python3 src/ros_helper_gui/src/ros_helper_gui.py"
else
    echo "⚠️  ROS2 command not available"
    echo "   Please make sure ROS2 is properly installed and sourced"
fi

echo ""
echo "🔧 Environment setup complete!" 