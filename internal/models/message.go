package models

import (
	"database/sql"
	"fmt"
	"time"
)

type Message struct {
	ID             int64     `json:"id"`
	ChannelID      int64     `json:"channel_id"`
	AuthorID       int64     `json:"author_id"`
	AuthorUsername string    `json:"author_username"`
	Content        string    `json:"content"`
	CreatedAt      time.Time `json:"created_at"`
}

type DirectMessage struct {
	ID              int64     `json:"id"`
	SenderID        int64     `json:"sender_id"`
	SenderUsername  string    `json:"sender_username"`
	RecipientID     int64     `json:"recipient_id"`
	RecipientUsername string  `json:"recipient_username"`
	Content         string    `json:"content"`
	CreatedAt       time.Time `json:"created_at"`
}

func CreateMessage(db *sql.DB, channelID, authorID int64, content string) (*Message, error) {
	res, err := db.Exec(
		"INSERT INTO messages (channel_id, author_id, content) VALUES (?, ?, ?)",
		channelID, authorID, content,
	)
	if err != nil {
		return nil, fmt.Errorf("create message: %w", err)
	}
	id, _ := res.LastInsertId()
	return GetMessage(db, id)
}

func GetMessage(db *sql.DB, id int64) (*Message, error) {
	msg := &Message{}
	err := db.QueryRow(`
		SELECT m.id, m.channel_id, m.author_id, u.username, m.content, m.created_at
		FROM messages m
		JOIN users u ON u.id = m.author_id
		WHERE m.id = ?
	`, id).Scan(&msg.ID, &msg.ChannelID, &msg.AuthorID, &msg.AuthorUsername, &msg.Content, &msg.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get message: %w", err)
	}
	return msg, nil
}

func GetChannelMessages(db *sql.DB, channelID int64, beforeID int64, limit int) ([]Message, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}

	var rows *sql.Rows
	var err error

	if beforeID > 0 {
		rows, err = db.Query(`
			SELECT m.id, m.channel_id, m.author_id, u.username, m.content, m.created_at
			FROM messages m
			JOIN users u ON u.id = m.author_id
			WHERE m.channel_id = ? AND m.id < ?
			ORDER BY m.id DESC
			LIMIT ?
		`, channelID, beforeID, limit)
	} else {
		rows, err = db.Query(`
			SELECT m.id, m.channel_id, m.author_id, u.username, m.content, m.created_at
			FROM messages m
			JOIN users u ON u.id = m.author_id
			WHERE m.channel_id = ?
			ORDER BY m.id DESC
			LIMIT ?
		`, channelID, limit)
	}
	if err != nil {
		return nil, fmt.Errorf("get channel messages: %w", err)
	}
	defer rows.Close()

	var msgs []Message
	for rows.Next() {
		var msg Message
		if err := rows.Scan(&msg.ID, &msg.ChannelID, &msg.AuthorID, &msg.AuthorUsername, &msg.Content, &msg.CreatedAt); err != nil {
			return nil, err
		}
		msgs = append(msgs, msg)
	}
	// Reverse to chronological order
	for i, j := 0, len(msgs)-1; i < j; i, j = i+1, j-1 {
		msgs[i], msgs[j] = msgs[j], msgs[i]
	}
	return msgs, rows.Err()
}

func CreateDM(db *sql.DB, senderID, recipientID int64, content string) (*DirectMessage, error) {
	res, err := db.Exec(
		"INSERT INTO direct_messages (sender_id, recipient_id, content) VALUES (?, ?, ?)",
		senderID, recipientID, content,
	)
	if err != nil {
		return nil, fmt.Errorf("create dm: %w", err)
	}
	id, _ := res.LastInsertId()
	return GetDM(db, id)
}

func GetDM(db *sql.DB, id int64) (*DirectMessage, error) {
	dm := &DirectMessage{}
	err := db.QueryRow(`
		SELECT dm.id, dm.sender_id, su.username, dm.recipient_id, ru.username, dm.content, dm.created_at
		FROM direct_messages dm
		JOIN users su ON su.id = dm.sender_id
		JOIN users ru ON ru.id = dm.recipient_id
		WHERE dm.id = ?
	`, id).Scan(&dm.ID, &dm.SenderID, &dm.SenderUsername, &dm.RecipientID, &dm.RecipientUsername, &dm.Content, &dm.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get dm: %w", err)
	}
	return dm, nil
}

func GetDMHistory(db *sql.DB, userA, userB int64, beforeID int64, limit int) ([]DirectMessage, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}

	var rows *sql.Rows
	var err error

	cond := "(dm.sender_id = ? AND dm.recipient_id = ?) OR (dm.sender_id = ? AND dm.recipient_id = ?)"

	if beforeID > 0 {
		rows, err = db.Query(`
			SELECT dm.id, dm.sender_id, su.username, dm.recipient_id, ru.username, dm.content, dm.created_at
			FROM direct_messages dm
			JOIN users su ON su.id = dm.sender_id
			JOIN users ru ON ru.id = dm.recipient_id
			WHERE (`+cond+`) AND dm.id < ?
			ORDER BY dm.id DESC
			LIMIT ?
		`, userA, userB, userB, userA, beforeID, limit)
	} else {
		rows, err = db.Query(`
			SELECT dm.id, dm.sender_id, su.username, dm.recipient_id, ru.username, dm.content, dm.created_at
			FROM direct_messages dm
			JOIN users su ON su.id = dm.sender_id
			JOIN users ru ON ru.id = dm.recipient_id
			WHERE (`+cond+`)
			ORDER BY dm.id DESC
			LIMIT ?
		`, userA, userB, userB, userA, limit)
	}
	if err != nil {
		return nil, fmt.Errorf("get dm history: %w", err)
	}
	defer rows.Close()

	var dms []DirectMessage
	for rows.Next() {
		var dm DirectMessage
		if err := rows.Scan(&dm.ID, &dm.SenderID, &dm.SenderUsername, &dm.RecipientID, &dm.RecipientUsername, &dm.Content, &dm.CreatedAt); err != nil {
			return nil, err
		}
		dms = append(dms, dm)
	}
	// Reverse to chronological order
	for i, j := 0, len(dms)-1; i < j; i, j = i+1, j-1 {
		dms[i], dms[j] = dms[j], dms[i]
	}
	return dms, rows.Err()
}
