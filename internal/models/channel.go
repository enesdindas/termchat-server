package models

import (
	"database/sql"
	"fmt"
	"time"
)

type Channel struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	OwnerID     int64     `json:"owner_id"`
	IsPrivate   bool      `json:"is_private"`
	CreatedAt   time.Time `json:"created_at"`
}

type ChannelMember struct {
	UserID   int64     `json:"user_id"`
	Username string    `json:"username"`
	JoinedAt time.Time `json:"joined_at"`
}

func CreateChannel(db *sql.DB, name, description string, ownerID int64, isPrivate bool) (*Channel, error) {
	res, err := db.Exec(
		"INSERT INTO channels (name, description, owner_id, is_private) VALUES (?, ?, ?, ?)",
		name, description, ownerID, isPrivate,
	)
	if err != nil {
		return nil, fmt.Errorf("create channel: %w", err)
	}
	id, _ := res.LastInsertId()

	// Auto-join the creator
	if _, err := db.Exec(
		"INSERT INTO channel_members (channel_id, user_id) VALUES (?, ?)", id, ownerID,
	); err != nil {
		return nil, fmt.Errorf("auto-join owner: %w", err)
	}

	return GetChannel(db, id)
}

func GetChannel(db *sql.DB, id int64) (*Channel, error) {
	ch := &Channel{}
	err := db.QueryRow(
		"SELECT id, name, description, owner_id, is_private, created_at FROM channels WHERE id = ?", id,
	).Scan(&ch.ID, &ch.Name, &ch.Description, &ch.OwnerID, &ch.IsPrivate, &ch.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get channel: %w", err)
	}
	return ch, nil
}

func ListChannels(db *sql.DB) ([]Channel, error) {
	rows, err := db.Query("SELECT id, name, description, owner_id, is_private, created_at FROM channels ORDER BY name")
	if err != nil {
		return nil, fmt.Errorf("list channels: %w", err)
	}
	defer rows.Close()

	var channels []Channel
	for rows.Next() {
		var ch Channel
		if err := rows.Scan(&ch.ID, &ch.Name, &ch.Description, &ch.OwnerID, &ch.IsPrivate, &ch.CreatedAt); err != nil {
			return nil, err
		}
		channels = append(channels, ch)
	}
	return channels, rows.Err()
}

func ListChannelsVisibleToUser(db *sql.DB, userID int64) ([]Channel, error) {
	rows, err := db.Query(`
		SELECT c.id, c.name, c.description, c.owner_id, c.is_private, c.created_at
		FROM channels c
		LEFT JOIN channel_members cm
			ON cm.channel_id = c.id AND cm.user_id = ?
		WHERE c.is_private = 0 OR cm.user_id IS NOT NULL
		ORDER BY c.name
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list channels visible: %w", err)
	}
	defer rows.Close()

	var channels []Channel
	for rows.Next() {
		var ch Channel
		if err := rows.Scan(&ch.ID, &ch.Name, &ch.Description, &ch.OwnerID, &ch.IsPrivate, &ch.CreatedAt); err != nil {
			return nil, err
		}
		channels = append(channels, ch)
	}
	return channels, rows.Err()
}

func JoinChannel(db *sql.DB, channelID, userID int64) error {
	_, err := db.Exec(
		"INSERT OR IGNORE INTO channel_members (channel_id, user_id) VALUES (?, ?)",
		channelID, userID,
	)
	if err != nil {
		return fmt.Errorf("join channel: %w", err)
	}
	return nil
}

func LeaveChannel(db *sql.DB, channelID, userID int64) error {
	_, err := db.Exec(
		"DELETE FROM channel_members WHERE channel_id = ? AND user_id = ?",
		channelID, userID,
	)
	if err != nil {
		return fmt.Errorf("leave channel: %w", err)
	}
	return nil
}

func IsMember(db *sql.DB, channelID, userID int64) (bool, error) {
	var count int
	err := db.QueryRow(
		"SELECT COUNT(*) FROM channel_members WHERE channel_id = ? AND user_id = ?",
		channelID, userID,
	).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("check membership: %w", err)
	}
	return count > 0, nil
}

func IsOwner(db *sql.DB, channelID, userID int64) (bool, error) {
	var ownerID int64
	err := db.QueryRow("SELECT owner_id FROM channels WHERE id = ?", channelID).Scan(&ownerID)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("check owner: %w", err)
	}
	return ownerID == userID, nil
}

func ChannelExists(db *sql.DB, channelID int64) (bool, error) {
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM channels WHERE id = ?", channelID).Scan(&count); err != nil {
		return false, fmt.Errorf("channel exists: %w", err)
	}
	return count > 0, nil
}

func CanReadChannel(db *sql.DB, channelID, userID int64) (bool, bool, error) {
	ch, err := GetChannel(db, channelID)
	if err != nil {
		return false, false, fmt.Errorf("can read channel: %w", err)
	}
	if ch == nil {
		return false, false, nil
	}
	if !ch.IsPrivate {
		return true, true, nil
	}
	isMember, err := IsMember(db, channelID, userID)
	if err != nil {
		return false, true, fmt.Errorf("can read channel: %w", err)
	}
	return isMember, true, nil
}

func ListMembers(db *sql.DB, channelID int64) ([]ChannelMember, error) {
	rows, err := db.Query(`
		SELECT cm.user_id, u.username, cm.joined_at
		FROM channel_members cm
		JOIN users u ON u.id = cm.user_id
		WHERE cm.channel_id = ?
		ORDER BY u.username
	`, channelID)
	if err != nil {
		return nil, fmt.Errorf("list members: %w", err)
	}
	defer rows.Close()

	var members []ChannelMember
	for rows.Next() {
		var m ChannelMember
		if err := rows.Scan(&m.UserID, &m.Username, &m.JoinedAt); err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	return members, rows.Err()
}
