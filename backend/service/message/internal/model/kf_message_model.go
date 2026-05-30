package model

import (
	"context"
	"fmt"
	"strings"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// SessionLastMessage 会话最新消息查询结果
type SessionLastMessage struct {
	SessionId uint64 `db:"session_id"`
	Content   string `db:"content"`
	SendTime  uint64 `db:"send_time"`
}

var _ KfMessageModel = (*customKfMessageModel)(nil)

type (
	// KfMessageModel is an interface to be customized, add more methods here,
	// and implement the added methods in customKfMessageModel.
	KfMessageModel interface {
		kfMessageModel
		withSession(session sqlx.Session) KfMessageModel
		// FindLatestBySessionIds 查询每个会话的最新一条消息，返回 map[session_id]*SessionLastMessage
		FindLatestBySessionIds(ctx context.Context, sessionIds []uint64) (map[uint64]*SessionLastMessage, error)
		// FindBySessionId 分页查询指定会话的历史消息（按 send_time 升序）。
		FindBySessionId(ctx context.Context, sessionId uint64, offset int, limit int) ([]*KfMessage, error)
		// CountBySessionId 统计指定会话的消息总数。
		CountBySessionId(ctx context.Context, sessionId uint64) (int, error)
	}

	customKfMessageModel struct {
		*defaultKfMessageModel
	}
)

// NewKfMessageModel returns a model for the database table.
func NewKfMessageModel(conn sqlx.SqlConn) KfMessageModel {
	return &customKfMessageModel{
		defaultKfMessageModel: newKfMessageModel(conn),
	}
}

func (m *customKfMessageModel) withSession(session sqlx.Session) KfMessageModel {
	return NewKfMessageModel(sqlx.NewSqlConnFromSession(session))
}

// FindLatestBySessionIds 查询每个会话的最新一条消息（按 id 降序取第一条）。
// 返回 map[session_id]*SessionLastMessage，未找到消息的会话不会出现在 map 中。
func (m *customKfMessageModel) FindLatestBySessionIds(ctx context.Context, sessionIds []uint64) (map[uint64]*SessionLastMessage, error) {
	if len(sessionIds) == 0 {
		return map[uint64]*SessionLastMessage{}, nil
	}

	placeholders := make([]string, len(sessionIds))
	args := make([]interface{}, len(sessionIds))
	for i, id := range sessionIds {
		placeholders[i] = "?"
		args[i] = id
	}

	// 子查询：每个会话的最大 msg_id（Snowflake ID 时间有序，MAX(msg_id) = 最新消息）
	query := fmt.Sprintf(`
		SELECT m.session_id, m.content, m.send_time
		FROM %s m
		INNER JOIN (
			SELECT session_id, MAX(msg_id) as max_msg_id
			FROM %s
			WHERE session_id IN (%s)
			GROUP BY session_id
		) latest ON m.msg_id = latest.max_msg_id
	`, m.table, m.table, strings.Join(placeholders, ","))

	var messages []*SessionLastMessage
	err := m.conn.QueryRowsPartialCtx(ctx, &messages, query, args...)
	if err != nil {
		return nil, err
	}

	result := make(map[uint64]*SessionLastMessage, len(messages))
	for _, msg := range messages {
		result[msg.SessionId] = msg
	}
	return result, nil
}

// FindBySessionId 分页查询指定会话的历史消息（按 send_time 升序，limit 为 0 则不限制）。
func (m *customKfMessageModel) FindBySessionId(ctx context.Context, sessionId uint64, offset int, limit int) ([]*KfMessage, error) {
	query := fmt.Sprintf("select %s from %s where `session_id` = ? order by `send_time` asc", kfMessageRows, m.table)
	var args []interface{}
	if limit > 0 {
		query += " limit ? offset ?"
		args = []interface{}{sessionId, limit, offset}
	} else {
		args = []interface{}{sessionId}
	}
	var rows []*KfMessage
	err := m.conn.QueryRowsPartialCtx(ctx, &rows, query, args...)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// CountBySessionId 统计指定会话的消息总数。
func (m *customKfMessageModel) CountBySessionId(ctx context.Context, sessionId uint64) (int, error) {
	query := fmt.Sprintf("select count(*) from %s where `session_id` = ?", m.table)
	var count int
	err := m.conn.QueryRowCtx(ctx, &count, query, sessionId)
	if err != nil {
		return 0, err
	}
	return count, nil
}
