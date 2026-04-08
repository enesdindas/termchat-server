package tests

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ns/termchat/server/internal/models"
)

func TestMessages_GetEmpty(t *testing.T) {
	srv, _ := newTestServer(t)
	token := registerAndLogin(t, srv, "alice", "pass")

	resp := postJSON(t, srv, "/api/channels", map[string]string{"name": "mychan"}, token)
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	var ar apiResponse
	decodeBody(t, resp, &ar)
	var ch models.Channel
	require.NoError(t, json.Unmarshal(ar.Data, &ch))

	listResp := getJSON(t, srv, "/api/channels/"+idStr(ch.ID)+"/messages", token)
	assert.Equal(t, http.StatusOK, listResp.StatusCode)
	var listAR apiResponse
	decodeBody(t, listResp, &listAR)
	var msgs []models.Message
	require.NoError(t, json.Unmarshal(listAR.Data, &msgs))
	assert.Empty(t, msgs)
}

func TestDM_GetHistory(t *testing.T) {
	srv, _ := newTestServer(t)
	aliceToken := registerAndLogin(t, srv, "alice", "pass")
	bobToken := registerAndLogin(t, srv, "bob", "pass")
	_ = bobToken

	// Get alice's user ID
	meResp := getJSON(t, srv, "/api/me", aliceToken)
	var meAR apiResponse
	decodeBody(t, meResp, &meAR)
	var alice models.User
	require.NoError(t, json.Unmarshal(meAR.Data, &alice))

	// Get bob's user ID
	meResp2 := getJSON(t, srv, "/api/me", bobToken)
	var meAR2 apiResponse
	decodeBody(t, meResp2, &meAR2)
	var bob models.User
	require.NoError(t, json.Unmarshal(meAR2.Data, &bob))

	// Get DM history (empty)
	dmResp := getJSON(t, srv, "/api/dm/"+idStr(bob.ID), aliceToken)
	assert.Equal(t, http.StatusOK, dmResp.StatusCode)
	var dmAR apiResponse
	decodeBody(t, dmResp, &dmAR)
	var dms []models.DirectMessage
	require.NoError(t, json.Unmarshal(dmAR.Data, &dms))
	assert.Empty(t, dms)
}

func TestListUsers(t *testing.T) {
	srv, _ := newTestServer(t)
	token := registerAndLogin(t, srv, "alice", "pass")
	registerAndLogin(t, srv, "bob", "pass")

	resp := getJSON(t, srv, "/api/users", token)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	var ar apiResponse
	decodeBody(t, resp, &ar)
	var users []models.User
	require.NoError(t, json.Unmarshal(ar.Data, &users))
	assert.Len(t, users, 2)
}

func TestMessages_PrivateChannelRequiresMembership(t *testing.T) {
	srv, _ := newTestServer(t)
	aliceToken := registerAndLogin(t, srv, "alice", "pass")
	bobToken := registerAndLogin(t, srv, "bob", "pass")

	createResp := postJSON(t, srv, "/api/channels", map[string]interface{}{
		"name":       "sec-msg",
		"is_private": true,
	}, aliceToken)
	require.Equal(t, http.StatusCreated, createResp.StatusCode)
	var ar apiResponse
	decodeBody(t, createResp, &ar)
	var ch models.Channel
	require.NoError(t, json.Unmarshal(ar.Data, &ch))

	msgResp := getJSON(t, srv, "/api/channels/"+idStr(ch.ID)+"/messages", bobToken)
	assert.Equal(t, http.StatusForbidden, msgResp.StatusCode)
	msgResp.Body.Close()

	// Owner/member can read.
	okResp := getJSON(t, srv, "/api/channels/"+idStr(ch.ID)+"/messages", aliceToken)
	assert.Equal(t, http.StatusOK, okResp.StatusCode)
	okResp.Body.Close()
}
