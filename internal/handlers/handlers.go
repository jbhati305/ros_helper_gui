package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"ros_helper_gui/internal/config"
	"ros_helper_gui/internal/ros"
	"ros_helper_gui/internal/storage"
	"ros_helper_gui/internal/websocket"
)

type Handlers struct {
	config  *config.Config
	ros     *ros.ROSManager
	storage *storage.Storage
}

func New(cfg *config.Config) *Handlers {
	return &Handlers{
		config:  cfg,
		ros:     ros.New(),
		storage: storage.New(),
	}
}

func NewWithWebSocket(cfg *config.Config, hub *websocket.Hub) *Handlers {
	return &Handlers{
		config:  cfg,
		ros:     ros.NewWithWebSocket(hub),
		storage: storage.New(),
	}
}

// Index serves the main page
func (h *Handlers) Index(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", gin.H{
		"title": "ROS2 Helper GUI",
	})
}

// GetWorkspaces returns available ROS2 workspaces
func (h *Handlers) GetWorkspaces(c *gin.Context) {
	workspaces, err := h.ros.GetWorkspaces()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, workspaces)
}

// GetPackages returns packages in a workspace
func (h *Handlers) GetPackages(c *gin.Context) {
	var req struct {
		Workspace string `json:"workspace"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}
	
	packages, err := h.ros.GetPackages(req.Workspace)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, packages)
}

// BuildPackages builds selected packages
func (h *Handlers) BuildPackages(c *gin.Context) {
	var req struct {
		Workspace string   `json:"workspace"`
		Packages  []string `json:"packages"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}
	
	if req.Workspace == "" || len(req.Packages) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Workspace and packages required"})
		return
	}
	
	go h.ros.BuildPackages(req.Workspace, req.Packages)
	c.JSON(http.StatusOK, gin.H{"message": "Build started"})
}

// GetNodes returns active ROS2 nodes
func (h *Handlers) GetNodes(c *gin.Context) {
	nodes, err := h.ros.GetNodes()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, nodes)
}

// KillNodes kills selected nodes
func (h *Handlers) KillNodes(c *gin.Context) {
	var req struct {
		Nodes []string `json:"nodes"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}
	
	if len(req.Nodes) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No nodes specified"})
		return
	}
	
	go h.ros.KillNodes(req.Nodes)
	c.JSON(http.StatusOK, gin.H{"message": "Killing nodes"})
}

// KillAllNodes kills all ROS2 nodes
func (h *Handlers) KillAllNodes(c *gin.Context) {
	go h.ros.KillAllNodes()
	c.JSON(http.StatusOK, gin.H{"message": "Killing all nodes"})
}

// GetCommands returns custom commands
func (h *Handlers) GetCommands(c *gin.Context) {
	commands := h.storage.GetCommands()
	c.JSON(http.StatusOK, commands)
}

// AddCommand adds a new custom command
func (h *Handlers) AddCommand(c *gin.Context) {
	var req struct {
		Name    string `json:"name"`
		Command string `json:"command"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}
	
	if req.Name == "" || req.Command == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Name and command required"})
		return
	}
	
	h.storage.AddCommand(req.Name, req.Command)
	c.JSON(http.StatusOK, gin.H{"message": "Command added"})
}

// ExecuteCommand executes a custom command
func (h *Handlers) ExecuteCommand(c *gin.Context) {
	var req struct {
		Command string `json:"command"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}
	
	if req.Command == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Command required"})
		return
	}
	
	go h.ros.ExecuteCommand(req.Command)
	c.JSON(http.StatusOK, gin.H{"message": "Command executed"})
}

// GetTopics returns active ROS2 topics
func (h *Handlers) GetTopics(c *gin.Context) {
	topics, err := h.ros.GetTopics()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, topics)
}

// GetTopicInfo returns information about a topic
func (h *Handlers) GetTopicInfo(c *gin.Context) {
	var req struct {
		Topic string `json:"topic"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}
	
	if req.Topic == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Topic name required"})
		return
	}
	
	info, err := h.ros.GetTopicInfo(req.Topic)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, info)
}

// StartEcho starts echoing a topic
func (h *Handlers) StartEcho(c *gin.Context) {
	var req struct {
		Topic  string `json:"topic"`
		Window string `json:"window"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}
	
	if req.Topic == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Topic name required"})
		return
	}
	
	processID, err := h.ros.StartEcho(req.Topic, req.Window)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"success": true, "process_id": processID})
}

// StopEcho stops echoing a topic
func (h *Handlers) StopEcho(c *gin.Context) {
	var req struct {
		ProcessID string `json:"process_id"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}
	
	if req.ProcessID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Process ID required"})
		return
	}
	
	err := h.ros.StopEcho(req.ProcessID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// GetActions returns active ROS2 actions
func (h *Handlers) GetActions(c *gin.Context) {
	actions, err := h.ros.GetActions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, actions)
}

// GetActionInfo returns information about an action
func (h *Handlers) GetActionInfo(c *gin.Context) {
	var req struct {
		Action string `json:"action"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}
	
	if req.Action == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Action name required"})
		return
	}
	
	info, err := h.ros.GetActionInfo(req.Action)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, info)
}

// GetServices returns active ROS2 services
func (h *Handlers) GetServices(c *gin.Context) {
	services, err := h.ros.GetServices()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, services)
}

// GetServiceInfo returns information about a service
func (h *Handlers) GetServiceInfo(c *gin.Context) {
	var req struct {
		Service string `json:"service"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}
	
	if req.Service == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Service name required"})
		return
	}
	
	info, err := h.ros.GetServiceInfo(req.Service)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, info)
}

// CallService calls a ROS2 service
func (h *Handlers) CallService(c *gin.Context) {
	var req struct {
		Service     string `json:"service"`
		ServiceType string `json:"service_type"`
		Args        string `json:"args"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}
	
	if req.Service == "" || req.ServiceType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Service name and type required"})
		return
	}
	
	go h.ros.CallService(req.Service, req.ServiceType, req.Args)
	c.JSON(http.StatusOK, gin.H{"message": "Calling service"})
}

// GetLifecycleNodes returns lifecycle nodes
func (h *Handlers) GetLifecycleNodes(c *gin.Context) {
	nodes, err := h.ros.GetLifecycleNodes()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, nodes)
}

// LifecycleManage manages lifecycle nodes
func (h *Handlers) LifecycleManage(c *gin.Context) {
	var req struct {
		Node   string `json:"node"`
		Action string `json:"action"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}
	
	if req.Node == "" || req.Action == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Node and action required"})
		return
	}
	
	go h.ros.LifecycleManage(req.Node, req.Action)
	c.JSON(http.StatusOK, gin.H{"message": "Managing lifecycle node"})
}

// GetTFTree returns TF tree information
func (h *Handlers) GetTFTree(c *gin.Context) {
	tree, err := h.ros.GetTFTree()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, tree)
}

// GetTFStatus returns TF status
func (h *Handlers) GetTFStatus(c *gin.Context) {
	status, err := h.ros.GetTFStatus()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, status)
}

// GetTFFramesFiles returns available TF frames files
func (h *Handlers) GetTFFramesFiles(c *gin.Context) {
	files, err := h.ros.GetTFFramesFiles()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, files)
}

// GetTFFramesFile returns content of a TF frames file
func (h *Handlers) GetTFFramesFile(c *gin.Context) {
	var req struct {
		Filename string `json:"filename"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}
	
	if req.Filename == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Filename required"})
		return
	}
	
	content, err := h.ros.GetTFFramesFile(req.Filename)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, content)
}

// GenerateTFDiagram generates TF tree diagram
func (h *Handlers) GenerateTFDiagram(c *gin.Context) {
	go h.ros.GenerateTFDiagram()
	c.JSON(http.StatusOK, gin.H{"message": "Generating TF tree diagram"})
}

// GetTerminalOutput returns terminal output
func (h *Handlers) GetTerminalOutput(c *gin.Context) {
	output := h.ros.GetTerminalOutput()
	c.JSON(http.StatusOK, gin.H{"output": output})
}

// GetEchoOutput returns echo output for a specific window
func (h *Handlers) GetEchoOutput(c *gin.Context) {
	window := c.Query("window")
	if window == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Window parameter required"})
		return
	}
	
	output := h.ros.GetEchoOutput(window)
	c.JSON(http.StatusOK, gin.H{"output": output})
}
