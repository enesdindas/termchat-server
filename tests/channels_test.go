package tests

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ns/termchat/server/internal/models"
)

func TestChannel_CreateAndList(t *testing.T) {
	srv, _ := newTestServer(t)
	token := registerAndLogin(t, srv, "alice", "pass")

	// Create channel
	resp := postJSON(t, srv, "/api/channels", map[string]string{
		"name":        "general",
		"description": "General chat",
	}, token)
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var ar apiResponse
	decodeBody(t, resp, &ar)
	var ch models.Channel
	require.NoError(t, json.Unmarshal(ar.Data, &ch))
	assert.Equal(t, "general", ch.Name)

	// List channels
	listResp := getJSON(t, srv, "/api/channels", token)
	assert.Equal(t, http.StatusOK, listResp.StatusCode)
}

func TestChannel_DuplicateName(t *testing.T) {
	srv, _ := newTestServer(t)
	token := registerAndLogin(t, srv, "alice", "pass")

	body := map[string]string{"name": "unique-channel"}
	postJSON(t, srv, "/api/channels", body, token)
	resp := postJSON(t, srv, "/api/channels", body, token)
	assert.Equal(t, http.StatusConflict, resp.StatusCode)
}

func TestChannel_JoinAndLeave(t *testing.T) {
	srv, _ := newTestServer(t)
	aliceToken := registerAndLogin(t, srv, "alice", "pass")
	bobToken := registerAndLogin(t, srv, "bob", "pass")

	// Alice creates channel (auto-joins)
	resp := postJSON(t, srv, "/api/channels", map[string]string{"name": "test-ch"}, aliceToken)
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	var ar apiResponse
	decodeBody(t, resp, &ar)
	var ch models.Channel
	require.NoError(t, json.Unmarshal(ar.Data, &ch))

	// Bob joins
	joinResp := postJSON(t, srv, "/api/channels/"+idStr(ch.ID)+"/join", nil, bobToken)
	assert.Equal(t, http.StatusOK, joinResp.StatusCode)
	joinResp.Body.Close()

	// Check members
	membersResp := getJSON(t, srv, "/api/channels/"+idStr(ch.ID)+"/members", aliceToken)
	assert.Equal(t, http.StatusOK, membersResp.StatusCode)
	var membersAR apiResponse
	decodeBody(t, membersResp, &membersAR)
	var members []models.ChannelMember
	require.NoError(t, json.Unmarshal(membersAR.Data, &members))
	assert.Len(t, members, 2)

	// Bob leaves
	leaveResp := postJSON(t, srv, "/api/channels/"+idStr(ch.ID)+"/leave", nil, bobToken)
	assert.Equal(t, http.StatusOK, leaveResp.StatusCode)
	leaveResp.Body.Close()

	// Members should be 1 again
	membersResp2 := getJSON(t, srv, "/api/channels/"+idStr(ch.ID)+"/members", aliceToken)
	var membersAR2 apiResponse
	decodeBody(t, membersResp2, &membersAR2)
	var members2 []models.ChannelMember
	require.NoError(t, json.Unmarshal(membersAR2.Data, &members2))
	assert.Len(t, members2, 1)
}

func TestChannel_GetNotFound(t *testing.T) {
	srv, _ := newTestServer(t)
	token := registerAndLogin(t, srv, "alice", "pass")

	resp := getJSON(t, srv, "/api/channels/9999", token)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	resp.Body.Close()
}

func idStr(id int64) string {
	return strconv.FormatInt(id, 10)
}
