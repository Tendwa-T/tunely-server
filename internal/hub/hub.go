// Package hub is used to control and keep track of the devices connected to the system via WebSocks
package hub

import (
	"encoding/json"
	"log"
	"sync"

	"github.com/Tendwa-T/tunely-server/internal/models"
	"github.com/gorilla/websocket"
)

// Client represents one connected device
type Client struct {
	UserID string
	Conn   *websocket.Conn
	Send   chan []byte
}

// Hub manages all connected clients and routes messages
type Hub struct {
	mu         sync.RWMutex
	clients    map[string][]*Client // userID -> []clients (same user, multiple devices)
	Broadcast  chan BroadcastMsg
	Register   chan *Client
	Unregister chan *Client
}

type BroadcastMsg struct {
	// Can go to one user or multiple users. if to user is set
	ToUserID string
	Message  models.WSMessage
}

func New() *Hub {
	return &Hub{
		clients:    make(map[string][]*Client),
		Broadcast:  make(chan BroadcastMsg, 256),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.mu.Lock()
			h.clients[client.UserID] = append(h.clients[client.UserID], client)
			h.mu.Unlock()
			log.Printf("hub: client registed user=%s", client.UserID)

		case client := <-h.Unregister:
			h.mu.Lock()
			list := h.clients[client.UserID]
			updated := list[:0]
			for _, c := range list {
				if c != client {
					updated = append(updated, c)
				}
			}
			if len(updated) == 0 {
				delete(h.clients, client.UserID)
			} else {
				h.clients[client.UserID] = updated
			}
			close(client.Send)
			h.mu.Unlock()
			log.Printf("hub: client unregistered user=%s", client.UserID)

		case msg := <-h.Broadcast:
			data, err := json.Marshal(msg.Message)
			if err != nil {
				continue
			}
			h.mu.RLock()
			targets := h.resolveTargets(msg.ToUserID)
			h.mu.RUnlock()

			for _, c := range targets {
				select {
				case c.Send <- data:
				default:
					go func(cl *Client) { h.Unregister <- cl }(c)
				}
			}
		}
	}
}

func (h *Hub) resolveTargets(toUserID string) []*Client {
	if toUserID != "" {
		return h.clients[toUserID]
	}
	var all []*Client
	for _, list := range h.clients {
		all = append(all, list...)
	}
	return all
}

// ConnectedUsers a way to return the set of current connected userIDs
func (h *Hub) ConnectedUsers() []string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	ids := make([]string, 0, len(h.clients))
	for id := range h.clients {
		ids = append(ids, id)
	}
	return ids
}
