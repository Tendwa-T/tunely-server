package handlers

import (
	"database/sql"
	"net/http"

	"github.com/Tendwa-T/tunely-server/internal/auth"
	"github.com/Tendwa-T/tunely-server/internal/models"
)

type UserHandler struct {
	db *sql.DB
}

func NewUserHandler(db *sql.DB) *UserHandler {
	return &UserHandler{db: db}
}

func (h *UserHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFrom(r)
	var u models.User
	err := h.db.QueryRow(
		`SELECT id, email, display_name, created_at FROM users where id = $1`,
		claims.UserID,
	).Scan(&u.ID, &u.Email, &u.DisplayName, &u.CreatedAt)
	if err == sql.ErrNoRows {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, u)
}
