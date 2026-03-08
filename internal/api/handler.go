package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/cnwillz/agent-chat/internal/model"
	"github.com/cnwillz/agent-chat/internal/service"
)

// API HTTP API
type API struct {
	bus Bus
}

// Bus MessageBus 接口（用于解耦）
type Bus interface {
	CreateChannel(name string, members []string) error
	Send(from, channel, content string) (*model.Message, error)
	Channels(agentID string) ([]model.ChannelInfo, error)
	History(agentID, channel string, limit int) ([]model.Message, error)
}

// NewAPI 创建 API
func NewAPI(bus Bus) *API {
	return &API{bus: bus}
}

// RegisterRoutes 注册路由
func (a *API) RegisterRoutes(mux *http.ServeMux) {
	// POST /channels - 创建频道
	mux.HandleFunc("/channels", a.handleCreateChannel)

	// POST /channels/{name}/messages - 发送消息
	mux.HandleFunc("/channels/", a.handleSendMessage)

	// GET /agents/{id}/channels - 获取聊天列表
	mux.HandleFunc("/agents/", a.handleGetChannels)

	// GET /agents/{id}/channels/{channel}/messages - 获取未读消息
	// 由 handleGetChannels 统一处理
}

// ============ 请求/响应结构 ============

type createChannelRequest struct {
	Name    string   `json:"name"`
	Members []string `json:"members"`
}

type sendMessageRequest struct {
	From    string `json:"from"`
	Content string `json:"content"`
}

type sendMessageResponse struct {
	ID        string `json:"id"`
	Channel   string `json:"channel"`
	From      string `json:"from"`
	Content   string `json:"content"`
	Timestamp string `json:"timestamp"`
}

type getChannelsResponse struct {
	Channels []model.ChannelInfo `json:"channels"`
}

type getMessagesResponse struct {
	Messages []model.Message `json:"messages"`
}

// ============ Handler ============

func (a *API) handleCreateChannel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req createChannelRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if req.Name == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}

	if err := a.bus.CreateChannel(req.Name, req.Members); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"status": "created"})
}

func (a *API) handleSendMessage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 解析 URL: /channels/{name}/messages
	// 路径格式：/channels/dm-A-B/messages
	channel := extractChannelFromPath(r.URL.Path)
	if channel == "" {
		http.Error(w, "invalid channel path", http.StatusBadRequest)
		return
	}

	var req sendMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if req.From == "" {
		http.Error(w, "from is required", http.StatusBadRequest)
		return
	}

	msg, err := a.bus.Send(req.From, channel, req.Content)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sendMessageResponse{
		ID:        msg.ID,
		Channel:   msg.Channel,
		From:      msg.From,
		Content:   msg.Content,
		Timestamp: msg.Timestamp.Format(time.RFC3339),
	})
}

func (a *API) handleGetChannels(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 解析路径：
	// /agents/{id}/channels - 获取聊天列表
	// /agents/{id}/channels/{channel}/messages - 获取未读消息
	parts := splitPath(r.URL.Path)

	// parts: ["agents", "{id}", "channels", ...]
	if len(parts) < 3 || parts[0] != "agents" || parts[2] != "channels" {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}

	agentID := parts[1]

	// 判断是获取聊天列表还是消息
	if len(parts) == 3 {
		// /agents/{id}/channels - 获取聊天列表
		channels, err := a.bus.Channels(agentID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(getChannelsResponse{Channels: channels})
		return
	}

	if len(parts) >= 4 && parts[3] != "" {
		channel := parts[3]

		// /agents/{id}/channels/{channel}/messages - 获取未读消息
		if len(parts) >= 5 && parts[4] == "messages" {
			limit := 50
			if l := r.URL.Query().Get("limit"); l != "" {
				if _, err := fmt.Sscanf(l, "%d", &limit); err != nil {
					limit = 50
				}
			}

			messages, err := a.bus.History(agentID, channel, limit)
			if err != nil {
				if errors.Is(err, service.ErrUnauthorized) {
					http.Error(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(getMessagesResponse{Messages: messages})
			return
		}
	}

	http.Error(w, "not found", http.StatusNotFound)
}

// ============ 辅助函数 ============

func extractChannelFromPath(path string) string {
	// /channels/{name}/messages
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) >= 3 && parts[0] == "channels" && parts[len(parts)-1] == "messages" {
		return strings.Join(parts[1:len(parts)-1], "/")
	}
	return ""
}

func splitPath(path string) []string {
	return strings.Split(strings.Trim(path, "/"), "/")
}
