package daemon

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

type StateMessage struct {
	Type      string     `json:"type"`
	Timestamp string     `json:"timestamp"`
	State     AgentState `json:"state"`
}

type AgentState struct {
	Mode        string     `json:"mode"`
	Thinking    bool       `json:"thinking"`
	Speaking    bool       `json:"speaking"`
	LastEvent   string     `json:"last_event"`
	SphereColor [3]float64 `json:"sphere_color"`
	Intensity   float64    `json:"sphere_intensity"`
	Ripple      bool       `json:"ripple"`
	TraceID     uint64     `json:"trace_id"`
}

type WebSocketServer struct {
	mu       sync.RWMutex
	clients  map[*websocket.Conn]bool
	upgrader websocket.Upgrader
	addr     string
	server   *http.Server
	wg       sync.WaitGroup
}

func NewWebSocketServer(addr string) *WebSocketServer {
	return &WebSocketServer{
		clients: make(map[*websocket.Conn]bool),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
		addr: addr,
	}
}

func (wss *WebSocketServer) Start() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", wss.handleWebSocket)
	wss.server = &http.Server{
		Addr:    wss.addr,
		Handler: mux,
	}
	wss.wg.Add(1)
	go func() {
		defer wss.wg.Done()
		if err := wss.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("WebSocket server error: %v", err)
		}
	}()
	log.Printf("WebSocket server listening on %s/ws", wss.addr)
	return nil
}

func (wss *WebSocketServer) Stop() {
	if wss.server != nil {
		wss.server.Close()
	}
	wss.mu.Lock()
	for client := range wss.clients {
		client.Close()
	}
	wss.clients = make(map[*websocket.Conn]bool)
	wss.mu.Unlock()
	wss.wg.Wait()
}

func (wss *WebSocketServer) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := wss.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	wss.mu.Lock()
	wss.clients[conn] = true
	wss.mu.Unlock()

	go func() {
		defer func() {
			wss.mu.Lock()
			delete(wss.clients, conn)
			wss.mu.Unlock()
			conn.Close()
		}()
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				break
			}
		}
	}()
}

func (wss *WebSocketServer) Broadcast(msg StateMessage) {
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}
	wss.mu.RLock()
	defer wss.mu.RUnlock()
	for client := range wss.clients {
		client.WriteMessage(websocket.TextMessage, data)
	}
}
