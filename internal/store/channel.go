package store

import (
	"database/sql"
	"errors"
	"time"

	"github.com/cnwillz/agent-chat/internal/model"
)

// CreateChannel 创建频道
func (s *Store) CreateChannel(name string, members []string) error {
	membersJSON, err := marshalMembers(members)
	if err != nil {
		return err
	}

	_, err = s.db.Exec(
		`INSERT OR REPLACE INTO channels (name, members) VALUES (?, ?)`,
		name, membersJSON,
	)
	return err
}

// GetChannel 获取频道信息
func (s *Store) GetChannel(name string) (*model.ChannelInfo, error) {
	var membersJSON string
	var createdAt time.Time

	err := s.db.QueryRow(
		`SELECT members, created_at FROM channels WHERE name = ?`, name,
	).Scan(&membersJSON, &createdAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // 频道不存在
		}
		return nil, err
	}

	members, err := unmarshalMembers(membersJSON)
	if err != nil {
		return nil, err
	}

	// 获取最后一条消息
	var lastMessage, lastFrom sql.NullString
	var updatedAt sql.NullTime

	err = s.db.QueryRow(
		`SELECT content, from_agent, timestamp FROM messages
		 WHERE channel = ? ORDER BY timestamp DESC LIMIT 1`,
		name,
	).Scan(&lastMessage, &lastFrom, &updatedAt)

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	return &model.ChannelInfo{
		Name:        name,
		Members:     members,
		LastMessage: lastMessage.String,
		LastFrom:    lastFrom.String,
		UpdatedAt:   updatedAt.Time,
	}, nil
}

// GetChannels 获取代理可访问的所有频道
func (s *Store) GetChannels(agentID string) ([]model.ChannelInfo, error) {
	rows, err := s.db.Query(
		`SELECT name, members FROM channels`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var channels []model.ChannelInfo
	for rows.Next() {
		var name, membersJSON string
		if err := rows.Scan(&name, &membersJSON); err != nil {
			return nil, err
		}

		members, err := unmarshalMembers(membersJSON)
		if err != nil {
			return nil, err
		}

		// 权限检查：空成员=公开，否则检查是否在列表中
		if len(members) > 0 && !contains(members, agentID) {
			continue
		}

		// 获取最后一条消息
		var lastMessage, lastFrom sql.NullString
		var updatedAt sql.NullTime

		err = s.db.QueryRow(
			`SELECT content, from_agent, timestamp FROM messages
			 WHERE channel = ? ORDER BY timestamp DESC LIMIT 1`,
			name,
		).Scan(&lastMessage, &lastFrom, &updatedAt)

		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}

		channels = append(channels, model.ChannelInfo{
			Name:        name,
			Members:     members,
			LastMessage: lastMessage.String,
			LastFrom:    lastFrom.String,
			UpdatedAt:   updatedAt.Time,
		})
	}

	return channels, rows.Err()
}

// contains 检查切片是否包含某元素
func contains(slice []string, item string) bool {
	for _, v := range slice {
		if v == item {
			return true
		}
	}
	return false
}
