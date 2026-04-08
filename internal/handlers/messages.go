package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/ns/termchat/server/internal/auth"
	"github.com/ns/termchat/server/internal/models"
)

type MessageHandler struct {
	DB *sql.DB
}

func (h *MessageHandler) GetChannelMessages(w http.ResponseWriter, r *http.Request) {
	channelID := parseID(chi.URLParam(r, "id"))
	if channelID == 0 {
		writeError(w, http.StatusBadRequest, "INVALID_PARAM", "invalid id")
		return
	}
	userID := auth.GetUserID(r)
	if !requireChannelReadable(w, h.DB, channelID, userID) {
		return
	}

	beforeID, _ := strconv.ParseInt(r.URL.Query().Get("before"), 10, 64)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	msgs, err := models.GetChannelMessages(h.DB, channelID, beforeID, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "database error")
		return
	}
	if msgs == nil {
		msgs = []models.Message{}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": msgs})
}

func (h *MessageHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := models.ListUsers(h.DB)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "database error")
		return
	}
	if users == nil {
		users = []models.User{}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": users})
}

func (h *MessageHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	id := parseID(chi.URLParam(r, "id"))
	if id == 0 {
		writeError(w, http.StatusBadRequest, "INVALID_PARAM", "invalid id")
		return
	}
	user, err := models.GetUserByID(h.DB, id)
	if err != nil || user == nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "user not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": user})
}
