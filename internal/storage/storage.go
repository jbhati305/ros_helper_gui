package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type Storage struct {
	commands map[string]string
	mutex    sync.RWMutex
	configFile string
}

func New() *Storage {
	configFile := filepath.Join(os.Getenv("HOME"), ".ros_helper_gui_commands.json")
	storage := &Storage{
		commands:   make(map[string]string),
		configFile: configFile,
	}
	
	storage.loadCommands()
	return storage
}

// loadCommands loads custom commands from file
func (s *Storage) loadCommands() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	// Set default commands if file doesn't exist
	if _, err := os.Stat(s.configFile); os.IsNotExist(err) {
		s.commands = map[string]string{
			"Kill all ROS nodes": "pkill -f ros",
			"List all ROS nodes": "ros2 node list",
			"List all topics":    "ros2 topic list",
			"List all services":  "ros2 service list",
			"List all actions":   "ros2 action list",
			"List TF tree":       "ros2 run tf2_tools view_frames",
			"Echo topic":         "ros2 topic echo",
			"Call service":       "ros2 service call",
		}
		s.saveCommands()
		return
	}
	
	// Load from file
	data, err := os.ReadFile(s.configFile)
	if err != nil {
		// If file is corrupted, use defaults
		s.commands = map[string]string{
			"Kill all ROS nodes": "pkill -f ros",
			"List all ROS nodes": "ros2 node list",
			"List all topics":    "ros2 topic list",
			"List all services":  "ros2 service list",
			"List all actions":   "ros2 action list",
			"List TF tree":       "ros2 run tf2_tools view_frames",
			"Echo topic":         "ros2 topic echo",
			"Call service":       "ros2 service call",
		}
		return
	}
	
	if err := json.Unmarshal(data, &s.commands); err != nil {
		// If JSON is corrupted, use defaults
		s.commands = map[string]string{
			"Kill all ROS nodes": "pkill -f ros",
			"List all ROS nodes": "ros2 node list",
			"List all topics":    "ros2 topic list",
			"List all services":  "ros2 service list",
			"List all actions":   "ros2 action list",
			"List TF tree":       "ros2 run tf2_tools view_frames",
			"Echo topic":         "ros2 topic echo",
			"Call service":       "ros2 service call",
		}
	}
}

// saveCommands saves custom commands to file
func (s *Storage) saveCommands() error {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	
	data, err := json.MarshalIndent(s.commands, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal commands: %v", err)
	}
	
	// Ensure directory exists
	dir := filepath.Dir(s.configFile)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %v", err)
	}
	
	if err := os.WriteFile(s.configFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %v", err)
	}
	
	return nil
}

// GetCommands returns all custom commands
func (s *Storage) GetCommands() map[string]string {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	
	// Return a copy to prevent external modification
	commands := make(map[string]string)
	for k, v := range s.commands {
		commands[k] = v
	}
	
	return commands
}

// AddCommand adds a new custom command
func (s *Storage) AddCommand(name, command string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	s.commands[name] = command
	return s.saveCommands()
}

// RemoveCommand removes a custom command
func (s *Storage) RemoveCommand(name string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	delete(s.commands, name)
	return s.saveCommands()
}

// GetCommand returns a specific command
func (s *Storage) GetCommand(name string) (string, bool) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	
	command, exists := s.commands[name]
	return command, exists
}

// UpdateCommand updates an existing command
func (s *Storage) UpdateCommand(name, command string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	if _, exists := s.commands[name]; !exists {
		return fmt.Errorf("command '%s' not found", name)
	}
	
	s.commands[name] = command
	return s.saveCommands()
}

// ListCommandNames returns all command names
func (s *Storage) ListCommandNames() []string {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	
	names := make([]string, 0, len(s.commands))
	for name := range s.commands {
		names = append(names, name)
	}
	
	return names
}

// ClearCommands removes all custom commands and resets to defaults
func (s *Storage) ClearCommands() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	s.commands = map[string]string{
		"Kill all ROS nodes": "pkill -f ros",
		"List all ROS nodes": "ros2 node list",
		"List all topics":    "ros2 topic list",
		"List all services":  "ros2 service list",
		"List all actions":   "ros2 action list",
		"List TF tree":       "ros2 run tf2_tools view_frames",
		"Echo topic":         "ros2 topic echo",
		"Call service":       "ros2 service call",
	}
	
	return s.saveCommands()
}

// GetConfigFilePath returns the path to the config file
func (s *Storage) GetConfigFilePath() string {
	return s.configFile
}

// ReloadCommands reloads commands from file
func (s *Storage) ReloadCommands() {
	s.loadCommands()
}
