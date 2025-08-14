package server

import (
	"context"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"ros_helper_gui/internal/config"
	"ros_helper_gui/internal/handlers"
	"ros_helper_gui/internal/websocket"
)

type Server struct {
	config   *config.Config
	router   *gin.Engine
	handlers *handlers.Handlers
	wsHub    *websocket.Hub
	server   *http.Server
}

func New(cfg *config.Config) *Server {
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()
	
	// Create WebSocket hub
	wsHub := websocket.NewHub()
	go wsHub.Run()
	
	// Create handlers with WebSocket support
	h := handlers.NewWithWebSocket(cfg, wsHub)
	
	srv := &Server{
		config:   cfg,
		router:   router,
		handlers: h,
		wsHub:    wsHub,
	}
	
	srv.setupRoutes()
	return srv
}

func (s *Server) setupRoutes() {
	// Load HTML templates with fallback paths
	templates := s.loadTemplates()
	if templates != nil {
		s.router.SetHTMLTemplate(templates)
	}
	
	// Serve static files
	s.router.Static("/static", s.config.GetStaticDir())
	
	// WebSocket endpoint
	s.router.GET("/ws", s.handleWebSocket)
	
	// API routes
	api := s.router.Group("/api")
	{
		// Workspace and package management
		api.GET("/workspaces", s.handlers.GetWorkspaces)
		api.POST("/packages", s.handlers.GetPackages)
		api.POST("/build", s.handlers.BuildPackages)
		
		// Node management
		api.GET("/nodes", s.handlers.GetNodes)
		api.POST("/kill_nodes", s.handlers.KillNodes)
		api.POST("/kill_all_nodes", s.handlers.KillAllNodes)
		
		// Custom commands
		api.GET("/commands", s.handlers.GetCommands)
		api.POST("/add_command", s.handlers.AddCommand)
		api.POST("/execute_command", s.handlers.ExecuteCommand)
		
		// Topics
		api.GET("/topics", s.handlers.GetTopics)
		api.POST("/topic_info", s.handlers.GetTopicInfo)
		api.POST("/start_echo", s.handlers.StartEcho)
		api.POST("/stop_echo", s.handlers.StopEcho)
		api.GET("/echo_output", s.handlers.GetEchoOutput)
		
		// Actions
		api.GET("/actions", s.handlers.GetActions)
		api.POST("/action_info", s.handlers.GetActionInfo)
		
		// Services
		api.GET("/services", s.handlers.GetServices)
		api.POST("/service_info", s.handlers.GetServiceInfo)
		api.POST("/call_service", s.handlers.CallService)
		
		// Lifecycle management
		api.GET("/lifecycle_nodes", s.handlers.GetLifecycleNodes)
		api.POST("/lifecycle_manage", s.handlers.LifecycleManage)
		
		// TF tree
		api.GET("/tf_tree", s.handlers.GetTFTree)
		api.GET("/tf_status", s.handlers.GetTFStatus)
		api.GET("/tf_frames_files", s.handlers.GetTFFramesFiles)
		api.POST("/tf_frames_file", s.handlers.GetTFFramesFile)
		api.POST("/generate_tf_diagram", s.handlers.GenerateTFDiagram)
		
		// Terminal output
		api.GET("/terminal_output", s.handlers.GetTerminalOutput)
	}
	
	// Serve main page
	s.router.GET("/", s.handlers.Index)
}

func (s *Server) loadTemplates() *template.Template {
	// Load templates from the templates directory
	templates, err := template.ParseGlob("templates/*.html")
	if err != nil {
		log.Printf("Failed to load templates: %v", err)
		return nil
	}
	
	log.Printf("Templates loaded successfully")
	return templates
}

func (s *Server) handleWebSocket(c *gin.Context) {
	websocket.ServeWs(s.wsHub, c.Writer, c.Request)
}

func (s *Server) Start() error {
	addr := fmt.Sprintf("%s:%s", s.config.Host, s.config.Port)
	
	s.server = &http.Server{
		Addr:    addr,
		Handler: s.router,
	}
	
	log.Printf("Server starting on http://%s", addr)
	log.Println("Opening web interface in your browser...")
	
	// Open browser after a short delay
	go func() {
		time.Sleep(1 * time.Second)
		s.openBrowser()
	}()
	
	return s.server.ListenAndServe()
}

func (s *Server) Shutdown() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	if err := s.server.Shutdown(ctx); err != nil {
		log.Printf("Error shutting down server: %v", err)
	}
	
	s.wsHub.Shutdown()
}

func (s *Server) openBrowser() {
	url := fmt.Sprintf("http://localhost:%s", s.config.Port)
	log.Printf("Opening browser to: %s", url)
	
	// Browser opening implementation
	// like github.com/pkg/browser to open the browser
	// For now, we'll just log the URL
}
