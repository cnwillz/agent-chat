package store

import (
	"database/sql"
	"time"
)

// GetCursor 获取游标
func (s *Store) GetCursor(agentID, channel string) (time.Time, error) {
	var lastSeen time.Time

	err := s.db.QueryRow(
		`SELECT last_seen FROM cursors WHERE agent_id = ? AND channel = ?`,
		agentID, channel,
	).Scan(&lastSeen)

	if err != nil {
		if err == sql.ErrNoRows {
			// 无游标记录，返回零值（表示从未读取）
			return time.Time{}, nil
		}
		return time.Time{}, err
	}

	return lastSeen, nil
}

// UpsertCursor 更新游标
func (s *Store) UpsertCursor(agentID, channel string, lastSeen time.Time) error {
	_, err := s.db.Exec(
		`INSERT INTO cursors (agent_id, channel, last_seen)
		 VALUES (?, ?, ?)
		 ON CONFLICT(agent_id, channel) DO UPDATE SET last_seen = excluded.last_seen`,
		agentID, channel, lastSeen,
	)
	return err
}
