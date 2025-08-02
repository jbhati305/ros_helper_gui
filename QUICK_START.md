# Quick Start Guide - ROS2 Helper GUI

## 🚀 Get Started in 4 Steps

### Step 1: Install Dependencies
```bash
pip install flask
```

### Step 2: Build the Package
```bash
cd /Users/jiteshbhati/Projects/ros2_ws
colcon build --packages-select ros_helper_gui
```

### Step 3: Setup ROS2 Environment
```bash
source install/setup.bash
# Or use the setup script:
./src/ros_helper_gui/scripts/setup_ros2_env.sh
```

### Step 4: Launch the Web GUI
```bash
python3 src/ros_helper_gui/src/ros_helper_gui_web.py
```

The web interface will automatically open in your browser at `http://localhost:5000`

## 🎯 What You Can Do

### Package Building
1. **Select Workspace**: Choose your ROS2 workspace from the dropdown
2. **Select Packages**: Check the packages you want to build
3. **Build**: Click "Build Selected" and watch progress in Terminal tab

### Node Management
1. **Refresh Nodes**: Click "Refresh Node List" to see active nodes
2. **Kill Nodes**: Select nodes and click "Kill Selected Nodes"

### Custom Commands
1. **Add Commands**: Enter name and command, click "Add Command"
2. **Execute**: Select a command and click "Execute Selected"

## 🔧 Default Commands Included
- Kill all ROS nodes
- List all ROS nodes
- List all topics
- List all services
- List all actions

## 💡 Pro Tips
- Commands run in background threads (GUI stays responsive)
- All output appears in the Terminal tab
- Custom commands are saved automatically
- Use "Copy Output" to save terminal output

## 🆘 Need Help?
- Check the Terminal tab for error messages
- Make sure ROS2 is properly sourced
- Verify workspace has packages in `src/` directory

Happy ROS2 development! 🦾 