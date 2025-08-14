package storage

import (
	"os"
	"testing"
)

func TestNew(t *testing.T) {
	storage := New()
	if storage == nil {
		t.Error("New() returned nil")
	}
	
	if storage.commands == nil {
		t.Error("commands should be initialized")
	}
}

func TestAddCommand(t *testing.T) {
	storage := New()
	
	// Add a command
	err := storage.AddCommand("test_command", "echo 'test'")
	if err != nil {
		t.Errorf("AddCommand failed: %v", err)
	}
	
	// Check that command was added
	command, exists := storage.GetCommand("test_command")
	if !exists {
		t.Error("Command should exist after adding")
	}
	
	if command != "echo 'test'" {
		t.Errorf("Expected 'echo \\'test\\'', got '%s'", command)
	}
}

func TestRemoveCommand(t *testing.T) {
	storage := New()
	
	// Add a command
	storage.AddCommand("test_command", "echo 'test'")
	
	// Remove the command
	err := storage.RemoveCommand("test_command")
	if err != nil {
		t.Errorf("RemoveCommand failed: %v", err)
	}
	
	// Check that command was removed
	_, exists := storage.GetCommand("test_command")
	if exists {
		t.Error("Command should not exist after removing")
	}
}

func TestGetCommands(t *testing.T) {
	storage := New()
	
	// Add some commands
	storage.AddCommand("cmd1", "echo 'cmd1'")
	storage.AddCommand("cmd2", "echo 'cmd2'")
	
	// Get all commands
	commands := storage.GetCommands()
	
	if len(commands) < 2 {
		t.Errorf("Expected at least 2 commands, got %d", len(commands))
	}
	
	// Check that our commands are there
	if commands["cmd1"] != "echo 'cmd1'" {
		t.Error("cmd1 not found or has wrong value")
	}
	
	if commands["cmd2"] != "echo 'cmd2'" {
		t.Error("cmd2 not found or has wrong value")
	}
}

func TestListCommandNames(t *testing.T) {
	storage := New()
	
	// Add some commands
	storage.AddCommand("cmd1", "echo 'cmd1'")
	storage.AddCommand("cmd2", "echo 'cmd2'")
	
	// Get command names
	names := storage.ListCommandNames()
	
	if len(names) < 2 {
		t.Errorf("Expected at least 2 command names, got %d", len(names))
	}
	
	// Check that our command names are there
	foundCmd1 := false
	foundCmd2 := false
	
	for _, name := range names {
		if name == "cmd1" {
			foundCmd1 = true
		}
		if name == "cmd2" {
			foundCmd2 = true
		}
	}
	
	if !foundCmd1 {
		t.Error("cmd1 not found in command names")
	}
	
	if !foundCmd2 {
		t.Error("cmd2 not found in command names")
	}
}

func TestUpdateCommand(t *testing.T) {
	storage := New()
	
	// Add a command
	storage.AddCommand("test_command", "echo 'old'")
	
	// Update the command
	err := storage.UpdateCommand("test_command", "echo 'new'")
	if err != nil {
		t.Errorf("UpdateCommand failed: %v", err)
	}
	
	// Check that command was updated
	command, exists := storage.GetCommand("test_command")
	if !exists {
		t.Error("Command should exist after updating")
	}
	
	if command != "echo 'new'" {
		t.Errorf("Expected 'echo \\'new\\'', got '%s'", command)
	}
}

func TestUpdateNonExistentCommand(t *testing.T) {
	storage := New()
	
	// Try to update a non-existent command
	err := storage.UpdateCommand("non_existent", "echo 'new'")
	if err == nil {
		t.Error("UpdateCommand should fail for non-existent command")
	}
}

func TestClearCommands(t *testing.T) {
	storage := New()
	
	// Add some commands
	storage.AddCommand("cmd1", "echo 'cmd1'")
	storage.AddCommand("cmd2", "echo 'cmd2'")
	
	// Clear commands
	err := storage.ClearCommands()
	if err != nil {
		t.Errorf("ClearCommands failed: %v", err)
	}
	
	// Check that default commands are present
	commands := storage.GetCommands()
	
	// Should have default commands
	if len(commands) == 0 {
		t.Error("ClearCommands should restore default commands")
	}
	
	// Check for a default command
	_, exists := storage.GetCommand("Kill all ROS nodes")
	if !exists {
		t.Error("Default command 'Kill all ROS nodes' should exist after clearing")
	}
}

func TestConfigFilePath(t *testing.T) {
	storage := New()
	
	configPath := storage.GetConfigFilePath()
	if configPath == "" {
		t.Error("GetConfigFilePath should return a non-empty path")
	}
	
	// Should contain the home directory
	home := os.Getenv("HOME")
	if home != "" && len(configPath) < len(home) {
		t.Error("Config file path should be in home directory")
	}
}
