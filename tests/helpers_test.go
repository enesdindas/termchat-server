package tests

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/require"

	"github.com/ns/termchat/server/internal/db"
	"github.com/ns/termchat/server/internal/hub"
	"github.com/ns/termchat/server/internal/router"
)

const testJWTSecret = "test-secret"
const testJWTExpiry = 1

func newTestServer(t *testing.T) (*httptest.Server, *sql.DB) {
	t.Helper()
	database, err := db.Open(":memory:")
	require.NoError(t, err)
	require.NoError(t, db.Migrate(database))

	h := hub.New(database, testJWTSecret)
	go h.Run()

	r := router.New(database, h, testJWTSecret, testJWTExpiry)
	srv := httptest.NewServer(r)
	t.Cleanup(func() {
		srv.Close()
		database.Close()
	})
	return srv, database
}

func postJSON(t *testing.T, srv *httptest.Server, path string, body interface{}, token string) *http.Response {
	t.Helper()
	data, err := json.Marshal(body)
	require.NoError(t, err)

	req, err := http.NewRequest(http.MethodPost, srv.URL+path, bytes.NewReader(data))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return resp
}

func getJSON(t *testing.T, srv *httptest.Server, path string, token string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, srv.URL+path, nil)
	require.NoError(t, err)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return resp
}

func decodeBody(t *testing.T, resp *http.Response, v interface{}) {
	t.Helper()
	defer resp.Body.Close()
	require.NoError(t, json.NewDecoder(resp.Body).Decode(v))
}

type apiResponse struct {
	Data  json.RawMessage `json:"data"`
	Error *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func registerAndLogin(t *testing.T, srv *httptest.Server, username, password string) string {
	t.Helper()
	postJSON(t, srv, "/auth/register", map[string]string{"username": username, "password": password}, "")
	resp := postJSON(t, srv, "/auth/login", map[string]string{"username": username, "password": password}, "")
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var ar apiResponse
	decodeBody(t, resp, &ar)

	var loginData struct {
		Token string `json:"token"`
	}
	require.NoError(t, json.Unmarshal(ar.Data, &loginData))
	return loginData.Token
}
