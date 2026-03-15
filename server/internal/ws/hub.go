package ws

import (
	"log"
	"sync"
)

// ClientMessage wraps a message with its sender.
type ClientMessage struct {
	Client *Client
	Data   []byte
}

// MessageHandler processes incoming client messages.
type MessageHandler func(client *Client, data []byte)

// DisconnectHandler is called when a client disconnects.
type DisconnectHandler func(client *Client)

// Hub manages all active WebSocket clients.
type Hub struct {
	Clients      map[string]*Client
	Register     chan *Client
	Unregister   chan *Client
	Message      chan *ClientMessage
	mu           sync.RWMutex
	onMessage    MessageHandler
	onDisconnect DisconnectHandler
}

func NewHub(onMessage MessageHandler, onDisconnect DisconnectHandler) *Hub {
	return &Hub{
		Clients:      make(map[string]*Client),
		Register:     make(chan *Client),
		Unregister:   make(chan *Client),
		Message:      make(chan *ClientMessage, 256),
		onMessage:    onMessage,
		onDisconnect: onDisconnect,
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.mu.Lock()
			h.Clients[client.ID] = client
			h.mu.Unlock()
			log.Printf("client connected: %s", client.ID)

		case client := <-h.Unregister:
			h.mu.Lock()
			if _, ok := h.Clients[client.ID]; ok {
				delete(h.Clients, client.ID)
				close(client.Send)
			}
			h.mu.Unlock()
			log.Printf("client disconnected: %s", client.ID)
			if h.onDisconnect != nil {
				h.onDisconnect(client)
			}

		case msg := <-h.Message:
			if h.onMessage != nil {
				h.onMessage(msg.Client, msg.Data)
			}
		}
	}
}

// GetClient returns a client by ID.
func (h *Hub) GetClient(id string) *Client {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.Clients[id]
}
