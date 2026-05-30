package model

import (
	"context"
	"fmt"
	"github.com/zeromicro/go-zero/core/logx"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ KfSessionModel = (*customKfSessionModel)(nil)

type (
	// KfSessionModel is an interface to be customized, add more methods here,
	// and implement the added methods in customKfSessionModel.
	KfSessionModel interface {
		kfSessionModel
		withSession(session sqlx.Session) KfSessionModel
		// UpdateStatus 只更新会话状态和坐席 ID，用于接起/结束等操作
		UpdateStatus(ctx context.Context, id uint64, status uint64, staffId uint64) error
		// FindOpenSessions 查询所有未关闭会话（status=0/1），用于重启恢复
		FindOpenSessions(ctx context.Context) ([]*KfSession, error)
		// MaxSessionID 查询当前最大会话 ID，用于重启后恢复 ID 生成器
		MaxSessionID(ctx context.Context) (uint64, error)
	}

	customKfSessionModel struct {
		*defaultKfSessionModel
	}
)

// NewKfSessionModel returns a model for the database table.
func NewKfSessionModel(conn sqlx.SqlConn) KfSessionModel {
	return &customKfSessionModel{
		defaultKfSessionModel: newKfSessionModel(conn),
	}
}

func (m *customKfSessionModel) withSession(session sqlx.Session) KfSessionModel {
	return NewKfSessionModel(sqlx.NewSqlConnFromSession(session))
}

// UpdateStatus 只更新会话状态和坐席 ID，用于接起/结束等操作
func (m *customKfSessionModel) UpdateStatus(ctx context.Context, id uint64, status uint64, staffId uint64) error {
	query := fmt.Sprintf("update %s set `status` = ?, `staff_id` = ?, `updated_at` = unix_timestamp() where `session_id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, status, staffId, id)
	return err
}

// FindOpenSessions 查询所有未关闭的会话（status IN 0,1），用于服务重启后恢复内存状态
func (m *customKfSessionModel) FindOpenSessions(ctx context.Context) ([]*KfSession, error) {
	query := fmt.Sprintf("select %s from %s where `status` in (0, 1) order by `created_at` asc", kfSessionRows, m.table)
	logx.Infow("FindOpenSessions", logx.Field("query", query))
	var resp []*KfSession
	err := m.conn.QueryRowsPartialCtx(ctx, &resp, query)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// MaxSessionID 查询当前最大的会话 ID，用于重启后恢复 NextSessionID
func (m *customKfSessionModel) MaxSessionID(ctx context.Context) (uint64, error) {
	query := fmt.Sprintf("select coalesce(max(`id`), 0) from %s", m.table)
	var maxID uint64
	err := m.conn.QueryRowCtx(ctx, &maxID, query)
	return maxID, err
}
