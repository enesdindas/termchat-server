package hub

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"nhooyr.io/websocket"
)

const (
	writeTimeout = 10 * time.Second
	readTimeout  = 60 * time.Second
)

type Client struct {
	UserID int64
	hub    *Hub
	conn   *websocket.Conn
	send   chan []byte
}

func newClient(userID int64, h *Hub, conn *websocket.Conn) *Client {
	return &Client{
		UserID: userID,
		hub:    h,
		conn:   conn,
		send:   make(chan []byte, 256),
	}
}

// readPump reads messages from the WebSocket connection and dispatches them.
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close(websocket.StatusNormalClosure, "")
	}()

	for {
		ctx, cancel := context.WithTimeout(context.Background(), readTimeout)
		_, data, err := c.conn.Read(ctx)
		cancel()
		if err != nil {
			break
		}

		var env IncomingEnvelope
		if err := json.Unmarshal(data, &env); err != nil {
			continue
		}
		c.hub.incoming <- IncomingMessage{Client: c, Envelope: env}
	}
}

// writePump writes messages from the send channel to the WebSocket connection.
func (c *Client) writePump() {
	defer c.conn.Close(websocket.StatusNormalClosure, "")

	for msg := range c.send {
		ctx, cancel := context.WithTimeout(context.Background(), writeTimeout)
		err := c.conn.Write(ctx, websocket.MessageText, msg)
		cancel()
		if err != nil {
			log.Printf("ws write error for user %d: %v", c.UserID, err)
			break
		}
	}
}

type IncomingEnvelope struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type IncomingMessage struct {
	Client   *Client
	Envelope IncomingEnvelope
}
