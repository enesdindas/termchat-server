package hub

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"nhooyr.io/websocket"

	"github.com/ns/termchat/server/internal/auth"
	"github.com/ns/termchat/server/internal/models"
)

type Hub struct {
	db        *sql.DB
	jwtSecret string
	mu        sync.RWMutex
	clients   map[int64]*Client           // userID → client
	chanSubs  map[int64]map[int64]*Client // channelID → userID → client
	dmSubs    map[int64]map[int64]*Client // userID → partnerID → client (bidirectional)

	register   chan *Client
	unregister chan *Client
	incoming   chan IncomingMessage
}

func New(db *sql.DB, jwtSecret string) *Hub {
	return &Hub{
		db:         db,
		jwtSecret:  jwtSecret,
		clients:    make(map[int64]*Client),
		chanSubs:   make(map[int64]map[int64]*Client),
		dmSubs:     make(map[int64]map[int64]*Client),
		register:   make(chan *Client, 64),
		unregister: make(chan *Client, 64),
		incoming:   make(chan IncomingMessage, 256),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case c := <-h.register:
			h.mu.Lock()
			h.clients[c.UserID] = c
			h.mu.Unlock()

		case c := <-h.unregister:
			h.mu.Lock()
			delete(h.clients, c.UserID)
			for _, subs := range h.chanSubs {
				delete(subs, c.UserID)
			}
			for _, subs := range h.dmSubs {
				delete(subs, c.UserID)
			}
			close(c.send)
			h.mu.Unlock()

		case msg := <-h.incoming:
			h.handleIncoming(msg)
		}
	}
}

func (h *Hub) handleIncoming(msg IncomingMessage) {
	switch msg.Envelope.Type {
	case "subscribe":
		var p struct {
			ChannelIDs []int64 `json:"channel_ids"`
			DMUserIDs  []int64 `json:"dm_user_ids"`
		}
		if err := json.Unmarshal(msg.Envelope.Payload, &p); err != nil {
			return
		}
		var allowedChannelIDs []int64
		for _, chID := range p.ChannelIDs {
			canRead, exists, err := models.CanReadChannel(h.db, chID, msg.Client.UserID)
			if err != nil {
				log.Printf("subscribe auth check error: %v", err)
				h.sendError(msg.Client, "INTERNAL", "failed to validate channel access")
				continue
			}
			if !exists {
				h.sendError(msg.Client, "NOT_FOUND", "channel not found")
				continue
			}
			if !canRead {
				h.sendError(msg.Client, "FORBIDDEN", "not a channel member")
				continue
			}
			allowedChannelIDs = append(allowedChannelIDs, chID)
		}
		h.mu.Lock()
		for _, chID := range allowedChannelIDs {
			if h.chanSubs[chID] == nil {
				h.chanSubs[chID] = make(map[int64]*Client)
			}
			h.chanSubs[chID][msg.Client.UserID] = msg.Client
		}
		for _, uid := range p.DMUserIDs {
			if h.dmSubs[msg.Client.UserID] == nil {
				h.dmSubs[msg.Client.UserID] = make(map[int64]*Client)
			}
			h.dmSubs[msg.Client.UserID][uid] = msg.Client
		}
		h.mu.Unlock()

	case "message.send":
		var p struct {
			ChannelID int64  `json:"channel_id"`
			Content   string `json:"content"`
		}
		if err := json.Unmarshal(msg.Envelope.Payload, &p); err != nil {
			return
		}
		if p.Content == "" || p.ChannelID == 0 {
			return
		}
		isMember, err := models.IsMember(h.db, p.ChannelID, msg.Client.UserID)
		if err != nil {
			log.Printf("message auth check error: %v", err)
			h.sendError(msg.Client, "INTERNAL", "failed to validate channel membership")
			return
		}
		if !isMember {
			h.sendError(msg.Client, "FORBIDDEN", "join the channel before sending messages")
			return
		}
		m, err := models.CreateMessage(h.db, p.ChannelID, msg.Client.UserID, p.Content)
		if err != nil {
			log.Printf("create message error: %v", err)
			return
		}
		h.BroadcastChannelMessage(m)

	case "dm.send":
		var p struct {
			RecipientID int64  `json:"recipient_id"`
			Content     string `json:"content"`
		}
		if err := json.Unmarshal(msg.Envelope.Payload, &p); err != nil {
			return
		}
		if p.Content == "" || p.RecipientID == 0 {
			return
		}
		dm, err := models.CreateDM(h.db, msg.Client.UserID, p.RecipientID, p.Content)
		if err != nil {
			log.Printf("create dm error: %v", err)
			return
		}
		h.BroadcastDM(dm)

	case "typing.start", "typing.stop":
		var p struct {
			ChannelID int64 `json:"channel_id"`
		}
		if err := json.Unmarshal(msg.Envelope.Payload, &p); err != nil {
			return
		}
		isMember, err := models.IsMember(h.db, p.ChannelID, msg.Client.UserID)
		if err != nil {
			log.Printf("typing auth check error: %v", err)
			h.sendError(msg.Client, "INTERNAL", "failed to validate channel membership")
			return
		}
		if !isMember {
			h.sendError(msg.Client, "FORBIDDEN", "join the channel before sending typing indicators")
			return
		}
		u, _ := models.GetUserByID(h.db, msg.Client.UserID)
		username := ""
		if u != nil {
			username = u.Username
		}
		isTyping := msg.Envelope.Type == "typing.start"
		payload := map[string]interface{}{
			"channel_id": p.ChannelID,
			"user_id":    msg.Client.UserID,
			"username":   username,
			"is_typing":  isTyping,
		}
		h.broadcastToChannel(p.ChannelID, "typing.indicator", payload, msg.Client.UserID)
	}
}

func (h *Hub) sendError(c *Client, code, message string) {
	data, _ := json.Marshal(map[string]interface{}{
		"type": "error",
		"payload": map[string]string{
			"code":    code,
			"message": message,
		},
	})
	select {
	case c.send <- data:
	default:
	}
}

func (h *Hub) BroadcastChannelMessage(m *models.Message) {
	payload := map[string]interface{}{
		"id":              m.ID,
		"channel_id":      m.ChannelID,
		"author_id":       m.AuthorID,
		"author_username": m.AuthorUsername,
		"content":         m.Content,
		"created_at":      m.CreatedAt,
	}
	h.broadcastToChannel(m.ChannelID, "message.new", payload, 0)
}

func (h *Hub) BroadcastDM(dm *models.DirectMessage) {
	payload := map[string]interface{}{
		"id":              dm.ID,
		"sender_id":       dm.SenderID,
		"sender_username": dm.SenderUsername,
		"recipient_id":    dm.RecipientID,
		"content":         dm.Content,
		"created_at":      dm.CreatedAt,
	}
	data, _ := json.Marshal(map[string]interface{}{"type": "dm.new", "payload": payload})

	h.mu.RLock()
	defer h.mu.RUnlock()

	// Deliver to sender (if subscribed to this DM partner)
	if subs, ok := h.dmSubs[dm.SenderID]; ok {
		if c, ok := subs[dm.RecipientID]; ok {
			select {
			case c.send <- data:
			default:
			}
		}
	}
	// Deliver to recipient (if subscribed to this DM partner)
	if subs, ok := h.dmSubs[dm.RecipientID]; ok {
		if c, ok := subs[dm.SenderID]; ok {
			select {
			case c.send <- data:
			default:
			}
		}
	}
}

func (h *Hub) broadcastToChannel(channelID int64, eventType string, payload interface{}, excludeUserID int64) {
	data, _ := json.Marshal(map[string]interface{}{"type": eventType, "payload": payload})

	h.mu.RLock()
	defer h.mu.RUnlock()

	subs, ok := h.chanSubs[channelID]
	if !ok {
		return
	}
	for uid, c := range subs {
		if uid == excludeUserID {
			continue
		}
		select {
		case c.send <- data:
		default:
		}
	}
}

// ServeWS upgrades an HTTP connection to a WebSocket and registers the client.
func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request) {
	tokenStr := r.URL.Query().Get("token")
	if tokenStr == "" {
		http.Error(w, `{"error":{"code":"UNAUTHORIZED","message":"missing token"}}`, http.StatusUnauthorized)
		return
	}
	claims, err := auth.ValidateToken(tokenStr, h.jwtSecret)
	if err != nil {
		http.Error(w, `{"error":{"code":"UNAUTHORIZED","message":"invalid token"}}`, http.StatusUnauthorized)
		return
	}

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true, // Allow any origin for local dev
	})
	if err != nil {
		log.Printf("ws accept error: %v", err)
		return
	}

	c := newClient(claims.UserID, h, conn)
	h.register <- c

	go c.writePump()
	go c.readPump()
}
