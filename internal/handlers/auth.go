package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"github.com/ns/termchat/server/internal/auth"
	"github.com/ns/termchat/server/internal/models"
)

type AuthHandler struct {
	DB             *sql.DB
	JWTSecret      string
	JWTExpiryHours int
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_BODY", "invalid request body")
		return
	}
	body.Username = strings.TrimSpace(body.Username)
	if body.Username == "" || body.Password == "" {
		writeError(w, http.StatusBadRequest, "VALIDATION", "username and password required")
		return
	}
	if len(body.Username) > 32 {
		writeError(w, http.StatusBadRequest, "VALIDATION", "username too long")
		return
	}

	existing, err := models.GetUserByUsername(h.DB, body.Username)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "database error")
		return
	}
	if existing != nil {
		writeError(w, http.StatusConflict, "CONFLICT", "username already taken")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "failed to hash password")
		return
	}

	user, err := models.CreateUser(h.DB, body.Username, string(hash))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "failed to create user")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{"data": user})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_BODY", "invalid request body")
		return
	}

	user, err := models.GetUserByUsername(h.DB, body.Username)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "database error")
		return
	}
	if user == nil {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid credentials")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(body.Password)); err != nil {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid credentials")
		return
	}

	token, err := auth.GenerateToken(user.ID, h.JWTSecret, h.JWTExpiryHours)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "failed to generate token")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"data": map[string]interface{}{
			"token": token,
			"user":  user,
		},
	})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID := auth.GetUserID(r)
	user, err := models.GetUserByID(h.DB, userID)
	if err != nil || user == nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "user not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": user})
}
