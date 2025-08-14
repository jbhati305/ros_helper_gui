package ros

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"ros_helper_gui/internal/config"
	"ros_helper_gui/internal/websocket"
)

type ROSManager struct {
	config         *config.Config
	terminalOutput []string
	outputMutex    sync.RWMutex
	echoProcesses  map[string]*exec.Cmd
	echoOutputs    map[string][]string
	processMutex   sync.RWMutex
	wsHub          *websocket.Hub
}

func New() *ROSManager {
	return &ROSManager{
		terminalOutput: make([]string, 0),
		echoProcesses:  make(map[string]*exec.Cmd),
		echoOutputs:    make(map[string][]string),
	}
}

func NewWithWebSocket(hub *websocket.Hub) *ROSManager {
	return &ROSManager{
		terminalOutput: make([]string, 0),
		echoProcesses:  make(map[string]*exec.Cmd),
		echoOutputs:    make(map[string][]string),
		wsHub:         hub,
	}
}

// GetWorkspaces returns available ROS2 workspaces
func (r *ROSManager) GetWorkspaces() ([]string, error) {
	workspaces := make([]string, 0)
	
	// Common workspace locations
	searchPaths := []string{
		os.Getenv("HOME"),
		"/opt/ros",
		"/usr/local",
		"/opt",
	}
	
	// Also search in common user directories
	userDirs := []string{
		filepath.Join(os.Getenv("HOME"), "Documents"),
		filepath.Join(os.Getenv("HOME"), "Projects"),
		filepath.Join(os.Getenv("HOME"), "Development"),
		filepath.Join(os.Getenv("HOME"), "workspace"),
		filepath.Join(os.Getenv("HOME"), "ros2_ws"),
		filepath.Join(os.Getenv("HOME"), "catkin_ws"),
	}
	searchPaths = append(searchPaths, userDirs...)
	
	// Search for workspaces recursively
	for _, searchPath := range searchPaths {
		if searchPath == "" {
			continue
		}
		
		err := filepath.Walk(searchPath, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return nil // Skip directories we can't access
			}
			
			// Look for directories that contain 'src' and have ROS packages
			if info.IsDir() && info.Name() == "src" {
				workspacePath := filepath.Dir(path)
				if r.hasROSPackages(path) {
					workspaces = append(workspaces, workspacePath)
				}
			}
			
			// Limit search depth to avoid very deep searches
			if strings.Count(path, string(os.PathSeparator))-strings.Count(searchPath, string(os.PathSeparator)) > 3 {
				return filepath.SkipDir
			}
			
			return nil
		})
		
		if err != nil {
			r.addTerminalOutput(fmt.Sprintf("Error searching %s: %v", searchPath, err))
		}
	}
	
	// Remove duplicates and sort
	uniqueWorkspaces := make(map[string]bool)
	for _, workspace := range workspaces {
		uniqueWorkspaces[workspace] = true
	}
	
	result := make([]string, 0, len(uniqueWorkspaces))
	for workspace := range uniqueWorkspaces {
		result = append(result, workspace)
	}
	
	return result, nil
}

// hasROSPackages checks if a directory contains ROS packages
func (r *ROSManager) hasROSPackages(srcPath string) bool {
	entries, err := os.ReadDir(srcPath)
	if err != nil {
		return false
	}
	
	for _, entry := range entries {
		if entry.IsDir() {
			packagePath := filepath.Join(srcPath, entry.Name())
			if r.isROSPackage(packagePath) {
				return true
			}
		}
	}
	return false
}

// isROSPackage checks if a directory is a ROS package
func (r *ROSManager) isROSPackage(packagePath string) bool {
	packageXML := filepath.Join(packagePath, "package.xml")
	cmakeLists := filepath.Join(packagePath, "CMakeLists.txt")
	
	_, err1 := os.Stat(packageXML)
	_, err2 := os.Stat(cmakeLists)
	
	return err1 == nil || err2 == nil
}

// GetPackages returns packages in a workspace
func (r *ROSManager) GetPackages(workspace string) ([]string, error) {
	if workspace == "" {
		return nil, fmt.Errorf("workspace path is empty")
	}
	
	srcPath := filepath.Join(workspace, "src")
	if _, err := os.Stat(srcPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("src directory not found in workspace")
	}
	
	entries, err := os.ReadDir(srcPath)
	if err != nil {
		return nil, err
	}
	
	packages := make([]string, 0)
	for _, entry := range entries {
		if entry.IsDir() {
			packagePath := filepath.Join(srcPath, entry.Name())
			if r.isROSPackage(packagePath) {
				packages = append(packages, entry.Name())
			}
		}
	}
	
	return packages, nil
}

// BuildPackages builds selected packages
func (r *ROSManager) BuildPackages(workspace string, packages []string) {
	cmd := fmt.Sprintf("cd %s && colcon build --packages-select %s", workspace, strings.Join(packages, " "))
	r.executeCommand(cmd)
}

// GetNodes returns active ROS2 nodes
func (r *ROSManager) GetNodes() ([]string, error) {
	cmd := exec.Command("ros2", "node", "list")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	
	nodes := strings.Split(strings.TrimSpace(string(output)), "\n")
	result := make([]string, 0)
	for _, node := range nodes {
		if strings.TrimSpace(node) != "" {
			result = append(result, strings.TrimSpace(node))
		}
	}
	
	return result, nil
}

// KillNodes kills selected nodes
func (r *ROSManager) KillNodes(nodes []string) {
	for _, node := range nodes {
		cmd := fmt.Sprintf("ros2 node kill %s", node)
		r.executeCommand(cmd)
	}
}

// KillAllNodes kills all ROS2 nodes
func (r *ROSManager) KillAllNodes() {
	r.executeCommand("pkill -f ros")
}

// ExecuteCommand executes a custom command
func (r *ROSManager) ExecuteCommand(command string) {
	r.executeCommand(command)
}

// GetTopics returns active ROS2 topics
func (r *ROSManager) GetTopics() ([]string, error) {
	cmd := exec.Command("ros2", "topic", "list")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	
	topics := strings.Split(strings.TrimSpace(string(output)), "\n")
	result := make([]string, 0)
	for _, topic := range topics {
		if strings.TrimSpace(topic) != "" {
			result = append(result, strings.TrimSpace(topic))
		}
	}
	
	return result, nil
}

// GetTopicInfo returns information about a topic
func (r *ROSManager) GetTopicInfo(topic string) (map[string]interface{}, error) {
	cmd := exec.Command("ros2", "topic", "info", topic)
	output, err := cmd.Output()
	if err != nil {
		return map[string]interface{}{"error": err.Error()}, nil
	}
	
	return map[string]interface{}{"info": strings.TrimSpace(string(output))}, nil
}

// StartEcho starts echoing a topic
func (r *ROSManager) StartEcho(topic, window string) (string, error) {
	processID := fmt.Sprintf("echo_%s_%d", topic, time.Now().Unix())
	
	var cmd *exec.Cmd
	if runtime.GOOS == "darwin" {
		cmd = exec.Command("gtimeout", "3600", "ros2", "topic", "echo", topic)
	} else {
		cmd = exec.Command("timeout", "3600", "ros2", "topic", "echo", topic)
	}
	
	// Set up output capture
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return "", err
	}
	
	// Start the command
	if err := cmd.Start(); err != nil {
		return "", err
	}
	
	// Store the process
	r.processMutex.Lock()
	r.echoProcesses[processID] = cmd
	r.echoOutputs[window] = make([]string, 0)
	r.processMutex.Unlock()
	
	// Capture output in a goroutine
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			line := scanner.Text()
			
			// Add to echo-specific output
			r.processMutex.Lock()
			if r.echoOutputs[window] == nil {
				r.echoOutputs[window] = make([]string, 0)
			}
			r.echoOutputs[window] = append(r.echoOutputs[window], line)
			r.processMutex.Unlock()
			
			// Send to WebSocket if available
			if r.wsHub != nil {
				echoMsg := map[string]interface{}{
					"type":   "echo_output",
					"window": window,
					"output": line,
				}
				r.wsHub.Broadcast(echoMsg)
			}
			
			// Also add to general terminal output
			r.addTerminalOutput(fmt.Sprintf("[Echo Window %s] %s", window, line))
		}
		
		// Also capture stderr
		errScanner := bufio.NewScanner(stderr)
		for errScanner.Scan() {
			line := errScanner.Text()
			
			// Add to echo-specific output
			r.processMutex.Lock()
			if r.echoOutputs[window] == nil {
				r.echoOutputs[window] = make([]string, 0)
			}
			r.echoOutputs[window] = append(r.echoOutputs[window], "[ERROR] "+line)
			r.processMutex.Unlock()
			
			// Send to WebSocket if available
			if r.wsHub != nil {
				echoMsg := map[string]interface{}{
					"type":   "echo_output",
					"window": window,
					"output": "[ERROR] " + line,
				}
				r.wsHub.Broadcast(echoMsg)
			}
			
			// Also add to general terminal output
			r.addTerminalOutput(fmt.Sprintf("[Echo Window %s ERROR] %s", window, line))
		}
		
		// Wait for command to finish
		cmd.Wait()
		
		// Remove from processes
		r.processMutex.Lock()
		delete(r.echoProcesses, processID)
		r.processMutex.Unlock()
	}()
	
	return processID, nil
}

// StopEcho stops echoing a topic
func (r *ROSManager) StopEcho(processID string) error {
	r.processMutex.Lock()
	defer r.processMutex.Unlock()
	
	cmd, exists := r.echoProcesses[processID]
	if !exists {
		return fmt.Errorf("process not found")
	}
	
	// Try to terminate gracefully
	if err := cmd.Process.Signal(os.Interrupt); err != nil {
		// If graceful termination fails, force kill
		cmd.Process.Kill()
	}
	
	delete(r.echoProcesses, processID)
	return nil
}

// GetActions returns active ROS2 actions
func (r *ROSManager) GetActions() ([]string, error) {
	cmd := exec.Command("ros2", "action", "list")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	
	actions := strings.Split(strings.TrimSpace(string(output)), "\n")
	result := make([]string, 0)
	for _, action := range actions {
		if strings.TrimSpace(action) != "" {
			result = append(result, strings.TrimSpace(action))
		}
	}
	
	return result, nil
}

// GetActionInfo returns information about an action
func (r *ROSManager) GetActionInfo(action string) (map[string]interface{}, error) {
	cmd := exec.Command("ros2", "action", "info", action)
	output, err := cmd.Output()
	if err != nil {
		return map[string]interface{}{"error": err.Error()}, nil
	}
	
	return map[string]interface{}{"info": strings.TrimSpace(string(output))}, nil
}

// GetServices returns active ROS2 services
func (r *ROSManager) GetServices() ([]string, error) {
	cmd := exec.Command("ros2", "service", "list")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	
	services := strings.Split(strings.TrimSpace(string(output)), "\n")
	result := make([]string, 0)
	for _, service := range services {
		if strings.TrimSpace(service) != "" {
			result = append(result, strings.TrimSpace(service))
		}
	}
	
	return result, nil
}

// GetServiceInfo returns information about a service
func (r *ROSManager) GetServiceInfo(service string) (map[string]interface{}, error) {
	cmd := exec.Command("ros2", "service", "info", service)
	output, err := cmd.Output()
	if err != nil {
		return map[string]interface{}{"error": err.Error()}, nil
	}
	
	return map[string]interface{}{"info": strings.TrimSpace(string(output))}, nil
}

// CallService calls a ROS2 service
func (r *ROSManager) CallService(service, serviceType, args string) {
	cmd := fmt.Sprintf("ros2 service call %s %s %s", service, serviceType, args)
	r.executeCommand(cmd)
}

// GetLifecycleNodes returns lifecycle nodes
func (r *ROSManager) GetLifecycleNodes() ([]string, error) {
	nodes, err := r.GetNodes()
	if err != nil {
		return nil, err
	}
	
	lifecycleNodes := make([]string, 0)
	for _, node := range nodes {
		// Check if node has lifecycle interface
		cmd := exec.Command("ros2", "node", "info", node)
		output, err := cmd.Output()
		if err == nil && strings.Contains(strings.ToLower(string(output)), "lifecycle") {
			lifecycleNodes = append(lifecycleNodes, node)
		}
	}
	
	return lifecycleNodes, nil
}

// LifecycleManage manages lifecycle nodes
func (r *ROSManager) LifecycleManage(node, action string) {
	cmd := fmt.Sprintf("ros2 lifecycle set %s %s", node, action)
	r.executeCommand(cmd)
}

// GetTFTree returns TF tree information
func (r *ROSManager) GetTFTree() (map[string]interface{}, error) {
	framesDir := "/Users/jiteshbhati/Projects/tf2_frames"
	
	// Ensure the directory exists
	if err := os.MkdirAll(framesDir, 0755); err != nil {
		return map[string]interface{}{"error": fmt.Sprintf("Failed to create frames directory: %v", err)}, nil
	}
	
	// Run view_frames and save to the custom directory
	cmd := exec.Command("sh", "-c", fmt.Sprintf("cd %s && ros2 run tf2_tools view_frames", framesDir))
	output, err := cmd.CombinedOutput()
	if err != nil {
		return map[string]interface{}{"error": fmt.Sprintf("view_frames failed: %s", string(output))}, nil
	}
	
	// Look for the latest frames file
	pattern := filepath.Join(framesDir, "frames*.txt")
	matches, err := filepath.Glob(pattern)
	if err != nil || len(matches) == 0 {
		return map[string]interface{}{"error": "No frames files found in the directory"}, nil
	}
	
	// Get the most recent file
	var latestFile string
	var latestTime int64
	for _, file := range matches {
		info, err := os.Stat(file)
		if err == nil && info.ModTime().Unix() > latestTime {
			latestFile = file
			latestTime = info.ModTime().Unix()
		}
	}
	
	if latestFile == "" {
		return map[string]interface{}{"error": "No valid frames files found"}, nil
	}
	
	// Read and parse the frames file
	content, err := os.ReadFile(latestFile)
	if err != nil {
		return map[string]interface{}{"error": fmt.Sprintf("Failed to read frames file: %v", err)}, nil
	}
	
	treeData := r.parseFramesFile(string(content))
	return map[string]interface{}{
		"tree":  treeData,
		"method": "view_frames",
		"file":   latestFile,
	}, nil
}

// parseFramesFile parses the frames file and converts to tree format
func (r *ROSManager) parseFramesFile(content string) string {
	lines := strings.Split(content, "\n")
	treeLines := make([]string, 0)
	inTreeSection := false
	
	for _, line := range lines {
		if strings.Contains(line, "Frame") && strings.Contains(line, "Parent") {
			inTreeSection = true
			treeLines = append(treeLines, line)
			continue
		}
		
		if inTreeSection {
			if strings.TrimSpace(line) == "" {
				break
			}
			treeLines = append(treeLines, line)
		}
	}
	
	if len(treeLines) > 0 {
		return strings.Join(treeLines, "\n")
	}
	
	// If no structured tree found, return the full content
	return content
}

// GetTFStatus returns TF status
func (r *ROSManager) GetTFStatus() (map[string]interface{}, error) {
	status := map[string]interface{}{
		"tf_topics":        []string{},
		"tf_nodes":         []string{},
		"tf_available":     false,
		"methods_available": []string{},
	}
	
	// Check for TF topics
	topics, err := r.GetTopics()
	if err == nil {
		tfTopics := make([]string, 0)
		for _, topic := range topics {
			if strings.Contains(topic, "/tf") || strings.Contains(topic, "/tf_static") {
				tfTopics = append(tfTopics, topic)
			}
		}
		status["tf_topics"] = tfTopics
		status["tf_available"] = len(tfTopics) > 0
	}
	
	// Check for TF-related nodes
	nodes, err := r.GetNodes()
	if err == nil {
		tfNodes := make([]string, 0)
		for _, node := range nodes {
			if strings.Contains(strings.ToLower(node), "tf") || strings.Contains(strings.ToLower(node), "transform") {
				tfNodes = append(tfNodes, node)
			}
		}
		status["tf_nodes"] = tfNodes
	}
	
	// Check available methods
	methods := make([]string, 0)
	
	// Check for view_frames
	if _, err := exec.LookPath("ros2"); err == nil {
		cmd := exec.Command("ros2", "run", "tf2_tools", "view_frames", "--help")
		if cmd.Run() == nil {
			methods = append(methods, "view_frames")
		}
	}
	
	// Check for tf2_echo
	if _, err := exec.LookPath("ros2"); err == nil {
		cmd := exec.Command("ros2", "run", "tf2_ros", "tf2_echo", "--help")
		if cmd.Run() == nil {
			methods = append(methods, "tf2_echo")
		}
	}
	
	status["methods_available"] = methods
	
	return status, nil
}

// GetTFFramesFiles returns available TF frames files
func (r *ROSManager) GetTFFramesFiles() (map[string]interface{}, error) {
	framesDir := "/Users/jiteshbhati/Projects/tf2_frames"
	if _, err := os.Stat(framesDir); os.IsNotExist(err) {
		return map[string]interface{}{"error": "Frames directory not found"}, nil
	}
	
	entries, err := os.ReadDir(framesDir)
	if err != nil {
		return map[string]interface{}{"error": fmt.Sprintf("Failed to read frames directory: %v", err)}, nil
	}
	
	framesFiles := make([]string, 0)
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasPrefix(entry.Name(), "frames") && strings.HasSuffix(entry.Name(), ".txt") {
			framesFiles = append(framesFiles, entry.Name())
		}
	}
	
	return map[string]interface{}{"files": framesFiles}, nil
}

// GetTFFramesFile returns content of a TF frames file
func (r *ROSManager) GetTFFramesFile(filename string) (map[string]interface{}, error) {
	framesDir := "/Users/jiteshbhati/Projects/tf2_frames"
	if _, err := os.Stat(framesDir); os.IsNotExist(err) {
		return map[string]interface{}{"error": "Frames directory not found"}, nil
	}
	
	filePath := filepath.Join(framesDir, filename)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return map[string]interface{}{"error": fmt.Sprintf("File not found: %s", filename)}, nil
	}
	
	content, err := os.ReadFile(filePath)
	if err != nil {
		return map[string]interface{}{"error": fmt.Sprintf("Error reading file %s: %v", filename, err)}, nil
	}
	
	return map[string]interface{}{
		"filename": filename,
		"content":  string(content),
	}, nil
}

// GenerateTFDiagram generates TF tree diagram
func (r *ROSManager) GenerateTFDiagram() {
	framesDir := "/Users/jiteshbhati/Projects/tf2_frames"
	if err := os.MkdirAll(framesDir, 0755); err != nil {
		r.addTerminalOutput(fmt.Sprintf("Error creating frames directory: %v", err))
		return
	}
	
	cmd := fmt.Sprintf("cd %s && ros2 run tf2_tools view_frames", framesDir)
	r.executeCommand(cmd)
}

// GetTerminalOutput returns terminal output
func (r *ROSManager) GetTerminalOutput() string {
	r.outputMutex.RLock()
	defer r.outputMutex.RUnlock()
	
	// Return last 100 lines
	start := 0
	if len(r.terminalOutput) > 100 {
		start = len(r.terminalOutput) - 100
	}
	
	return strings.Join(r.terminalOutput[start:], "\n")
}

// GetEchoOutput returns echo output for a specific window
func (r *ROSManager) GetEchoOutput(window string) string {
	r.processMutex.RLock()
	defer r.processMutex.RUnlock()
	
	output, exists := r.echoOutputs[window]
	if !exists || len(output) == 0 {
		return "No echo output available for this window."
	}
	
	// Return last 50 lines
	start := 0
	if len(output) > 50 {
		start = len(output) - 50
	}
	
	return strings.Join(output[start:], "\n")
}

// executeCommand executes a command and captures output
func (r *ROSManager) executeCommand(command string) {
	r.addTerminalOutput(fmt.Sprintf("\n=== Executing: %s ===", command))
	
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	output, err := cmd.CombinedOutput()
	
	if err != nil {
		r.addTerminalOutput(fmt.Sprintf("Command failed: %v", err))
	} else {
		r.addTerminalOutput("Command completed successfully!")
	}
	
	if len(output) > 0 {
		r.addTerminalOutput(string(output))
	}
}

// addTerminalOutput adds output to the terminal buffer
func (r *ROSManager) addTerminalOutput(output string) {
	r.outputMutex.Lock()
	defer r.outputMutex.Unlock()
	
	r.terminalOutput = append(r.terminalOutput, output)
	
	// Keep only last 1000 lines to prevent memory issues
	if len(r.terminalOutput) > 1000 {
		r.terminalOutput = r.terminalOutput[len(r.terminalOutput)-1000:]
	}
}
