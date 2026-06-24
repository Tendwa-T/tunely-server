// Package main sets up router, CORS and server
package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	dbpkg "github.com/Tendwa-T/tunely-server/internal/db"
	"github.com/Tendwa-T/tunely-server/internal/handlers"
	"github.com/Tendwa-T/tunely-server/internal/hub"
	"github.com/Tendwa-T/tunely-server/internal/thumbnail"

	"github.com/Tendwa-T/tunely-server/internal/auth"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	// Migrations
	db, err := dbpkg.Connect()
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer db.Close()
	schemaPath := filepath.Join("internal", "db", "schema.sql")
	if err := dbpkg.RunMigrations(db, schemaPath); err != nil {
		log.Printf("migration warning: %v", err)
	}

	// Websockets
	h := hub.New()
	go h.Run()

	authHandler := handlers.NewAuthHandler(db)
	userHandler := handlers.NewUserHandler(db)
	historyHandler := handlers.NewHistoryHandler(db)
	thumbHandler := handlers.NewThumbnailHandler(thumbnail.NewResolver(db))
	wsHandler := handlers.NewWSHandler(h, db)

	mux := http.NewServeMux()

	// routes
	mux.HandleFunc("POST /auth/register", authHandler.Register)
	mux.HandleFunc("POST /auth/login", authHandler.Login)

	protected := http.NewServeMux()
	protected.HandleFunc("GET /users/me", userHandler.Me)
	protected.HandleFunc("GET /history", historyHandler.GetMyHistory)
	protected.HandleFunc("GET /reactions", historyHandler.GetReactions)
	protected.HandleFunc("GET /thumbnail", thumbHandler.GetThumbnail)
	protected.HandleFunc("GET /ws", wsHandler.ServeHTTP)

	mux.Handle("/", auth.Middleware(protected))

	handler := corsMiddleware(mux)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("tunely-server listening on: %s", port)
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatal(err)
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
