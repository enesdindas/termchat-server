package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/ns/termchat/server/internal/auth"
	"github.com/ns/termchat/server/internal/models"
)

type DMHandler struct {
	DB *sql.DB
}

func (h *DMHandler) GetHistory(w http.ResponseWriter, r *http.Request) {
	partnerID := parseID(chi.URLParam(r, "user_id"))
	if partnerID == 0 {
		writeError(w, http.StatusBadRequest, "INVALID_PARAM", "invalid user_id")
		return
	}

	currentUserID := auth.GetUserID(r)
	beforeID, _ := strconv.ParseInt(r.URL.Query().Get("before"), 10, 64)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	dms, err := models.GetDMHistory(h.DB, currentUserID, partnerID, beforeID, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL", "database error")
		return
	}
	if dms == nil {
		dms = []models.DirectMessage{}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": dms})
}
