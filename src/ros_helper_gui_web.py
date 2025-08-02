#!/usr/bin/env python3

import subprocess
import threading
import os
import json
import glob
from pathlib import Path
import queue
import time
import webbrowser
from flask import Flask, render_template, request, jsonify, Response
import sys

class ROSHelperWebGUI:
    def __init__(self):
        self.app = Flask(__name__)
        self.workspaces = {}
        self.custom_commands = {}
        self.terminal_output = []
        self.load_custom_commands()
        
        # Setup routes
        self.setup_routes()
    
    def load_custom_commands(self):
        """Load custom commands from file"""
        config_file = os.path.expanduser("~/.ros_helper_gui_commands.json")
        if os.path.exists(config_file):
            try:
                with open(config_file, 'r') as f:
                    self.custom_commands = json.load(f)
            except:
                self.custom_commands = {}
        else:
            self.custom_commands = {
                "Kill all ROS nodes": "pkill -f ros",
                "List all ROS nodes": "ros2 node list",
                "List all topics": "ros2 topic list",
                "List all services": "ros2 service list",
                "List all actions": "ros2 action list"
            }
    
    def save_custom_commands(self):
        """Save custom commands to file"""
        config_file = os.path.expanduser("~/.ros_helper_gui_commands.json")
        with open(config_file, 'w') as f:
            json.dump(self.custom_commands, f, indent=2)
    
    def setup_routes(self):
        """Setup Flask routes"""
        
        @self.app.route('/')
        def index():
            return self.get_html_template()
        
        @self.app.route('/api/workspaces')
        def get_workspaces():
            return jsonify(self.refresh_workspaces())
        
        @self.app.route('/api/packages', methods=['POST'])
        def get_packages():
            workspace = request.json.get('workspace')
            return jsonify(self.get_packages(workspace))
        
        @self.app.route('/api/build', methods=['POST'])
        def build_packages():
            data = request.json
            workspace = data.get('workspace')
            packages = data.get('packages', [])
            
            if not workspace or not packages:
                return jsonify({'error': 'Workspace and packages required'}), 400
            
            # Start build in background
            thread = threading.Thread(target=self.build_packages_thread, args=(workspace, packages))
            thread.daemon = True
            thread.start()
            
            return jsonify({'message': 'Build started'})
        
        @self.app.route('/api/nodes')
        def get_nodes():
            return jsonify(self.get_nodes())
        
        @self.app.route('/api/kill_nodes', methods=['POST'])
        def kill_nodes():
            nodes = request.json.get('nodes', [])
            if not nodes:
                return jsonify({'error': 'No nodes specified'}), 400
            
            # Kill nodes in background
            thread = threading.Thread(target=self.kill_nodes_thread, args=(nodes,))
            thread.daemon = True
            thread.start()
            
            return jsonify({'message': 'Killing nodes'})
        
        @self.app.route('/api/kill_all_nodes')
        def kill_all_nodes():
            thread = threading.Thread(target=self.kill_all_nodes_thread)
            thread.daemon = True
            thread.start()
            return jsonify({'message': 'Killing all nodes'})
        
        @self.app.route('/api/commands')
        def get_commands():
            return jsonify(self.custom_commands)
        
        @self.app.route('/api/add_command', methods=['POST'])
        def add_command():
            data = request.json
            name = data.get('name')
            command = data.get('command')
            
            if not name or not command:
                return jsonify({'error': 'Name and command required'}), 400
            
            self.custom_commands[name] = command
            self.save_custom_commands()
            return jsonify({'message': 'Command added'})
        
        @self.app.route('/api/execute_command', methods=['POST'])
        def execute_command():
            command = request.json.get('command')
            if not command:
                return jsonify({'error': 'Command required'}), 400
            
            thread = threading.Thread(target=self.execute_command_thread, args=(command,))
            thread.daemon = True
            thread.start()
            
            return jsonify({'message': 'Command executed'})
        
        @self.app.route('/api/terminal_output')
        def get_terminal_output():
            return jsonify({'output': '\n'.join(self.terminal_output[-100:])})  # Last 100 lines
    
    def refresh_workspaces(self):
        """Refresh the list of available workspaces"""
        workspaces = []
        
        # Common workspace locations
        search_paths = [
            os.path.expanduser("~"),  # Home directory
            "/opt/ros",  # System ROS installations
            "/usr/local",  # Local installations
            "/opt",  # Other system directories
        ]
        
        # Also search in common user directories
        user_dirs = [
            os.path.expanduser("~/Documents"),
            os.path.expanduser("~/Projects"),
            os.path.expanduser("~/Development"),
            os.path.expanduser("~/workspace"),
            os.path.expanduser("~/ros2_ws"),
            os.path.expanduser("~/catkin_ws"),
        ]
        search_paths.extend(user_dirs)
        
        # Search for workspaces recursively
        for search_path in search_paths:
            if os.path.exists(search_path):
                for root, dirs, files in os.walk(search_path):
                    # Look for directories that contain 'src' and have ROS packages
                    if "src" in dirs:
                        src_path = os.path.join(root, "src")
                        if os.path.exists(src_path):
                            # Check if src directory contains any ROS packages
                            has_packages = False
                            try:
                                for item in os.listdir(src_path):
                                    item_path = os.path.join(src_path, item)
                                    if os.path.isdir(item_path):
                                        # Check for package.xml or CMakeLists.txt
                                        if (os.path.exists(os.path.join(item_path, "package.xml")) or 
                                            os.path.exists(os.path.join(item_path, "CMakeLists.txt"))):
                                            has_packages = True
                                            break
                            except PermissionError:
                                continue  # Skip directories we can't access
                            
                            if has_packages:
                                workspaces.append(root)
                    
                    # Limit search depth to avoid very deep searches
                    if root.count(os.sep) - search_path.count(os.sep) > 3:
                        dirs.clear()  # Don't go deeper
        
        # Remove duplicates and sort
        workspaces = list(set(workspaces))
        workspaces.sort()
        
        return workspaces
    
    def get_packages(self, workspace):
        """Get packages in workspace"""
        if not workspace or not os.path.exists(workspace):
            return []
        
        src_path = os.path.join(workspace, "src")
        if not os.path.exists(src_path):
            return []
        
        packages = []
        for item in os.listdir(src_path):
            item_path = os.path.join(src_path, item)
            if os.path.isdir(item_path):
                if (os.path.exists(os.path.join(item_path, "package.xml")) or 
                    os.path.exists(os.path.join(item_path, "CMakeLists.txt"))):
                    packages.append(item)
        
        return sorted(packages)
    
    def get_nodes(self):
        """Get active ROS2 nodes"""
        try:
            result = subprocess.run(["ros2", "node", "list"], 
                                  capture_output=True, text=True, timeout=10)
            if result.returncode == 0:
                nodes = result.stdout.strip().split('\n')
                return [node.strip() for node in nodes if node.strip()]
            else:
                return []
        except Exception as e:
            self.terminal_output.append(f"Error getting nodes: {str(e)}")
            return []
    
    def build_packages_thread(self, workspace, packages):
        """Build packages in background thread"""
        cmd = f"cd {workspace} && colcon build --packages-select {' '.join(packages)}"
        self.execute_command_thread(cmd)
    
    def kill_nodes_thread(self, nodes):
        """Kill nodes in background thread"""
        for node in nodes:
            cmd = f"ros2 node kill {node}"
            self.execute_command_thread(cmd)
    
    def kill_all_nodes_thread(self):
        """Kill all nodes in background thread"""
        cmd = "pkill -f ros"
        self.execute_command_thread(cmd)
    
    def execute_command_thread(self, command):
        """Execute command in background thread"""
        self.terminal_output.append(f"\n=== Executing: {command} ===")
        
        try:
            process = subprocess.Popen(command, shell=True, stdout=subprocess.PIPE, 
                                     stderr=subprocess.STDOUT, text=True, bufsize=1, universal_newlines=True)
            
            for line in process.stdout:
                self.terminal_output.append(line.rstrip())
            
            process.wait()
            if process.returncode == 0:
                self.terminal_output.append("Command completed successfully!")
            else:
                self.terminal_output.append(f"Command failed with return code {process.returncode}")
                
        except Exception as e:
            self.terminal_output.append(f"Error executing command: {str(e)}")
    
    def get_html_template(self):
        """Get the HTML template for the web interface"""
        return '''
<!DOCTYPE html>
<html>
<head>
    <title>ROS2 Helper GUI</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 20px; background-color: #f5f5f5; }
        .container { max-width: 1200px; margin: 0 auto; }
        .tab { overflow: hidden; border: 1px solid #ccc; background-color: #f1f1f1; }
        .tab button { background-color: inherit; float: left; border: none; outline: none; cursor: pointer; padding: 14px 16px; transition: 0.3s; }
        .tab button:hover { background-color: #ddd; }
        .tab button.active { background-color: #ccc; }
        .tabcontent { display: none; padding: 6px 12px; border: 1px solid #ccc; border-top: none; background-color: white; }
        .tabcontent.active { display: block; }
        .section { margin: 20px 0; padding: 15px; border: 1px solid #ddd; border-radius: 5px; }
        .button { background-color: #4CAF50; color: white; padding: 10px 20px; border: none; border-radius: 4px; cursor: pointer; margin: 5px; }
        .button:hover { background-color: #45a049; }
        .button.danger { background-color: #f44336; }
        .button.danger:hover { background-color: #da190b; }
        .select { padding: 8px; margin: 5px; border: 1px solid #ddd; border-radius: 4px; }
        .checkbox { margin: 5px; }
        .package-button { 
            background-color: #4CAF50; 
            color: white; 
            padding: 12px 20px; 
            margin: 5px; 
            border: none; 
            border-radius: 8px; 
            cursor: pointer; 
            font-size: 14px;
            transition: all 0.3s;
            display: inline-block;
            min-width: 150px;
        }
        .package-button:hover { 
            background-color: #45a049; 
            transform: translateY(-2px);
            box-shadow: 0 4px 8px rgba(0,0,0,0.2);
        }
        .package-button.selected { 
            background-color: #2196F3; 
            box-shadow: 0 2px 4px rgba(33,150,243,0.3);
        }
        .package-button.selected:hover { 
            background-color: #1976D2; 
        }
        .package-grid {
            display: grid;
            grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
            gap: 10px;
            margin: 15px 0;
        }
        .output { background-color: #f8f8f8; border: 1px solid #ddd; padding: 10px; height: 300px; overflow-y: auto; font-family: monospace; white-space: pre-wrap; }
        .input-group { margin: 10px 0; }
        .input-group label { display: inline-block; width: 120px; }
        .input-group input { padding: 5px; border: 1px solid #ddd; border-radius: 4px; width: 300px; }
    </style>
</head>
<body>
    <div class="container">
        <h1>🚀 ROS2 Helper GUI</h1>
        
        <div class="tab">
            <button class="tablinks active" onclick="openTab(event, 'PackageBuilder')">Package Builder</button>
            <button class="tablinks" onclick="openTab(event, 'NodeManagement')">Node Management</button>
            <button class="tablinks" onclick="openTab(event, 'CustomCommands')">Custom Commands</button>
            <button class="tablinks" onclick="openTab(event, 'Terminal')">Terminal Output</button>
        </div>

        <div id="PackageBuilder" class="tabcontent active">
            <div class="section">
                <h3>Workspace Selection</h3>
                <select id="workspaceSelect" onchange="loadPackages()">
                    <option value="">Select workspace...</option>
                </select>
                <button class="button" onclick="refreshWorkspaces()">Refresh Workspaces</button>
                <br><br>
                <div class="input-group">
                    <label>Or enter workspace path manually:</label>
                    <input type="text" id="manualWorkspace" placeholder="/path/to/your/workspace">
                    <button class="button" onclick="setManualWorkspace()">Set Workspace</button>
                </div>
            </div>
            
            <div class="section">
                <h3>Package Selection</h3>
                <div id="packageList" class="package-grid"></div>
                <button class="button" onclick="selectAllPackages()">Select All</button>
                <button class="button" onclick="deselectAllPackages()">Deselect All</button>
                <button class="button" onclick="buildSelectedPackages()">Build Selected</button>
            </div>
        </div>

        <div id="NodeManagement" class="tabcontent">
            <div class="section">
                <h3>Active ROS2 Nodes</h3>
                <button class="button" onclick="refreshNodes()">Refresh Node List</button>
                <div id="nodeList"></div>
                <button class="button danger" onclick="killSelectedNodes()">Kill Selected Nodes</button>
                <button class="button danger" onclick="killAllNodes()">Kill All Nodes</button>
            </div>
        </div>

        <div id="CustomCommands" class="tabcontent">
            <div class="section">
                <h3>Add New Command</h3>
                <div class="input-group">
                    <label>Command Name:</label>
                    <input type="text" id="newCommandName" placeholder="Enter command name">
                </div>
                <div class="input-group">
                    <label>Command:</label>
                    <input type="text" id="newCommand" placeholder="Enter command">
                </div>
                <button class="button" onclick="addCommand()">Add Command</button>
            </div>
            
            <div class="section">
                <h3>Available Commands</h3>
                <div id="commandList"></div>
                <button class="button" onclick="executeSelectedCommand()">Execute Selected</button>
            </div>
        </div>

        <div id="Terminal" class="tabcontent">
            <div class="section">
                <h3>Command Output</h3>
                <button class="button" onclick="clearOutput()">Clear Output</button>
                <button class="button" onclick="copyOutput()">Copy Output</button>
                <div id="terminalOutput" class="output"></div>
            </div>
        </div>
    </div>

    <script>
        let workspaces = [];
        let packages = [];
        let nodes = [];
        let commands = {};

        function openTab(evt, tabName) {
            var i, tabcontent, tablinks;
            tabcontent = document.getElementsByClassName("tabcontent");
            for (i = 0; i < tabcontent.length; i++) {
                tabcontent[i].style.display = "none";
            }
            tablinks = document.getElementsByClassName("tablinks");
            for (i = 0; i < tablinks.length; i++) {
                tablinks[i].className = tablinks[i].className.replace(" active", "");
            }
            document.getElementById(tabName).style.display = "block";
            evt.currentTarget.className += " active";
        }

        async function refreshWorkspaces() {
            try {
                const response = await fetch('/api/workspaces');
                workspaces = await response.json();
                const select = document.getElementById('workspaceSelect');
                select.innerHTML = '<option value="">Select workspace...</option>';
                workspaces.forEach(ws => {
                    const option = document.createElement('option');
                    option.value = ws;
                    option.textContent = ws;
                    select.appendChild(option);
                });
            } catch (error) {
                console.error('Error refreshing workspaces:', error);
            }
        }

        function setManualWorkspace() {
            const manualPath = document.getElementById('manualWorkspace').value.trim();
            if (manualPath) {
                document.getElementById('workspaceSelect').value = manualPath;
                loadPackages();
            } else {
                alert('Please enter a valid workspace path');
            }
        }

        async function loadPackages() {
            const workspace = document.getElementById('workspaceSelect').value;
            if (!workspace) return;

            try {
                const response = await fetch('/api/packages', {
                    method: 'POST',
                    headers: {'Content-Type': 'application/json'},
                    body: JSON.stringify({workspace: workspace})
                });
                packages = await response.json();
                
                const packageList = document.getElementById('packageList');
                packageList.innerHTML = '';
                packages.forEach(pkg => {
                    const button = document.createElement('button');
                    button.className = 'package-button';
                    button.textContent = pkg;
                    button.onclick = function() {
                        this.classList.toggle('selected');
                    };
                    packageList.appendChild(button);
                });
            } catch (error) {
                console.error('Error loading packages:', error);
            }
        }

        function selectAllPackages() {
            document.querySelectorAll('#packageList .package-button').forEach(btn => btn.classList.add('selected'));
        }

        function deselectAllPackages() {
            document.querySelectorAll('#packageList .package-button').forEach(btn => btn.classList.remove('selected'));
        }

        async function buildSelectedPackages() {
            const workspace = document.getElementById('workspaceSelect').value;
            const selectedPackages = Array.from(document.querySelectorAll('#packageList .package-button.selected')).map(btn => btn.textContent);
            
            if (!workspace || selectedPackages.length === 0) {
                alert('Please select workspace and packages');
                return;
            }

            try {
                await fetch('/api/build', {
                    method: 'POST',
                    headers: {'Content-Type': 'application/json'},
                    body: JSON.stringify({workspace: workspace, packages: selectedPackages})
                });
                alert('Build started! Check terminal output.');
            } catch (error) {
                console.error('Error building packages:', error);
            }
        }

        async function refreshNodes() {
            try {
                const response = await fetch('/api/nodes');
                nodes = await response.json();
                
                const nodeList = document.getElementById('nodeList');
                nodeList.innerHTML = '';
                nodes.forEach(node => {
                    const div = document.createElement('div');
                    div.innerHTML = `<input type="checkbox" class="checkbox" value="${node}" id="node_${node}"> <label for="node_${node}">${node}</label>`;
                    nodeList.appendChild(div);
                });
            } catch (error) {
                console.error('Error refreshing nodes:', error);
            }
        }

        async function killSelectedNodes() {
            const selectedNodes = Array.from(document.querySelectorAll('#nodeList input[type="checkbox"]:checked')).map(cb => cb.value);
            
            if (selectedNodes.length === 0) {
                alert('Please select nodes to kill');
                return;
            }

            try {
                await fetch('/api/kill_nodes', {
                    method: 'POST',
                    headers: {'Content-Type': 'application/json'},
                    body: JSON.stringify({nodes: selectedNodes})
                });
                alert('Killing selected nodes!');
            } catch (error) {
                console.error('Error killing nodes:', error);
            }
        }

        async function killAllNodes() {
            try {
                await fetch('/api/kill_all_nodes');
                alert('Killing all nodes!');
            } catch (error) {
                console.error('Error killing all nodes:', error);
            }
        }

        async function loadCommands() {
            try {
                const response = await fetch('/api/commands');
                commands = await response.json();
                
                const commandList = document.getElementById('commandList');
                commandList.innerHTML = '';
                Object.entries(commands).forEach(([name, cmd]) => {
                    const div = document.createElement('div');
                    div.innerHTML = `<input type="radio" name="selectedCommand" value="${name}" id="cmd_${name}"> <label for="cmd_${name}"><strong>${name}</strong>: ${cmd}</label>`;
                    commandList.appendChild(div);
                });
            } catch (error) {
                console.error('Error loading commands:', error);
            }
        }

        async function addCommand() {
            const name = document.getElementById('newCommandName').value;
            const command = document.getElementById('newCommand').value;
            
            if (!name || !command) {
                alert('Please provide both name and command');
                return;
            }

            try {
                await fetch('/api/add_command', {
                    method: 'POST',
                    headers: {'Content-Type': 'application/json'},
                    body: JSON.stringify({name: name, command: command})
                });
                document.getElementById('newCommandName').value = '';
                document.getElementById('newCommand').value = '';
                loadCommands();
                alert('Command added!');
            } catch (error) {
                console.error('Error adding command:', error);
            }
        }

        async function executeSelectedCommand() {
            const selectedCommand = document.querySelector('input[name="selectedCommand"]:checked');
            if (!selectedCommand) {
                alert('Please select a command to execute');
                return;
            }

            const commandName = selectedCommand.value;
            const command = commands[commandName];

            try {
                await fetch('/api/execute_command', {
                    method: 'POST',
                    headers: {'Content-Type': 'application/json'},
                    body: JSON.stringify({command: command})
                });
                alert('Command executed! Check terminal output.');
            } catch (error) {
                console.error('Error executing command:', error);
            }
        }

        async function updateTerminalOutput() {
            try {
                const response = await fetch('/api/terminal_output');
                const data = await response.json();
                document.getElementById('terminalOutput').textContent = data.output;
            } catch (error) {
                console.error('Error updating terminal output:', error);
            }
        }

        function clearOutput() {
            document.getElementById('terminalOutput').textContent = '';
        }

        function copyOutput() {
            const output = document.getElementById('terminalOutput').textContent;
            navigator.clipboard.writeText(output).then(() => {
                alert('Output copied to clipboard!');
            });
        }

        // Initialize
        window.onload = function() {
            refreshWorkspaces();
            refreshNodes();
            loadCommands();
            setInterval(updateTerminalOutput, 1000);
        };
    </script>
</body>
</html>
        '''

def main():
    print("🚀 Starting ROS2 Helper GUI...")
    print("📱 Opening web interface in your browser...")
    
    # Start the Flask app
    gui = ROSHelperWebGUI()
    
    # Open browser after a short delay
    def open_browser():
        time.sleep(1.5)
        webbrowser.open('http://localhost:8080')
    
    threading.Thread(target=open_browser).start()
    
    # Run the Flask app
    gui.app.run(host='0.0.0.0', port=8080, debug=False)

if __name__ == "__main__":
    main() 