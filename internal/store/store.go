package store

import (
	"database/sql"
	"encoding/json"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

// Store SQLite 存储
type Store struct {
	db *sql.DB
}

// NewStore 创建存储
func NewStore(dbPath string) (*Store, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping database: %w", err)
	}

	s := &Store{db: db}
	if err := s.initSchema(); err != nil {
		return nil, fmt.Errorf("init schema: %w", err)
	}

	return s, nil
}

// Close 关闭数据库
func (s *Store) Close() error {
	return s.db.Close()
}

// initSchema 初始化表结构
func (s *Store) initSchema() error {
	schema := `
-- 频道表
CREATE TABLE IF NOT EXISTS channels (
	name TEXT PRIMARY KEY,
	members TEXT,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 消息表
CREATE TABLE IF NOT EXISTS messages (
	id TEXT PRIMARY KEY,
	channel TEXT NOT NULL,
	from_agent TEXT NOT NULL,
	content TEXT NOT NULL,
	timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY (channel) REFERENCES channels(name)
);

-- 游标表
CREATE TABLE IF NOT EXISTS cursors (
	agent_id TEXT NOT NULL,
	channel TEXT NOT NULL,
	last_seen DATETIME NOT NULL,
	PRIMARY KEY (agent_id, channel)
);

-- 索引
CREATE INDEX IF NOT EXISTS idx_messages_channel_ts ON messages(channel, timestamp);
CREATE INDEX IF NOT EXISTS idx_cursors_agent ON cursors(agent_id);
`
	_, err := s.db.Exec(schema)
	return err
}

// 辅助函数：JSON 序列化/反序列化成员列表
func marshalMembers(members []string) (string, error) {
	if len(members) == 0 {
		return "[]", nil
	}
	data, err := json.Marshal(members)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func unmarshalMembers(data string) ([]string, error) {
	if data == "" || data == "[]" {
		return []string{}, nil
	}
	var members []string
	err := json.Unmarshal([]byte(data), &members)
	return members, err
}
