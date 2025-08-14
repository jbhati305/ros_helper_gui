package websocket

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for development
	},
}

type Client struct {
	hub  *Hub
	conn *websocket.Conn
	send chan []byte
}

type Hub struct {
	clients    map[*Client]bool
	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client
	mutex      sync.RWMutex
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan []byte),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mutex.Lock()
			h.clients[client] = true
			h.mutex.Unlock()
			log.Printf("Client connected. Total clients: %d", len(h.clients))
			
		case client := <-h.unregister:
			h.mutex.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}
			h.mutex.Unlock()
			log.Printf("Client disconnected. Total clients: %d", len(h.clients))
			
		case message := <-h.broadcast:
			h.mutex.RLock()
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}
			h.mutex.RUnlock()
		}
	}
}

func (h *Hub) Shutdown() {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	
	for client := range h.clients {
		close(client.send)
		delete(h.clients, client)
	}
}

func (h *Hub) Broadcast(message interface{}) {
	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling message: %v", err)
		return
	}
	
	h.broadcast <- data
}

func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()
	
	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}
		
		// Handle incoming messages if needed
		log.Printf("Received message: %s", message)
	}
}

func (c *Client) writePump() {
	defer func() {
		c.conn.Close()
	}()
	
	for {
		select {
		case message, ok := <-c.send:
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			
			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			
			w.Write(message)
			
			if err := w.Close(); err != nil {
				return
			}
		}
	}
}

func ServeWs(hub *Hub, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	
	client := &Client{
		hub:  hub,
		conn: conn,
		send: make(chan []byte, 256),
	}
	
	client.hub.register <- client
	
	go client.writePump()
	go client.readPump()
}

// BroadcastTerminalOutput sends terminal output to all connected clients
func (h *Hub) BroadcastTerminalOutput(output string) {
	message := map[string]interface{}{
		"type": "terminal_output",
		"data": output,
	}
	
	h.Broadcast(message)
}

// BroadcastNodeUpdate sends node list updates to all connected clients
func (h *Hub) BroadcastNodeUpdate(nodes []string) {
	message := map[string]interface{}{
		"type": "node_update",
		"data": nodes,
	}
	
	h.Broadcast(message)
}

// BroadcastTopicUpdate sends topic list updates to all connected clients
func (h *Hub) BroadcastTopicUpdate(topics []string) {
	message := map[string]interface{}{
		"type": "topic_update",
		"data": topics,
	}
	
	h.Broadcast(message)
}

// BroadcastServiceUpdate sends service list updates to all connected clients
func (h *Hub) BroadcastServiceUpdate(services []string) {
	message := map[string]interface{}{
		"type": "service_update",
		"data": services,
	}
	
	h.Broadcast(message)
}

// BroadcastActionUpdate sends action list updates to all connected clients
func (h *Hub) BroadcastActionUpdate(actions []string) {
	message := map[string]interface{}{
		"type": "action_update",
		"data": actions,
	}
	
	h.Broadcast(message)
}

// BroadcastCommandResult sends command execution results to all connected clients
func (h *Hub) BroadcastCommandResult(command string, result string, success bool) {
	message := map[string]interface{}{
		"type":    "command_result",
		"command": command,
		"result":  result,
		"success": success,
	}
	
	h.Broadcast(message)
}

// GetConnectedClientsCount returns the number of connected clients
func (h *Hub) GetConnectedClientsCount() int {
	h.mutex.RLock()
	defer h.mutex.RUnlock()
	
	return len(h.clients)
}
