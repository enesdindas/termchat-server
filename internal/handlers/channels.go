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
	userID := auth.GetUserID(r)
	channels, err := models.ListChannelsVisibleToUser(h.DB, userID)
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
		IsPrivate   bool   `json:"is_private"`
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
	ch, err := models.CreateChannel(h.DB, body.Name, body.Description, userID, body.IsPrivate)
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
	userID := auth.GetUserID(r)
	if !requireChannelReadable(w, h.DB, id, userID) {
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
	if ch.IsPrivate {
		writeError(w, http.StatusForbidden, "FORBIDDEN", "private channel — ask the owner to add you")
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
	exists, err := models.ChannelExists(h.DB, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "database error")
		return
	}
	if !exists {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "channel not found")
		return
	}
	userID := auth.GetUserID(r)
	isMember, err := models.IsMember(h.DB, id, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "database error")
		return
	}
	if !isMember {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "membership not found")
		return
	}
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
	userID := auth.GetUserID(r)
	if !requireChannelReadable(w, h.DB, id, userID) {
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

func (h *ChannelHandler) AddMember(w http.ResponseWriter, r *http.Request) {
	id := parseID(chi.URLParam(r, "id"))
	if id == 0 {
		writeError(w, http.StatusBadRequest, "INVALID_PARAM", "invalid id")
		return
	}
	var body struct {
		UserID int64 `json:"user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.UserID == 0 {
		writeError(w, http.StatusBadRequest, "INVALID_BODY", "user_id required")
		return
	}
	ch, _ := models.GetChannel(h.DB, id)
	if ch == nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "channel not found")
		return
	}
	callerID := auth.GetUserID(r)
	if ch.OwnerID != callerID {
		writeError(w, http.StatusForbidden, "FORBIDDEN", "only the channel owner can add members")
		return
	}
	targetUser, err := models.GetUserByID(h.DB, body.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "database error")
		return
	}
	if targetUser == nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "user not found")
		return
	}
	if err := models.JoinChannel(h.DB, id, body.UserID); err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "database error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": map[string]string{"status": "added"}})
}

func (h *ChannelHandler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	id := parseID(chi.URLParam(r, "id"))
	if id == 0 {
		writeError(w, http.StatusBadRequest, "INVALID_PARAM", "invalid id")
		return
	}
	targetID := parseID(chi.URLParam(r, "userID"))
	if targetID == 0 {
		writeError(w, http.StatusBadRequest, "INVALID_PARAM", "invalid user id")
		return
	}
	ch, _ := models.GetChannel(h.DB, id)
	if ch == nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "channel not found")
		return
	}
	callerID := auth.GetUserID(r)
	if callerID != ch.OwnerID && callerID != targetID {
		writeError(w, http.StatusForbidden, "FORBIDDEN", "only the channel owner can remove other members")
		return
	}
	if targetID == ch.OwnerID {
		writeError(w, http.StatusForbidden, "FORBIDDEN", "cannot remove the channel owner")
		return
	}
	targetUser, err := models.GetUserByID(h.DB, targetID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "database error")
		return
	}
	if targetUser == nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "user not found")
		return
	}
	isMember, err := models.IsMember(h.DB, id, targetID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "database error")
		return
	}
	if !isMember {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "membership not found")
		return
	}
	if err := models.LeaveChannel(h.DB, id, targetID); err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "database error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": map[string]string{"status": "removed"}})
}

func parseID(s string) int64 {
	id, _ := strconv.ParseInt(s, 10, 64)
	return id
}
