 #!/usr/bin/env python3

import tkinter as tk
from tkinter import ttk, filedialog, messagebox, scrolledtext
import subprocess
import threading
import os
import json
import glob
from pathlib import Path
import queue
import time

class ROSHelperGUI:
    def __init__(self, root):
        self.root = root
        self.root.title("ROS2 Helper GUI")
        self.root.geometry("1000x700")
        
        # Data storage
        self.workspaces = {}
        self.custom_commands = {}
        self.load_custom_commands()
        
        # Terminal output queue
        self.terminal_queue = queue.Queue()
        
        # Create main notebook for tabs
        self.notebook = ttk.Notebook(root)
        self.notebook.pack(fill=tk.BOTH, expand=True, padx=10, pady=10)
        
        # Create tabs
        self.create_build_tab()
        self.create_node_management_tab()
        self.create_custom_commands_tab()
        self.create_terminal_tab()
        
        self.root.after(100, self.check_terminal_queue)
    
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
    
    def create_build_tab(self):
        """Create the package building tab"""
        build_frame = ttk.Frame(self.notebook)
        self.notebook.add(build_frame, text="Package Builder")
        
        # Workspace selection
        workspace_frame = ttk.LabelFrame(build_frame, text="Workspace Selection", padding=10)
        workspace_frame.pack(fill=tk.X, padx=10, pady=5)
        
        ttk.Label(workspace_frame, text="Select ROS2 Workspace:").pack(anchor=tk.W)
        
        workspace_select_frame = ttk.Frame(workspace_frame)
        workspace_select_frame.pack(fill=tk.X, pady=5)
        
        self.workspace_var = tk.StringVar()
        self.workspace_combo = ttk.Combobox(workspace_select_frame, textvariable=self.workspace_var, width=50)
        self.workspace_combo.pack(side=tk.LEFT, fill=tk.X, expand=True)
        
        ttk.Button(workspace_select_frame, text="Browse", command=self.browse_workspace).pack(side=tk.RIGHT, padx=(5, 0))
        ttk.Button(workspace_select_frame, text="Refresh", command=self.refresh_workspaces).pack(side=tk.RIGHT, padx=(5, 0))
        
        # Package selection
        package_frame = ttk.LabelFrame(build_frame, text="Package Selection", padding=10)
        package_frame.pack(fill=tk.BOTH, expand=True, padx=10, pady=5)
        
        ttk.Label(package_frame, text="Select packages to build:").pack(anchor=tk.W)
        
        # Package list with checkboxes
        self.package_listbox_frame = ttk.Frame(package_frame)
        self.package_listbox_frame.pack(fill=tk.BOTH, expand=True, pady=5)
        
        # Buttons
        button_frame = ttk.Frame(package_frame)
        button_frame.pack(fill=tk.X, pady=5)
        
        ttk.Button(button_frame, text="Select All", command=self.select_all_packages).pack(side=tk.LEFT, padx=(0, 5))
        ttk.Button(button_frame, text="Deselect All", command=self.deselect_all_packages).pack(side=tk.LEFT, padx=(0, 5))
        ttk.Button(button_frame, text="Build Selected", command=self.build_selected_packages).pack(side=tk.RIGHT)
        
        # Initialize workspace list
        self.refresh_workspaces()
    
    def create_node_management_tab(self):
        """Create the node management tab"""
        node_frame = ttk.Frame(self.notebook)
        self.notebook.add(node_frame, text="Node Management")
        
        # Node list
        node_list_frame = ttk.LabelFrame(node_frame, text="Active ROS2 Nodes", padding=10)
        node_list_frame.pack(fill=tk.BOTH, expand=True, padx=10, pady=5)
        
        ttk.Button(node_list_frame, text="Refresh Node List", command=self.refresh_nodes).pack(anchor=tk.W, pady=(0, 10))
        
        # Node listbox
        self.node_listbox = tk.Listbox(node_list_frame, selectmode=tk.MULTIPLE)
        node_listbox_scrollbar = ttk.Scrollbar(node_list_frame, orient=tk.VERTICAL, command=self.node_listbox.yview)
        self.node_listbox.configure(yscrollcommand=node_listbox_scrollbar.set)
        
        self.node_listbox.pack(side=tk.LEFT, fill=tk.BOTH, expand=True)
        node_listbox_scrollbar.pack(side=tk.RIGHT, fill=tk.Y)
        
        # Node management buttons
        node_button_frame = ttk.Frame(node_frame)
        node_button_frame.pack(fill=tk.X, padx=10, pady=5)
        
        ttk.Button(node_button_frame, text="Kill Selected Nodes", command=self.kill_selected_nodes).pack(side=tk.LEFT, padx=(0, 5))
        ttk.Button(node_button_frame, text="Kill All Nodes", command=self.kill_all_nodes).pack(side=tk.LEFT)
        
        # Refresh nodes on startup
        self.refresh_nodes()
    
    def create_custom_commands_tab(self):
        """Create the custom commands tab"""
        custom_frame = ttk.Frame(self.notebook)
        self.notebook.add(custom_frame, text="Custom Commands")
        
        # Command management
        cmd_management_frame = ttk.LabelFrame(custom_frame, text="Command Management", padding=10)
        cmd_management_frame.pack(fill=tk.X, padx=10, pady=5)
        
        # Add new command
        add_cmd_frame = ttk.Frame(cmd_management_frame)
        add_cmd_frame.pack(fill=tk.X, pady=5)
        
        ttk.Label(add_cmd_frame, text="Command Name:").pack(side=tk.LEFT)
        self.new_cmd_name = tk.StringVar()
        ttk.Entry(add_cmd_frame, textvariable=self.new_cmd_name, width=30).pack(side=tk.LEFT, padx=(5, 10))
        
        ttk.Label(add_cmd_frame, text="Command:").pack(side=tk.LEFT)
        self.new_cmd_command = tk.StringVar()
        ttk.Entry(add_cmd_frame, textvariable=self.new_cmd_command, width=40).pack(side=tk.LEFT, padx=(5, 10))
        
        ttk.Button(add_cmd_frame, text="Add Command", command=self.add_custom_command).pack(side=tk.LEFT, padx=(5, 0))
        
        # Command list
        cmd_list_frame = ttk.LabelFrame(custom_frame, text="Available Commands", padding=10)
        cmd_list_frame.pack(fill=tk.BOTH, expand=True, padx=10, pady=5)
        
        # Create treeview for commands
        columns = ("Name", "Command")
        self.cmd_tree = ttk.Treeview(cmd_list_frame, columns=columns, show="headings", height=10)
        
        for col in columns:
            self.cmd_tree.heading(col, text=col)
            self.cmd_tree.column(col, width=200)
        
        cmd_tree_scrollbar = ttk.Scrollbar(cmd_list_frame, orient=tk.VERTICAL, command=self.cmd_tree.yview)
        self.cmd_tree.configure(yscrollcommand=cmd_tree_scrollbar.set)
        
        self.cmd_tree.pack(side=tk.LEFT, fill=tk.BOTH, expand=True)
        cmd_tree_scrollbar.pack(side=tk.RIGHT, fill=tk.Y)
        
        # Command buttons
        cmd_button_frame = ttk.Frame(custom_frame)
        cmd_button_frame.pack(fill=tk.X, padx=10, pady=5)
        
        ttk.Button(cmd_button_frame, text="Execute Selected", command=self.execute_selected_command).pack(side=tk.LEFT, padx=(0, 5))
        ttk.Button(cmd_button_frame, text="Delete Selected", command=self.delete_selected_command).pack(side=tk.LEFT)
        
        # Refresh command list
        self.refresh_command_list()
    
    def create_terminal_tab(self):
        """Create the terminal output tab"""
        terminal_frame = ttk.Frame(self.notebook)
        self.notebook.add(terminal_frame, text="Terminal Output")
        
        # Terminal output
        terminal_output_frame = ttk.LabelFrame(terminal_frame, text="Command Output", padding=10)
        terminal_output_frame.pack(fill=tk.BOTH, expand=True, padx=10, pady=5)
        
        self.terminal_output = scrolledtext.ScrolledText(terminal_output_frame, height=20, width=80)
        self.terminal_output.pack(fill=tk.BOTH, expand=True)
        
        # Terminal control buttons
        terminal_button_frame = ttk.Frame(terminal_frame)
        terminal_button_frame.pack(fill=tk.X, padx=10, pady=5)
        
        ttk.Button(terminal_button_frame, text="Clear Output", command=self.clear_terminal).pack(side=tk.LEFT)
        ttk.Button(terminal_button_frame, text="Copy Output", command=self.copy_terminal_output).pack(side=tk.LEFT, padx=(5, 0))
    
    def browse_workspace(self):
        """Browse for workspace directory"""
        workspace_path = filedialog.askdirectory(title="Select ROS2 Workspace")
        if workspace_path:
            self.workspace_var.set(workspace_path)
            self.refresh_packages()
    
    def refresh_workspaces(self):
        """Refresh the list of available workspaces"""
        # Common ROS2 workspace locations
        common_paths = [
            os.path.expanduser("~/ros2_ws"),
            os.path.expanduser("~/ros2_ws"),
            os.path.expanduser("~/workspace"),
            os.path.expanduser("~/catkin_ws"),
            "/opt/ros/humble",
            "/opt/ros/iron",
            "/opt/ros/jazzy"
        ]
        
        # Find workspaces with src directory
        workspaces = []
        for path in common_paths:
            if os.path.exists(path) and os.path.exists(os.path.join(path, "src")):
                workspaces.append(path)
        
        # Also check current directory and parent directories
        current_path = os.getcwd()
        for i in range(5):  # Check up to 5 levels up
            if os.path.exists(os.path.join(current_path, "src")):
                workspaces.append(current_path)
            parent = os.path.dirname(current_path)
            if parent == current_path:
                break
            current_path = parent
        
        # Remove duplicates and update combo box
        workspaces = list(set(workspaces))
        self.workspace_combo['values'] = workspaces
        
        if workspaces and not self.workspace_var.get():
            self.workspace_var.set(workspaces[0])
            self.refresh_packages()
    
    def refresh_packages(self):
        """Refresh the list of packages in the selected workspace"""
        workspace_path = self.workspace_var.get()
        if not workspace_path or not os.path.exists(workspace_path):
            return
        
        src_path = os.path.join(workspace_path, "src")
        if not os.path.exists(src_path):
            return
        
        # Clear existing package checkboxes
        for widget in self.package_listbox_frame.winfo_children():
            widget.destroy()
        
        # Find all packages
        packages = []
        for item in os.listdir(src_path):
            item_path = os.path.join(src_path, item)
            if os.path.isdir(item_path):
                # Check for package.xml or CMakeLists.txt
                if (os.path.exists(os.path.join(item_path, "package.xml")) or 
                    os.path.exists(os.path.join(item_path, "CMakeLists.txt"))):
                    packages.append(item)
        
        # Create checkboxes for packages
        self.package_vars = {}
        for package in sorted(packages):
            var = tk.BooleanVar()
            self.package_vars[package] = var
            ttk.Checkbutton(self.package_listbox_frame, text=package, variable=var).pack(anchor=tk.W)
    
    def select_all_packages(self):
        """Select all packages"""
        for var in self.package_vars.values():
            var.set(True)
    
    def deselect_all_packages(self):
        """Deselect all packages"""
        for var in self.package_vars.values():
            var.set(False)
    
    def build_selected_packages(self):
        """Build selected packages"""
        workspace_path = self.workspace_var.get()
        if not workspace_path:
            messagebox.showerror("Error", "Please select a workspace first!")
            return
        
        selected_packages = [pkg for pkg, var in self.package_vars.items() if var.get()]
        if not selected_packages:
            messagebox.showerror("Error", "Please select at least one package to build!")
            return
        
        # Build command
        cmd = f"cd {workspace_path} && colcon build --packages-select {' '.join(selected_packages)}"
        
        # Execute in thread
        thread = threading.Thread(target=self.execute_command, args=(cmd, "Building packages..."))
        thread.daemon = True
        thread.start()
    
    def refresh_nodes(self):
        """Refresh the list of active ROS2 nodes"""
        self.node_listbox.delete(0, tk.END)
        
        try:
            # Check if ros2 command is available
            result = subprocess.run(["which", "ros2"], capture_output=True, text=True)
            if result.returncode != 0:
                self.terminal_queue.put("ROS2 command not found. Please make sure ROS2 is properly installed and sourced.\n")
                return
            
            result = subprocess.run(["ros2", "node", "list"], 
                                  capture_output=True, text=True, timeout=10)
            if result.returncode == 0:
                nodes = result.stdout.strip().split('\n')
                for node in nodes:
                    if node.strip():
                        self.node_listbox.insert(tk.END, node.strip())
            else:
                self.terminal_queue.put("Failed to get node list. Make sure ROS2 is running.\n")
        except Exception as e:
            self.terminal_queue.put(f"Error refreshing nodes: {str(e)}\n")
    
    def kill_selected_nodes(self):
        """Kill selected nodes"""
        selected_indices = self.node_listbox.curselection()
        if not selected_indices:
            messagebox.showwarning("Warning", "Please select nodes to kill!")
            return
        
        selected_nodes = [self.node_listbox.get(i) for i in selected_indices]
        
        for node in selected_nodes:
            cmd = f"ros2 node kill {node}"
            thread = threading.Thread(target=self.execute_command, args=(cmd, f"Killing node {node}..."))
            thread.daemon = True
            thread.start()
    
    def kill_all_nodes(self):
        """Kill all ROS2 nodes"""
        cmd = "pkill -f ros"
        thread = threading.Thread(target=self.execute_command, args=(cmd, "Killing all ROS2 nodes..."))
        thread.daemon = True
        thread.start()
    
    def add_custom_command(self):
        """Add a new custom command"""
        name = self.new_cmd_name.get().strip()
        command = self.new_cmd_command.get().strip()
        
        if not name or not command:
            messagebox.showerror("Error", "Please provide both name and command!")
            return
        
        self.custom_commands[name] = command
        self.save_custom_commands()
        self.refresh_command_list()
        
        # Clear input fields
        self.new_cmd_name.set("")
        self.new_cmd_command.set("")
    
    def refresh_command_list(self):
        """Refresh the command list in the treeview"""
        for item in self.cmd_tree.get_children():
            self.cmd_tree.delete(item)
        
        for name, command in self.custom_commands.items():
            self.cmd_tree.insert("", tk.END, values=(name, command))
    
    def execute_selected_command(self):
        """Execute the selected custom command"""
        selected_item = self.cmd_tree.selection()
        if not selected_item:
            messagebox.showwarning("Warning", "Please select a command to execute!")
            return
        
        item = self.cmd_tree.item(selected_item[0])
        name = item['values'][0]
        command = item['values'][1]
        
        thread = threading.Thread(target=self.execute_command, args=(command, f"Executing: {name}"))
        thread.daemon = True
        thread.start()
    
    def delete_selected_command(self):
        """Delete the selected custom command"""
        selected_item = self.cmd_tree.selection()
        if not selected_item:
            messagebox.showwarning("Warning", "Please select a command to delete!")
            return
        
        item = self.cmd_tree.item(selected_item[0])
        name = item['values'][0]
        
        if messagebox.askyesno("Confirm", f"Delete command '{name}'?"):
            del self.custom_commands[name]
            self.save_custom_commands()
            self.refresh_command_list()
    
    def execute_command(self, command, description):
        """Execute a command and show output in terminal"""
        self.terminal_queue.put(f"\n=== {description} ===\n")
        self.terminal_queue.put(f"Command: {command}\n")
        self.terminal_queue.put("-" * 50 + "\n")
        
        try:
            process = subprocess.Popen(command, shell=True, stdout=subprocess.PIPE, 
                                     stderr=subprocess.STDOUT, text=True, bufsize=1, universal_newlines=True)
            
            for line in process.stdout:
                self.terminal_queue.put(line)
            
            process.wait()
            if process.returncode == 0:
                self.terminal_queue.put(f"\nCommand completed successfully!\n")
            else:
                self.terminal_queue.put(f"\nCommand failed with return code {process.returncode}\n")
                
        except Exception as e:
            self.terminal_queue.put(f"Error executing command: {str(e)}\n")
    
    def check_terminal_queue(self):
        """Check for new terminal output"""
        try:
            while True:
                output = self.terminal_queue.get_nowait()
                self.terminal_output.insert(tk.END, output)
                self.terminal_output.see(tk.END)
        except queue.Empty:
            pass
        
        self.root.after(100, self.check_terminal_queue)
    
    def clear_terminal(self):
        """Clear terminal output"""
        self.terminal_output.delete(1.0, tk.END)
    
    def copy_terminal_output(self):
        """Copy terminal output to clipboard"""
        output = self.terminal_output.get(1.0, tk.END)
        self.root.clipboard_clear()
        self.root.clipboard_append(output)
        messagebox.showinfo("Info", "Terminal output copied to clipboard!")

def main():
    root = tk.Tk()
    app = ROSHelperGUI(root)
    root.mainloop()

if __name__ == "__main__":
    main()