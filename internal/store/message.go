package store

import (
	"time"

	"github.com/cnwillz/agent-chat/internal/model"
	"github.com/google/uuid"
)

// CreateMessage 创建消息
func (s *Store) CreateMessage(channel, from, content string) (*model.Message, error) {
	id := uuid.New().String()
	ts := time.Now()

	_, err := s.db.Exec(
		`INSERT INTO messages (id, channel, from_agent, content, timestamp)
		 VALUES (?, ?, ?, ?, ?)`,
		id, channel, from, content, ts,
	)
	if err != nil {
		return nil, err
	}

	return &model.Message{
		ID:        id,
		Channel:   channel,
		From:      from,
		Content:   content,
		Timestamp: ts,
	}, nil
}

// GetMessages 获取消息（支持游标过滤）
func (s *Store) GetMessages(channel string, since time.Time, limit int) ([]model.Message, error) {
	rows, err := s.db.Query(
		`SELECT id, from_agent, content, timestamp FROM messages
		 WHERE channel = ? AND timestamp > ?
		 ORDER BY timestamp ASC
		 LIMIT ?`,
		channel, since, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []model.Message
	for rows.Next() {
		var msg model.Message
		if err := rows.Scan(&msg.ID, &msg.From, &msg.Content, &msg.Timestamp); err != nil {
			return nil, err
		}
		msg.Channel = channel
		messages = append(messages, msg)
	}

	return messages, rows.Err()
}
