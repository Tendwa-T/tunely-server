package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/Tendwa-T/tunely-server/internal/auth"
	"github.com/Tendwa-T/tunely-server/internal/hub"
	"github.com/Tendwa-T/tunely-server/internal/models"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true }, // Need to make a check to determine what assertains a block
}

type WSHandler struct {
	hub *hub.Hub
	db  *sql.DB
}

func NewWSHandler(h *hub.Hub, db *sql.DB) *WSHandler {
	return &WSHandler{hub: h, db: db}
}

func (wh *WSHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFrom(r)
	if claims == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("ws upgrade error: %v", err)
		return
	}

	client := &hub.Client{
		UserID: claims.UserID,
		Conn:   conn,
		Send:   make(chan []byte, 64),
	}
	wh.hub.Register <- client

	// Write pump - Send queued messages to the client.
	// Look into move this to a message queue
	go func() {
		defer func() {
			conn.Close()
		}()
		for msg := range client.Send {
			conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		}
	}()

	// Read pump - Receive from client
	defer func() {
		wh.hub.Unregister <- client
	}()

	conn.SetReadLimit(4096)
	conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, msgBytes, err := conn.ReadMessage()
		if err != nil {
			break
		}

		var envelop models.WSMessage
		if err := json.Unmarshal(msgBytes, &envelop); err != nil {
			continue
		}

		switch envelop.Event {
		case "ping":
			conn.SetReadDeadline(time.Now().Add(60 * time.Second))
			client.Send <- mustMarshal(models.WSMessage{Event: "pong", Payload: make(map[string]interface{})})

		case "now_playing":
			wh.handleNowPlaying(client, envelop.Payload)

		case "reaction":
			wh.handleReaction(client, envelop.Payload)
		}
	}
}

func (wh *WSHandler) handleNowPlaying(sender *hub.Client, payload map[string]interface{}) {
	// user Id stuff
	payload["user_id"] = sender.UserID

	// Write to db
	go wh.logHistory(sender.UserID, payload)

	// This will go to all users (Just me and Nani)
	connectedUsers := wh.hub.ConnectedUsers()
	for _, uid := range connectedUsers {
		if uid != sender.UserID {
			wh.hub.Broadcast <- hub.BroadcastMsg{
				ToUserID: uid,
				Message:  models.WSMessage{Event: "now_playing", Payload: payload},
			}
		}
	}
}

func (wh *WSHandler) handleReaction(sender *hub.Client, payload map[string]interface{}) {
	payload["from_user_id"] = sender.UserID
	payload["sent_at"] = time.Now().UTC().Format(time.RFC3339)

	// Store reaction in DB
	go func() {
		emoji, _ := payload["emoji"].(string)
		trackTitle, _ := payload["track_title"].(string)
		wh.db.Exec(
			`INSERT INTO reactions (
				from_user_id,
				to_user_id,
				emoji,
				track_title
			)
			SELECT $1, id, $2, $3 FROM users where id != $1 LIMIT 1`,
			sender.UserID, emoji, trackTitle,
		)
	}()

	connectedUsers := wh.hub.ConnectedUsers()
	for _, uid := range connectedUsers {
		if uid != sender.UserID {
			wh.hub.Broadcast <- hub.BroadcastMsg{
				ToUserID: uid,
				Message:  models.WSMessage{Event: "reaction", Payload: payload},
			}
		}
	}
}

func (wh *WSHandler) logHistory(userId string, payload map[string]interface{}) {
	title, _ := payload["track_title"].(string)
	artist, _ := payload["artist"].(string)
	album, _ := payload["album"].(string)
	_, _ = wh.db.Exec(
		`INSERT INTO listening_history (user_id, track_title, artist, album)
		VALUES ($1, $2, $3, $4)`,
		userId, title, artist, album,
	)
}

func mustMarshal(v interface{}) []byte {
	b, _ := json.Marshal(v)
	return b
}
