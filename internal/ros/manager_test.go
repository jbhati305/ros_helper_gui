package ros

import (
	"testing"
)

func TestNew(t *testing.T) {
	manager := New()
	if manager == nil {
		t.Error("New() returned nil")
	}
	
	if manager.terminalOutput == nil {
		t.Error("terminalOutput should be initialized")
	}
	
	if manager.echoProcesses == nil {
		t.Error("echoProcesses should be initialized")
	}
}

func TestIsROSPackage(t *testing.T) {
	manager := New()
	
	// Test with a non-existent path
	result := manager.isROSPackage("/non/existent/path")
	if result {
		t.Error("isROSPackage should return false for non-existent path")
	}
}

func TestAddTerminalOutput(t *testing.T) {
	manager := New()
	
	// Add some output
	manager.addTerminalOutput("test output 1")
	manager.addTerminalOutput("test output 2")
	
	// Check that output was added
	output := manager.GetTerminalOutput()
	if output == "" {
		t.Error("GetTerminalOutput should return the added output")
	}
	
	// Check that output contains our test strings
	if len(manager.terminalOutput) != 2 {
		t.Errorf("Expected 2 output lines, got %d", len(manager.terminalOutput))
	}
}

func TestGetWorkspaces(t *testing.T) {
	manager := New()
	
	workspaces, err := manager.GetWorkspaces()
	if err != nil {
		t.Logf("GetWorkspaces returned error: %v", err)
		// This is expected if ROS2 is not installed or no workspaces exist
	}
	
	// Should return a slice (even if empty)
	if workspaces == nil {
		t.Error("GetWorkspaces should return a slice, not nil")
	}
}

func TestGetPackages(t *testing.T) {
	manager := New()
	
	// Test with empty workspace
	packages, err := manager.GetPackages("")
	if err == nil {
		t.Error("GetPackages should return error for empty workspace")
	}
	
	// Test with non-existent workspace
	packages, err = manager.GetPackages("/non/existent/workspace")
	if err == nil {
		t.Error("GetPackages should return error for non-existent workspace")
	}
	
	// Should return a slice (even if empty)
	if packages == nil {
		t.Error("GetPackages should return a slice, not nil")
	}
}
