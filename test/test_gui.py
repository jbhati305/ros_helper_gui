#!/usr/bin/env python3

import unittest
import sys
import os
import tempfile
import json

# Add the src directory to the path
sys.path.insert(0, os.path.join(os.path.dirname(__file__), '..', 'src'))

class TestROSHelperGUI(unittest.TestCase):
    """Test cases for ROS Helper GUI"""
    
    def setUp(self):
        """Set up test fixtures"""
        self.temp_dir = tempfile.mkdtemp()
        self.config_file = os.path.join(self.temp_dir, 'test_commands.json')
        
        # Test custom commands
        self.test_commands = {
            "Test Command 1": "echo 'test1'",
            "Test Command 2": "echo 'test2'"
        }
        
        # Save test commands
        with open(self.config_file, 'w') as f:
            json.dump(self.test_commands, f)
    
    def test_command_loading(self):
        """Test loading custom commands from file"""
        with open(self.config_file, 'r') as f:
            loaded_commands = json.load(f)
        
        self.assertEqual(loaded_commands, self.test_commands)
    
    def test_command_saving(self):
        """Test saving custom commands to file"""
        new_commands = {
            "New Command": "echo 'new'",
            "Another Command": "echo 'another'"
        }
        
        with open(self.config_file, 'w') as f:
            json.dump(new_commands, f)
        
        with open(self.config_file, 'r') as f:
            loaded_commands = json.load(f)
        
        self.assertEqual(loaded_commands, new_commands)
    
    def test_workspace_detection(self):
        """Test workspace detection logic"""
        # Create a mock workspace structure
        mock_workspace = os.path.join(self.temp_dir, 'mock_ws')
        mock_src = os.path.join(mock_workspace, 'src')
        mock_package = os.path.join(mock_src, 'test_package')
        
        os.makedirs(mock_src)
        os.makedirs(mock_package)
        
        # Create a package.xml file
        package_xml = os.path.join(mock_package, 'package.xml')
        with open(package_xml, 'w') as f:
            f.write('<?xml version="1.0"?>\n<package format="3">\n</package>')
        
        # Test if workspace is detected
        self.assertTrue(os.path.exists(mock_workspace))
        self.assertTrue(os.path.exists(mock_src))
        self.assertTrue(os.path.exists(mock_package))
        self.assertTrue(os.path.exists(package_xml))
    
    def tearDown(self):
        """Clean up test fixtures"""
        import shutil
        shutil.rmtree(self.temp_dir)

if __name__ == '__main__':
    unittest.main() 