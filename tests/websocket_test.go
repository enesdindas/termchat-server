package tests

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"nhooyr.io/websocket"
	"nhooyr.io/websocket/wsjson"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ns/termchat/server/internal/models"
)

type wsEnvelope struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

func dialWS(t *testing.T, srvURL, token string) *websocket.Conn {
	t.Helper()
	wsURL := "ws" + strings.TrimPrefix(srvURL, "http") + "/ws?token=" + token
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, wsURL, nil)
	require.NoError(t, err)
	t.Cleanup(func() {
		conn.Close(websocket.StatusNormalClosure, "")
	})
	return conn
}

func wsWriteJSON(t *testing.T, conn *websocket.Conn, body interface{}) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	require.NoError(t, wsjson.Write(ctx, conn, body))
}

func wsReadEnvelope(t *testing.T, conn *websocket.Conn) wsEnvelope {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var env wsEnvelope
	require.NoError(t, wsjson.Read(ctx, conn, &env))
	return env
}

func TestWS_PrivateChannelRejectsUnauthorizedSubscribeAndSend(t *testing.T) {
	srv, _ := newTestServer(t)
	aliceToken := registerAndLogin(t, srv, "alice", "pass")
	bobToken := registerAndLogin(t, srv, "bob", "pass")

	createResp := postJSON(t, srv, "/api/channels", map[string]interface{}{
		"name":       "ws-secret",
		"is_private": true,
	}, aliceToken)
	require.Equal(t, http.StatusCreated, createResp.StatusCode)
	var createAR apiResponse
	decodeBody(t, createResp, &createAR)
	var ch models.Channel
	require.NoError(t, json.Unmarshal(createAR.Data, &ch))

	bobWS := dialWS(t, srv.URL, bobToken)
	wsWriteJSON(t, bobWS, map[string]interface{}{
		"type": "subscribe",
		"payload": map[string]interface{}{
			"channel_ids": []int64{ch.ID},
			"dm_user_ids": []int64{},
		},
	})
	subResp := wsReadEnvelope(t, bobWS)
	assert.Equal(t, "error", subResp.Type)

	wsWriteJSON(t, bobWS, map[string]interface{}{
		"type": "message.send",
		"payload": map[string]interface{}{
			"channel_id": ch.ID,
			"content":    "unauthorized",
		},
	})
	sendResp := wsReadEnvelope(t, bobWS)
	assert.Equal(t, "error", sendResp.Type)

	// Ensure unauthorized send did not persist.
	msgResp := getJSON(t, srv, "/api/channels/"+idStr(ch.ID)+"/messages", aliceToken)
	require.Equal(t, http.StatusOK, msgResp.StatusCode)
	var msgAR apiResponse
	decodeBody(t, msgResp, &msgAR)
	var msgs []models.Message
	require.NoError(t, json.Unmarshal(msgAR.Data, &msgs))
	assert.Empty(t, msgs)
}

func TestWS_ChannelMessageAllowedForMember(t *testing.T) {
	srv, _ := newTestServer(t)
	aliceToken := registerAndLogin(t, srv, "alice", "pass")
	bobToken := registerAndLogin(t, srv, "bob", "pass")

	bobID := userIDFromToken(t, srv, bobToken)
	createResp := postJSON(t, srv, "/api/channels", map[string]interface{}{
		"name":       "ws-room",
		"is_private": true,
	}, aliceToken)
	require.Equal(t, http.StatusCreated, createResp.StatusCode)
	var createAR apiResponse
	decodeBody(t, createResp, &createAR)
	var ch models.Channel
	require.NoError(t, json.Unmarshal(createAR.Data, &ch))

	addResp := postJSON(t, srv, "/api/channels/"+idStr(ch.ID)+"/members",
		map[string]interface{}{"user_id": bobID}, aliceToken)
	require.Equal(t, http.StatusOK, addResp.StatusCode)
	addResp.Body.Close()

	aliceWS := dialWS(t, srv.URL, aliceToken)
	bobWS := dialWS(t, srv.URL, bobToken)

	subscribe := map[string]interface{}{
		"type": "subscribe",
		"payload": map[string]interface{}{
			"channel_ids": []int64{ch.ID},
			"dm_user_ids": []int64{},
		},
	}
	wsWriteJSON(t, aliceWS, subscribe)
	wsWriteJSON(t, bobWS, subscribe)

	wsWriteJSON(t, bobWS, map[string]interface{}{
		"type": "message.send",
		"payload": map[string]interface{}{
			"channel_id": ch.ID,
			"content":    "hello",
		},
	})

	env := wsReadEnvelope(t, aliceWS)
	assert.Equal(t, "message.new", env.Type)
}
