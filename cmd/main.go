package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"ros_helper_gui/internal/server"
	"ros_helper_gui/internal/config"
)

func main() {
	log.Println("Starting ROS2 Helper GUI...")
	
	// Load configuration
	cfg := config.Load()
	
	// Create and start server
	srv := server.New(cfg)
	
	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	
	go func() {
		<-sigChan
		log.Println("Shutting down server...")
		srv.Shutdown()
	}()
	
	// Start server
	if err := srv.Start(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
