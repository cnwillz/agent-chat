package service

import (
	"errors"

	"github.com/cnwillz/agent-chat/internal/model"
	"github.com/cnwillz/agent-chat/internal/store"
)

var (
	ErrChannelNotFound     = errors.New("channel not found")
	ErrUnauthorized        = errors.New("unauthorized: not a channel member")
	ErrChannelAlreadyExists = errors.New("channel already exists")
)

// MessageBus 消息总线
type MessageBus struct {
	store *store.Store
}

// NewMessageBus 创建消息总线
func NewMessageBus(s *store.Store) *MessageBus {
	return &MessageBus{store: s}
}

// CreateChannel 创建频道
// members 为空 = 公开频道，非空 = 仅指定成员可访问
func (mb *MessageBus) CreateChannel(name string, members []string) error {
	// 检查频道是否已存在
	existing, err := mb.store.GetChannel(name)
	if err != nil {
		return err
	}
	if existing != nil {
		// 频道已存在，更新成员列表
		return mb.store.CreateChannel(name, members)
	}
	return mb.store.CreateChannel(name, members)
}

// Send 发送消息
func (mb *MessageBus) Send(from, channel, content string) (*model.Message, error) {
	// 检查频道是否存在
	ch, err := mb.store.GetChannel(channel)
	if err != nil {
		return nil, err
	}
	if ch == nil {
		// 频道不存在，自动创建为公开频道
		if err := mb.store.CreateChannel(channel, []string{}); err != nil {
			return nil, err
		}
	}

	// 创建消息
	msg, err := mb.store.CreateMessage(channel, from, content)
	if err != nil {
		return nil, err
	}

	return msg, nil
}

// Channels 获取代理可访问的聊天列表
func (mb *MessageBus) Channels(agentID string) ([]model.ChannelInfo, error) {
	return mb.store.GetChannels(agentID)
}

// History 获取未读消息（调用后自动标记为已读）
func (mb *MessageBus) History(agentID, channel string, limit int) ([]model.Message, error) {
	// 检查频道是否存在
	ch, err := mb.store.GetChannel(channel)
	if err != nil {
		return nil, err
	}
	if ch == nil {
		return []model.Message{}, nil
	}

	// 权限检查：空成员=公开，否则检查是否在列表中
	if len(ch.Members) > 0 && !contains(ch.Members, agentID) {
		return nil, ErrUnauthorized
	}

	// 获取游标（上次读取时间）
	since, err := mb.store.GetCursor(agentID, channel)
	if err != nil {
		return nil, err
	}

	// 获取消息
	messages, err := mb.store.GetMessages(channel, since, limit)
	if err != nil {
		return nil, err
	}

	// 自动更新游标到最后一条消息
	if len(messages) > 0 {
		lastTs := messages[len(messages)-1].Timestamp
		if err := mb.store.UpsertCursor(agentID, channel, lastTs); err != nil {
			// 游标更新失败不影响消息返回，记录日志即可
			// log.Printf("failed to update cursor: %v", err)
		}
	}

	return messages, nil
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
