package handlers

import (
	"net/http"

	"github.com/Tendwa-T/tunely-server/internal/thumbnail"
)

type ThumbnailHandler struct {
	resolver *thumbnail.Resolver
}

func NewThumbnailHandler(r *thumbnail.Resolver) *ThumbnailHandler {
	return &ThumbnailHandler{resolver: r}
}

func (h *ThumbnailHandler) GetThumbnail(w http.ResponseWriter, r *http.Request) {
	artist := r.URL.Query().Get("artist")
	album := r.URL.Query().Get("album")

	if artist == "" || album == "" {
		http.Error(w, "artist and album required", http.StatusBadRequest)
		return
	}

	artURL, err := h.resolver.Resolve(artist, album)
	if err != nil || artURL == "" {
		writeJSON(w, http.StatusOK, map[string]interface{}{"url": nil})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"url": artURL})
}
