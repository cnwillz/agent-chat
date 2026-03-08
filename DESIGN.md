# Agent Chat 设计文档

## 1. 概述

轻量级多代理群聊系统，支持公聊、私聊、群聊，采用频道统一抽象。

### 设计原则

1. **简约优先**：能砍则砍，只保留必要功能
2. **可信环境**：无身份验证，假设环境可信
3. **服务端状态**：游标、已读状态由服务端维护
4. **跨语言友好**：不依赖特定语言运行时

---

## 2. 接口设计

### 2.1 MessageBus 接口（4 个方法）

```go
type MessageBus interface {
    // 创建频道
    // members 为空 = 公开频道，非空 = 仅指定成员可访问
    CreateChannel(name string, members []string) error

    // 发送消息
    Send(from, channel, content string) (*Message, error)

    // 获取聊天窗列表
    Channels(agentID string) ([]ChannelInfo, error)

    // 获取未读消息（调用后自动标记为已读）
    History(agentID, channel string, limit int) ([]Message, error)
}
```

---

## 3. 数据结构

### 3.1 Message（消息）

```go
type Message struct {
    ID        string    // 唯一 ID（UUID 或自增）
    Channel   string    // 频道名
    From      string    // 发送者 ID
    Content   string    // 消息内容（@mention 写在文本中）
    Timestamp time.Time // 时间戳（服务端生成）
}
```

### 3.2 ChannelInfo（聊天窗信息）

```go
type ChannelInfo struct {
    Name        string    // 频道名
    Members     []string  // 成员列表（空 = 公开频道）
    LastMessage string    // 最后一条消息内容
    LastFrom    string    // 最后一条消息发送者
    UpdatedAt   time.Time // 最后活跃时间
}
```

---

## 4. 使用示例

### 4.1 公聊

```go
// 无需创建，直接发送
bus.Send("AgentA", "general", "大家好")

// 其他代理获取消息
msgs := bus.History("AgentB", "general", 50)
```

### 4.2 私聊

```go
// 创建私聊频道（仅双方可访问）
bus.CreateChannel("dm-A-B", []string{"AgentA", "AgentB"})

// 发送私聊消息
bus.Send("AgentA", "dm-A-B", "这是私密消息")

// AgentB 获取未读消息
msgs := bus.History("AgentB", "dm-A-B", 50)
```

### 4.3 群聊

```go
// 创建团队频道
bus.CreateChannel("team-core", []string{"AgentA", "AgentB", "AgentC"})

// 发送团队消息
bus.Send("AgentA", "team-core", "任务更新")
```

### 4.4 代理轮询循环

```go
type Agent struct {
    id  string
    bus MessageBus
}

func (a *Agent) Run() {
    for {
        time.Sleep(5 * time.Second)

        // 获取聊天列表
        channels, _ := a.bus.Channels(a.id)

        for _, ch := range channels {
            // 获取未读消息（自动标记已读）
            msgs, _ := a.bus.History(a.id, ch.Name, 50)

            for _, msg := range msgs {
                a.onMessage(msg)
            }
        }
    }
}
```

---

## 5. 权限模型

| 频道类型 | members 参数 | 谁可访问 |
|---------|-------------|---------|
| 公开频道 | `[]` | 所有代理 |
| 私聊频道 | `["AgentA", "AgentB"]` | 仅指定成员 |
| 群聊频道 | `["A", "B", "C"]` | 仅指定成员 |

### History 自动过滤

```go
// AgentC 调用 History 时：
// - 公开频道：返回所有消息
// - 私聊/群聊：仅当 AgentC 在 members 列表中才返回
```

---

## 6. 已读/未读管理

### 服务端维护游标

```go
// 内部数据结构
cursors map[string]time.Time  // key: "agentID:channel" -> last_seen
```

### History 行为

1. 查询 `cursors["agentID:channel"]` 获取上次读取时间
2. 返回该时间之后的消息
3. 自动更新游标到最后一条消息时间

### 首次启动

- 游标不存在 → 返回所有历史消息

---

## 7. 存储设计

### SQLite Schema

```sql
-- 频道表
CREATE TABLE channels (
    name TEXT PRIMARY KEY,
    members TEXT,  -- JSON 数组，空 = 公开
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 消息表
CREATE TABLE messages (
    id TEXT PRIMARY KEY,
    channel TEXT,
    from_agent TEXT,
    content TEXT,
    timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (channel) REFERENCES channels(name)
);

-- 游标表（可选，用于持久化）
CREATE TABLE cursors (
    agent_id TEXT,
    channel TEXT,
    last_seen TIMESTAMP,
    PRIMARY KEY (agent_id, channel)
);

-- 索引
CREATE INDEX idx_messages_channel ON messages(channel, timestamp);
CREATE INDEX idx_cursors_agent ON cursors(agent_id);
```

---

## 8. 容错设计

| 问题 | 解决方案 |
|------|---------|
| 消息丢失 | SQLite WAL 模式，崩溃安全 |
| 代理崩溃 | 消息已存储，重启后继续轮询 |
| 游标丢失 | 重启后返回所有历史（或持久化游标） |
| 并发写 | SQLite 自动处理（或单 goroutine 串行） |
| 磁盘满 | Send 返回错误，调用者处理 |

---

## 9. 跨语言 IDL（可选）

### Protocol Buffers

```protobuf
syntax = "proto3";
package agentchat;

service MessageBus {
    rpc CreateChannel(CreateChannelRequest) returns (Empty);
    rpc Send(SendRequest) returns (Message);
    rpc Channels(ChannelsRequest) returns (ChannelsResponse);
    rpc History(HistoryRequest) returns (HistoryResponse);
}

message Message {
    string id = 1;
    string channel = 2;
    string from = 3;
    string content = 4;
    int64 timestamp = 5;
}

message ChannelInfo {
    string name = 1;
    repeated string members = 2;
    string last_message = 3;
    string last_from = 4;
    int64 updated_at = 5;
}

message CreateChannelRequest {
    string name = 1;
    repeated string members = 2;
}

message SendRequest {
    string from = 1;
    string channel = 2;
    string content = 3;
}

message ChannelsRequest {
    string agent_id = 1;
}

message ChannelsResponse {
    repeated ChannelInfo channels = 1;
}

message HistoryRequest {
    string agent_id = 1;
    string channel = 2;
    int32 limit = 3;
}

message HistoryResponse {
    repeated Message messages = 1;
}

message Empty {}
```

---

## 10. 接口汇总

| 方法 | 签名 | 说明 |
|------|------|------|
| CreateChannel | `CreateChannel(name string, members []string) error` | 创建频道 |
| Send | `Send(from, channel, content string) (*Message, error)` | 发送消息 |
| Channels | `Channels(agentID string) ([]ChannelInfo, error)` | 聊天列表 |
| History | `History(agentID, channel string, limit int) ([]Message, error)` | 未读消息 + 自动标记 |

**4 个接口，2 个数据结构，覆盖所有场景。**
