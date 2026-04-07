package tests

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRegister_Success(t *testing.T) {
	srv, _ := newTestServer(t)

	resp := postJSON(t, srv, "/auth/register", map[string]string{
		"username": "alice",
		"password": "secret123",
	}, "")
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var ar apiResponse
	decodeBody(t, resp, &ar)
	assert.Nil(t, ar.Error)
}

func TestRegister_DuplicateUsername(t *testing.T) {
	srv, _ := newTestServer(t)

	body := map[string]string{"username": "bob", "password": "pass"}
	postJSON(t, srv, "/auth/register", body, "")
	resp := postJSON(t, srv, "/auth/register", body, "")
	assert.Equal(t, http.StatusConflict, resp.StatusCode)
}

func TestRegister_MissingFields(t *testing.T) {
	srv, _ := newTestServer(t)

	resp := postJSON(t, srv, "/auth/register", map[string]string{"username": ""}, "")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestLogin_Success(t *testing.T) {
	srv, _ := newTestServer(t)

	postJSON(t, srv, "/auth/register", map[string]string{"username": "alice", "password": "secret"}, "")
	resp := postJSON(t, srv, "/auth/login", map[string]string{"username": "alice", "password": "secret"}, "")
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var ar apiResponse
	decodeBody(t, resp, &ar)
	assert.Nil(t, ar.Error)
	assert.NotEmpty(t, ar.Data)
}

func TestLogin_WrongPassword(t *testing.T) {
	srv, _ := newTestServer(t)

	postJSON(t, srv, "/auth/register", map[string]string{"username": "alice", "password": "correct"}, "")
	resp := postJSON(t, srv, "/auth/login", map[string]string{"username": "alice", "password": "wrong"}, "")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestLogin_UnknownUser(t *testing.T) {
	srv, _ := newTestServer(t)

	resp := postJSON(t, srv, "/auth/login", map[string]string{"username": "nobody", "password": "pass"}, "")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestMe_Authenticated(t *testing.T) {
	srv, _ := newTestServer(t)
	token := registerAndLogin(t, srv, "alice", "pass")

	resp := getJSON(t, srv, "/api/me", token)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestMe_NoToken(t *testing.T) {
	srv, _ := newTestServer(t)

	resp := getJSON(t, srv, "/api/me", "")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}
