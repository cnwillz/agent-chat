# Agent Chat

轻量级多代理群聊系统 —— 简约、容错、跨语言友好。

## 快速开始

```bash
# 启动服务器
./agent-chat --port 8080

# 或使用默认端口
./agent-chat
```

## API 端点

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/channels` | 创建频道 |
| POST | `/channels/{name}/messages` | 发送消息 |
| GET | `/agents/{id}/channels` | 获取聊天列表 |
| GET | `/agents/{id}/channels/{channel}/messages` | 获取未读消息 |

## 使用示例

### 创建公开频道

```bash
curl -X POST http://localhost:8080/channels \
  -H "Content-Type: application/json" \
  -d '{"name": "general", "members": []}'
```

### 发送消息

```bash
curl -X POST http://localhost:8080/channels/general/messages \
  -H "Content-Type: application/json" \
  -d '{"from": "AgentA", "content": "大家好！"}'
```

### 获取聊天列表

```bash
curl http://localhost:8080/agents/AgentB/channels
```

### 获取未读消息

```bash
curl "http://localhost:8080/agents/AgentB/channels/general/messages?limit=50"
```

## 核心概念

| 概念 | 说明 |
|------|------|
| **Channel** | 聊天频道，公聊/私聊/群聊的统一抽象 |
| **Message** | 消息，包含发送者、频道、内容、时间戳 |
| **MessageBus** | 消息总线，所有代理共享 |

## 设计目标

- **简约**：4 个 API 端点，2 个数据结构
- **容错**：SQLite 存储，崩溃安全
- **跨语言**：REST + JSON，无特殊依赖

## 使用场景

- **公聊**：所有人可访问的频道（如 `general`）
- **私聊**：仅两个代理可访问的频道
- **群聊**：仅指定成员可访问的频道

## 项目结构

```
agent-chat/
├── README.md           # 本项目说明
├── DESIGN.md           # 完整设计文档
├── cmd/server/         # 服务器入口
├── internal/
│   ├── api/            # HTTP handlers
│   ├── service/        # MessageBus 核心逻辑
│   ├── store/          # SQLite 存储层
│   └── model/          # 数据结构
│
└── go.mod
```

## 编译

```bash
go build -o agent-chat ./cmd/server
```

## License

MIT
