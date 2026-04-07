package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/ns/termchat/server/internal/auth"
	"github.com/ns/termchat/server/internal/models"
)

type ChannelHandler struct {
	DB *sql.DB
}

func (h *ChannelHandler) List(w http.ResponseWriter, r *http.Request) {
	channels, err := models.ListChannels(h.DB)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "database error")
		return
	}
	if channels == nil {
		channels = []models.Channel{}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": channels})
}

func (h *ChannelHandler) Create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_BODY", "invalid request body")
		return
	}
	body.Name = strings.TrimSpace(body.Name)
	if body.Name == "" {
		writeError(w, http.StatusBadRequest, "VALIDATION", "name required")
		return
	}

	userID := auth.GetUserID(r)
	ch, err := models.CreateChannel(h.DB, body.Name, body.Description, userID)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			writeError(w, http.StatusConflict, "CONFLICT", "channel name already taken")
			return
		}
		writeError(w, http.StatusInternalServerError, "INTERNAL", "database error")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]interface{}{"data": ch})
}

func (h *ChannelHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := parseID(chi.URLParam(r, "id"))
	if id == 0 {
		writeError(w, http.StatusBadRequest, "INVALID_PARAM", "invalid id")
		return
	}
	ch, err := models.GetChannel(h.DB, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "database error")
		return
	}
	if ch == nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "channel not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": ch})
}

func (h *ChannelHandler) Join(w http.ResponseWriter, r *http.Request) {
	id := parseID(chi.URLParam(r, "id"))
	if id == 0 {
		writeError(w, http.StatusBadRequest, "INVALID_PARAM", "invalid id")
		return
	}
	ch, _ := models.GetChannel(h.DB, id)
	if ch == nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "channel not found")
		return
	}
	userID := auth.GetUserID(r)
	if err := models.JoinChannel(h.DB, id, userID); err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "database error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": map[string]string{"status": "joined"}})
}

func (h *ChannelHandler) Leave(w http.ResponseWriter, r *http.Request) {
	id := parseID(chi.URLParam(r, "id"))
	if id == 0 {
		writeError(w, http.StatusBadRequest, "INVALID_PARAM", "invalid id")
		return
	}
	userID := auth.GetUserID(r)
	if err := models.LeaveChannel(h.DB, id, userID); err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "database error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": map[string]string{"status": "left"}})
}

func (h *ChannelHandler) Members(w http.ResponseWriter, r *http.Request) {
	id := parseID(chi.URLParam(r, "id"))
	if id == 0 {
		writeError(w, http.StatusBadRequest, "INVALID_PARAM", "invalid id")
		return
	}
	members, err := models.ListMembers(h.DB, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "database error")
		return
	}
	if members == nil {
		members = []models.ChannelMember{}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": members})
}

func parseID(s string) int64 {
	id, _ := strconv.ParseInt(s, 10, 64)
	return id
}
