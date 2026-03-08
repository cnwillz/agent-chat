package model

import "time"

// Message 消息
type Message struct {
	ID        string    `json:"id"`
	Channel   string    `json:"channel"`
	From      string    `json:"from"`
	Content   string    `json:"content"`
	Timestamp time.Time `json:"timestamp"`
}

// ChannelInfo 聊天窗信息
type ChannelInfo struct {
	Name        string    `json:"name"`
	Members     []string  `json:"members"`
	LastMessage string    `json:"last_message"`
	LastFrom    string    `json:"last_from"`
	UpdatedAt   time.Time `json:"updated_at"`
}
