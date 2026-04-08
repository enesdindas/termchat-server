package router

import (
	"database/sql"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/ns/termchat/server/internal/auth"
	"github.com/ns/termchat/server/internal/handlers"
	"github.com/ns/termchat/server/internal/hub"
)

func New(db *sql.DB, h *hub.Hub, jwtSecret string, jwtExpiryHours int) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: false,
	}))

	authH := &handlers.AuthHandler{DB: db, JWTSecret: jwtSecret, JWTExpiryHours: jwtExpiryHours}
	channelH := &handlers.ChannelHandler{DB: db}
	msgH := &handlers.MessageHandler{DB: db}
	dmH := &handlers.DMHandler{DB: db}

	// Health check (used by Render and load balancers)
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	// Auth endpoints (no JWT required)
	r.Post("/auth/register", authH.Register)
	r.Post("/auth/login", authH.Login)

	// WebSocket endpoint (JWT via query param)
	r.Get("/ws", h.ServeWS)

	// Protected API
	r.Group(func(r chi.Router) {
		r.Use(auth.RequireAuth(jwtSecret))

		r.Get("/api/me", authH.Me)
		r.Get("/api/users", msgH.ListUsers)
		r.Get("/api/users/{id}", msgH.GetUser)

		r.Get("/api/channels", channelH.List)
		r.Post("/api/channels", channelH.Create)
		r.Get("/api/channels/{id}", channelH.Get)
		r.Post("/api/channels/{id}/join", channelH.Join)
		r.Post("/api/channels/{id}/leave", channelH.Leave)
		r.Get("/api/channels/{id}/members", channelH.Members)
		r.Post("/api/channels/{id}/members", channelH.AddMember)
		r.Delete("/api/channels/{id}/members/{userID}", channelH.RemoveMember)
		r.Get("/api/channels/{id}/messages", msgH.GetChannelMessages)

		r.Get("/api/dm/{user_id}", dmH.GetHistory)
	})

	return r
}
