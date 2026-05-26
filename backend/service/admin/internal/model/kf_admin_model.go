package model

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ KfAdminModel = (*customKfAdminModel)(nil)

type (
	// KfAdminModel is an interface to be customized, add more methods here,
	// and implement the added methods in customKfAdminModel.
	KfAdminModel interface {
		kfAdminModel
		FindPermissions(ctx context.Context, adminId uint64) ([]string, error)
	}

	customKfAdminModel struct {
		*defaultKfAdminModel
	}
)

// NewKfAdminModel returns a model for the database table.
func NewKfAdminModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) KfAdminModel {
	return &customKfAdminModel{
		defaultKfAdminModel: newKfAdminModel(conn, c, opts...),
	}
}

func (m *customKfAdminModel) FindPermissions(ctx context.Context, adminId uint64) ([]string, error) {
	query := fmt.Sprintf(`SELECT DISTINCT p.code
		FROM kf_admin_permission p
		INNER JOIN kf_admin_role_permission rp ON p.id = rp.permission_id
		INNER JOIN kf_admin_user_role ur ON rp.role_id = ur.role_id
		WHERE ur.admin_id = ? AND p.status = 1`)

	type permRow struct {
		Code string `db:"code"`
	}
	var rows []permRow
	err := m.CachedConn.QueryRowsNoCache(&rows, query, adminId)
	if err != nil {
		return nil, err
	}

	codes := make([]string, 0, len(rows))
	for _, r := range rows {
		codes = append(codes, r.Code)
	}
	return codes, nil
}
