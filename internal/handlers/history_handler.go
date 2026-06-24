package handlers

import (
	"database/sql"
	"net/http"

	"github.com/Tendwa-T/tunely-server/internal/auth"
	"github.com/Tendwa-T/tunely-server/internal/models"
)

type HistoryHandler struct {
	db *sql.DB
}

func NewHistoryHandler(db *sql.DB) *HistoryHandler {
	return &HistoryHandler{db: db}
}

func (h *HistoryHandler) GetMyHistory(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFrom(r)
	rows, err := h.db.Query(
		`SELECT id, user_id, track_title, artist, album, played_at, duration_ms
		 FROM listerning_history, where user_id = $1
		 ORDER BY played_at DESC LIMIT 100`,
		claims.UserID,
	)
	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	history := make([]models.ListeningHistory, 0)
	for rows.Next() {
		var h models.ListeningHistory
		if err := rows.Scan(
			&h.ID,
			&h.UserID,
			&h.TrackTitle,
			&h, h.Artist,
			&h.Album,
			&h.PlayedAt,
			&h.DurationMs,
		); err != nil {
			continue
		}
		history = append(history, h)
	}
	writeJSON(w, http.StatusOK, history)
}

func (h *HistoryHandler) GetReactions(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFrom(r)
	rows, err := h.db.Query(
		`
		SELECT id, from_user_id, to_user_id, emoji, track_title, sent_at
		FROM reactions
		WHERE to_user_id = $1
		ORDER BY sent_at DESC
		LIMIT 50
		`,
		claims.UserID,
	)
	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	reactions := make([]models.Reaction, 0)
	for rows.Next() {
		var rx models.Reaction
		if err := rows.Scan(
			&rx.ID,
			&rx.FromUserID,
			&rx.ToUserID,
			&rx.Emoji,
			&rx.TrackTitle,
			&rx.SentAt,
		); err != nil {
			continue
		}
		reactions = append(reactions, rx)
	}
	writeJSON(w, http.StatusOK, reactions)
}
