package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/ns/termchat/server/internal/models"
)

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]interface{}{
		"error": map[string]string{"code": code, "message": message},
	})
}

func requireChannelReadable(w http.ResponseWriter, db *sql.DB, channelID, userID int64) bool {
	canRead, exists, err := models.CanReadChannel(db, channelID, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "database error")
		return false
	}
	if !exists {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "channel not found")
		return false
	}
	if !canRead {
		writeError(w, http.StatusForbidden, "FORBIDDEN", "not a channel member")
		return false
	}
	return true
}
