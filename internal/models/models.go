// Package models provides the structure of the objects to be used in the system
package models

import "time"

type User struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
	CreatedAt   string `json:"created_at"`
}

type ListeningHistory struct {
	ID         string    `json:"id"`
	UserID     string    `json:"user_id"`
	TrackTitle string    `json:"track_title"`
	Artist     string    `json:"artist"`
	Album      string    `json:"album"`
	PlayedAt   time.Time `json:"played_at"`
	DurationMs *int      `json:"duration_ms,omitempty"`
}

type Reaction struct {
	ID         int64     `json:"id"`
	FromUserID string    `json:"from_user_id"`
	ToUserID   string    `json:"to_user_id"`
	Emoji      string    `json:"emoji"`
	TrackTitle *string   `json:"track_title,omitempty"`
	SentAt     time.Time `json:"sent_at"`
}

// WSMessage (WebSocket message) envelopes the content that comes over the websocket
type WSMessage struct {
	Event   string                 `json:"event"`
	Payload map[string]interface{} `json:"payload"`
}

// NowPlayingPayload Represents the outgoing now-going payload
type NowPlayingPayload struct {
	UserID       string    `json:"user_id"`
	TrackTitle   string    `json:"track_title"`
	Artist       string    `json:"artist"`
	Album        string    `json:"album"`
	PositionMs   int       `json:"position_ms"`
	IsPlaying    bool      `json:"is_playing"`
	TimeStampUTC time.Time `json:"timestamp_utc"`
}
