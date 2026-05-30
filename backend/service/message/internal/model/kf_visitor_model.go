package model

import (
	"context"
	"fmt"
	"strings"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ KfVisitorModel = (*customKfVisitorModel)(nil)

type (
	// KfVisitorModel is an interface to be customized, add more methods here,
	// and implement the added methods in customKfVisitorModel.
	KfVisitorModel interface {
		kfVisitorModel
		withSession(session sqlx.Session) KfVisitorModel
		// FindByIds 批量查询访客，返回 map[visitor_id]*KfVisitor
		FindByIds(ctx context.Context, ids []uint64) (map[uint64]*KfVisitor, error)
	}

	customKfVisitorModel struct {
		*defaultKfVisitorModel
	}
)

// NewKfVisitorModel returns a model for the database table.
func NewKfVisitorModel(conn sqlx.SqlConn) KfVisitorModel {
	return &customKfVisitorModel{
		defaultKfVisitorModel: newKfVisitorModel(conn),
	}
}

func (m *customKfVisitorModel) withSession(session sqlx.Session) KfVisitorModel {
	return NewKfVisitorModel(sqlx.NewSqlConnFromSession(session))
}

// FindByIds 批量查询访客，返回 map[visitor_id]*KfVisitor。
func (m *customKfVisitorModel) FindByIds(ctx context.Context, ids []uint64) (map[uint64]*KfVisitor, error) {
	if len(ids) == 0 {
		return map[uint64]*KfVisitor{}, nil
	}

	placeholders := make([]string, len(ids))
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		placeholders[i] = "?"
		args[i] = id
	}

	query := fmt.Sprintf("select %s from %s where `visitor_id` in (%s)",
		kfVisitorRows, m.table, strings.Join(placeholders, ","))

	var visitors []*KfVisitor
	err := m.conn.QueryRowsPartialCtx(ctx, &visitors, query, args...)
	if err != nil {
		return nil, err
	}

	result := make(map[uint64]*KfVisitor, len(visitors))
	for _, v := range visitors {
		result[v.VisitorId] = v
	}
	return result, nil
}
