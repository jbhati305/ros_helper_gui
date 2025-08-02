# ROS2 Helper GUI

A comprehensive GUI application for automating common ROS2 tasks like building packages, managing nodes, and executing custom commands.

## Features

### 1. Package Builder
- **Workspace Selection**: Browse and select ROS2 workspaces
- **Package Discovery**: Automatically detects all packages in the selected workspace
- **Multi-Package Building**: Select one or multiple packages to build
- **Build Commands**: Uses `colcon build --packages-select` for efficient building
- **Real-time Output**: See build progress and errors in the terminal tab

### 2. Node Management
- **Node Discovery**: Lists all active ROS2 nodes
- **Selective Node Killing**: Kill specific nodes by selecting them
- **Bulk Operations**: Kill all ROS2 nodes at once
- **Real-time Updates**: Refresh node list to see current state

### 3. Custom Commands
- **Dynamic Command Addition**: Add custom commands with names and descriptions
- **Command Persistence**: Commands are saved to `~/.ros_helper_gui_commands.json`
- **Pre-built Commands**: Comes with useful default commands:
  - Kill all ROS nodes
  - List all ROS nodes
  - List all topics
  - List all services
  - List all actions

### 4. Terminal Output
- **Real-time Command Output**: See command execution in real-time
- **Output Management**: Clear and copy terminal output
- **Threaded Execution**: Commands run in background threads to keep GUI responsive

## Installation

1. **Install Flask** (required for web GUI):
   ```bash
   pip install flask
   ```

2. **Build the package**:
   ```bash
   cd /path/to/your/ros2_ws
   colcon build --packages-select ros_helper_gui
   ```

3. **Source the workspace**:
   ```bash
   source install/setup.bash
   ```

## Usage

### Launch the Web GUI (Recommended)

**Method 1: Direct Python execution**
```bash
python3 src/ros_helper_gui/src/ros_helper_gui_web.py
```

**Method 2: Using the script**
```bash
ros_helper_gui_web
```

**Method 3: Using launch file**
```bash
ros2 launch ros_helper_gui ros_helper_gui.launch.py
```

The web GUI will automatically open in your browser at `http://localhost:5000`

### Launch the Desktop GUI (Alternative)

**Note**: Requires tkinter which may not be available on all systems.

```bash
python3 src/ros_helper_gui/src/ros_helper_gui.py
```

### Using the Package Builder

1. **Select Workspace**: Use the dropdown or browse button to select your ROS2 workspace
2. **Refresh Packages**: Click "Refresh" to discover all packages in the workspace
3. **Select Packages**: Check the packages you want to build
4. **Build**: Click "Build Selected" to start building
5. **Monitor**: Watch the build progress in the Terminal Output tab

### Using Node Management

1. **Refresh Nodes**: Click "Refresh Node List" to get current active nodes
2. **Select Nodes**: Select one or multiple nodes from the list
3. **Kill Nodes**: Click "Kill Selected Nodes" or "Kill All Nodes"
4. **Monitor**: Watch the operation in the Terminal Output tab

### Using Custom Commands

1. **Add Commands**: 
   - Enter a name for your command
   - Enter the actual command to execute
   - Click "Add Command"
2. **Execute Commands**: Select a command and click "Execute Selected"
3. **Delete Commands**: Select a command and click "Delete Selected"

## Configuration

### Custom Commands Storage
Custom commands are stored in `~/.ros_helper_gui_commands.json`. You can manually edit this file or use the GUI to manage commands.

### Default Commands
The application comes with these default commands:
- `Kill all ROS nodes`: `pkill -f ros`
- `List all ROS nodes`: `ros2 node list`
- `List all topics`: `ros2 topic list`
- `List all services`: `ros2 service list`
- `List all actions`: `ros2 action list`

## Troubleshooting

### Common Issues

1. **ROS2 not found**: Make sure ROS2 is properly sourced in your environment
2. **Permission denied**: Ensure the script has execute permissions
3. **No packages found**: Verify the workspace has a `src` directory with packages
4. **Build failures**: Check the terminal output for specific error messages

### Debug Mode
Run with verbose output:
```bash
python3 src/ros_helper_gui/src/ros_helper_gui.py --debug
```

## Contributing

Feel free to contribute by:
1. Adding new features
2. Improving the UI/UX
3. Adding more default commands
4. Fixing bugs

## License

This package is licensed under the MIT License.

## Dependencies

- Python 3.6+
- Flask (for web GUI)
- ROS2 (Humble, Iron, or Jazzy)
- colcon build system
- tkinter (optional, for desktop GUI) 