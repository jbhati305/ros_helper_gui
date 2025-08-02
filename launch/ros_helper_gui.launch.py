#!/usr/bin/env python3

from launch import LaunchDescription
from launch_ros.actions import Node
from launch.actions import ExecuteProcess
import os

def generate_launch_description():
    # Get the path to the GUI script
    pkg_share = os.path.join(os.path.dirname(__file__), '..', 'src', 'ros_helper_gui.py')
    
    # Create the GUI node
    gui_node = ExecuteProcess(
        cmd=['python3', pkg_share],
        output='screen'
    )
    
    return LaunchDescription([
        gui_node
    ]) 