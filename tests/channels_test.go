package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ns/termchat/server/internal/models"
)

func userIDFromToken(t *testing.T, srv *httptest.Server, token string) int64 {
	t.Helper()
	resp := getJSON(t, srv, "/api/me", token)
	var ar apiResponse
	decodeBody(t, resp, &ar)
	var u models.User
	require.NoError(t, json.Unmarshal(ar.Data, &u))
	return u.ID
}

func deleteJSON(t *testing.T, srv *httptest.Server, path, token string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodDelete, srv.URL+path, nil)
	require.NoError(t, err)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return resp
}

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

func TestChannel_PrivateRejectsSelfJoin(t *testing.T) {
	srv, _ := newTestServer(t)
	aliceToken := registerAndLogin(t, srv, "alice", "pass")
	bobToken := registerAndLogin(t, srv, "bob", "pass")

	// Alice creates a private channel
	resp := postJSON(t, srv, "/api/channels", map[string]interface{}{
		"name":       "secret",
		"is_private": true,
	}, aliceToken)
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	var ar apiResponse
	decodeBody(t, resp, &ar)
	var ch models.Channel
	require.NoError(t, json.Unmarshal(ar.Data, &ch))
	assert.True(t, ch.IsPrivate)

	// Bob tries to self-join → 403
	joinResp := postJSON(t, srv, "/api/channels/"+idStr(ch.ID)+"/join", nil, bobToken)
	assert.Equal(t, http.StatusForbidden, joinResp.StatusCode)
	joinResp.Body.Close()
}

func TestChannel_OwnerAddsMember(t *testing.T) {
	srv, _ := newTestServer(t)
	aliceToken := registerAndLogin(t, srv, "alice", "pass")
	bobToken := registerAndLogin(t, srv, "bob", "pass")
	bobID := userIDFromToken(t, srv, bobToken)

	// Alice creates private channel
	resp := postJSON(t, srv, "/api/channels", map[string]interface{}{
		"name":       "team",
		"is_private": true,
	}, aliceToken)
	var ar apiResponse
	decodeBody(t, resp, &ar)
	var ch models.Channel
	require.NoError(t, json.Unmarshal(ar.Data, &ch))

	// Non-owner add → 403
	bobAdd := postJSON(t, srv, "/api/channels/"+idStr(ch.ID)+"/members",
		map[string]interface{}{"user_id": bobID}, bobToken)
	assert.Equal(t, http.StatusForbidden, bobAdd.StatusCode)
	bobAdd.Body.Close()

	// Owner adds Bob → 200
	addResp := postJSON(t, srv, "/api/channels/"+idStr(ch.ID)+"/members",
		map[string]interface{}{"user_id": bobID}, aliceToken)
	assert.Equal(t, http.StatusOK, addResp.StatusCode)
	addResp.Body.Close()

	// Members list now contains 2
	mResp := getJSON(t, srv, "/api/channels/"+idStr(ch.ID)+"/members", aliceToken)
	var mAR apiResponse
	decodeBody(t, mResp, &mAR)
	var members []models.ChannelMember
	require.NoError(t, json.Unmarshal(mAR.Data, &members))
	assert.Len(t, members, 2)
}

func TestChannel_OwnerRemovesMember(t *testing.T) {
	srv, _ := newTestServer(t)
	aliceToken := registerAndLogin(t, srv, "alice", "pass")
	bobToken := registerAndLogin(t, srv, "bob", "pass")
	bobID := userIDFromToken(t, srv, bobToken)
	aliceID := userIDFromToken(t, srv, aliceToken)

	// Alice creates public channel, Bob joins
	resp := postJSON(t, srv, "/api/channels", map[string]string{"name": "lounge"}, aliceToken)
	var ar apiResponse
	decodeBody(t, resp, &ar)
	var ch models.Channel
	require.NoError(t, json.Unmarshal(ar.Data, &ch))
	postJSON(t, srv, "/api/channels/"+idStr(ch.ID)+"/join", nil, bobToken).Body.Close()

	// Bob cannot remove Alice
	bobRm := deleteJSON(t, srv, "/api/channels/"+idStr(ch.ID)+"/members/"+idStr(aliceID), bobToken)
	assert.Equal(t, http.StatusForbidden, bobRm.StatusCode)
	bobRm.Body.Close()

	// Alice cannot remove herself (owner)
	selfRm := deleteJSON(t, srv, "/api/channels/"+idStr(ch.ID)+"/members/"+idStr(aliceID), aliceToken)
	assert.Equal(t, http.StatusForbidden, selfRm.StatusCode)
	selfRm.Body.Close()

	// Alice removes Bob → 200
	rmResp := deleteJSON(t, srv, "/api/channels/"+idStr(ch.ID)+"/members/"+idStr(bobID), aliceToken)
	assert.Equal(t, http.StatusOK, rmResp.StatusCode)
	rmResp.Body.Close()

	// Bob can remove himself from a channel he's in (re-join then self-remove)
	postJSON(t, srv, "/api/channels/"+idStr(ch.ID)+"/join", nil, bobToken).Body.Close()
	selfBob := deleteJSON(t, srv, "/api/channels/"+idStr(ch.ID)+"/members/"+idStr(bobID), bobToken)
	assert.Equal(t, http.StatusOK, selfBob.StatusCode)
	selfBob.Body.Close()
}

func TestChannel_PublicAllowsSelfJoin(t *testing.T) {
	srv, _ := newTestServer(t)
	aliceToken := registerAndLogin(t, srv, "alice", "pass")
	bobToken := registerAndLogin(t, srv, "bob", "pass")

	resp := postJSON(t, srv, "/api/channels", map[string]interface{}{
		"name":       "open",
		"is_private": false,
	}, aliceToken)
	var ar apiResponse
	decodeBody(t, resp, &ar)
	var ch models.Channel
	require.NoError(t, json.Unmarshal(ar.Data, &ch))
	assert.False(t, ch.IsPrivate)

	join := postJSON(t, srv, "/api/channels/"+idStr(ch.ID)+"/join", nil, bobToken)
	assert.Equal(t, http.StatusOK, join.StatusCode)
	join.Body.Close()
}

func TestChannel_PrivateVisibilityAndAccessControl(t *testing.T) {
	srv, _ := newTestServer(t)
	aliceToken := registerAndLogin(t, srv, "alice", "pass")
	bobToken := registerAndLogin(t, srv, "bob", "pass")

	resp := postJSON(t, srv, "/api/channels", map[string]interface{}{
		"name":       "staff-only",
		"is_private": true,
	}, aliceToken)
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	var ar apiResponse
	decodeBody(t, resp, &ar)
	var ch models.Channel
	require.NoError(t, json.Unmarshal(ar.Data, &ch))

	// Non-member cannot fetch private channel directly.
	getResp := getJSON(t, srv, "/api/channels/"+idStr(ch.ID), bobToken)
	assert.Equal(t, http.StatusForbidden, getResp.StatusCode)
	getResp.Body.Close()

	// Non-member cannot list members.
	membersResp := getJSON(t, srv, "/api/channels/"+idStr(ch.ID)+"/members", bobToken)
	assert.Equal(t, http.StatusForbidden, membersResp.StatusCode)
	membersResp.Body.Close()

	// Non-member does not see it in channel list.
	listResp := getJSON(t, srv, "/api/channels", bobToken)
	require.Equal(t, http.StatusOK, listResp.StatusCode)
	var listAR apiResponse
	decodeBody(t, listResp, &listAR)
	var channels []models.Channel
	require.NoError(t, json.Unmarshal(listAR.Data, &channels))
	for _, c := range channels {
		assert.NotEqual(t, ch.ID, c.ID)
	}
}

func TestChannel_AddMemberRequiresExistingUser(t *testing.T) {
	srv, _ := newTestServer(t)
	aliceToken := registerAndLogin(t, srv, "alice", "pass")

	resp := postJSON(t, srv, "/api/channels", map[string]interface{}{
		"name":       "team-private",
		"is_private": true,
	}, aliceToken)
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	var ar apiResponse
	decodeBody(t, resp, &ar)
	var ch models.Channel
	require.NoError(t, json.Unmarshal(ar.Data, &ch))

	addResp := postJSON(t, srv, "/api/channels/"+idStr(ch.ID)+"/members",
		map[string]interface{}{"user_id": 999999}, aliceToken)
	assert.Equal(t, http.StatusNotFound, addResp.StatusCode)
	addResp.Body.Close()
}

func TestChannel_LeaveAndRemoveNotFoundSemantics(t *testing.T) {
	srv, _ := newTestServer(t)
	aliceToken := registerAndLogin(t, srv, "alice", "pass")
	bobToken := registerAndLogin(t, srv, "bob", "pass")

	leaveMissing := postJSON(t, srv, "/api/channels/999999/leave", nil, aliceToken)
	assert.Equal(t, http.StatusNotFound, leaveMissing.StatusCode)
	leaveMissing.Body.Close()

	removeMissing := deleteJSON(t, srv, "/api/channels/999999/members/1", aliceToken)
	assert.Equal(t, http.StatusNotFound, removeMissing.StatusCode)
	removeMissing.Body.Close()

	// Create a real channel and ensure removing a non-member returns 404.
	createResp := postJSON(t, srv, "/api/channels", map[string]interface{}{
		"name":       "real-room",
		"is_private": false,
	}, aliceToken)
	require.Equal(t, http.StatusCreated, createResp.StatusCode)
	var createAR apiResponse
	decodeBody(t, createResp, &createAR)
	var ch models.Channel
	require.NoError(t, json.Unmarshal(createAR.Data, &ch))

	bobID := userIDFromToken(t, srv, bobToken)
	removeNonMember := deleteJSON(t, srv, "/api/channels/"+idStr(ch.ID)+"/members/"+idStr(bobID), aliceToken)
	assert.Equal(t, http.StatusNotFound, removeNonMember.StatusCode)
	removeNonMember.Body.Close()
}
