package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/ns/termchat/server/internal/config"
	"github.com/ns/termchat/server/internal/db"
	"github.com/ns/termchat/server/internal/hub"
	"github.com/ns/termchat/server/internal/router"
)

func main() {
	cfg := config.Load()

	database, err := db.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer database.Close()

	if err := db.Migrate(database); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	h := hub.New(database, cfg.JWTSecret)
	go h.Run()

	r := router.New(database, h, cfg.JWTSecret, cfg.JWTExpiryHours)

	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("termchat server listening on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
