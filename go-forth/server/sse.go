package server

import (
	"encoding/json"
	"fmt"
	"sync"
)

// Hub manages connected SSE clients and broadcasts events to them
type Hub struct {
	clients map[chan string]bool
	mu      sync.RWMutex
}

// NewHub creates a new SSE hub
func NewHub() *Hub {
	return &Hub{
		clients: make(map[chan string]bool),
	}
}

// Register adds a client channel to the hub
func (hub *Hub) Register(ch chan string) {
	hub.mu.Lock()
	defer hub.mu.Unlock()
	hub.clients[ch] = true
}

// Unregister removes a client channel from the hub and closes it
func (hub *Hub) Unregister(ch chan string) {
	hub.mu.Lock()
	defer hub.mu.Unlock()
	if _, ok := hub.clients[ch]; ok {
		delete(hub.clients, ch)
		close(ch)
	}
}

// Broadcast sends an event to all connected SSE clients
func (hub *Hub) Broadcast(eventType string, data interface{}) {
	payload, err := json.Marshal(data)
	if err != nil {
		return
	}

	msg := fmt.Sprintf("event: %s\ndata: %s\n\n", eventType, string(payload))

	hub.mu.RLock()
	defer hub.mu.RUnlock()
	for ch := range hub.clients {
		select {
		case ch <- msg:
		default:
			// Client buffer full, skip this event
		}
	}
}
