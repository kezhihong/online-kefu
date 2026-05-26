package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ KfAdminUserRoleModel = (*customKfAdminUserRoleModel)(nil)

type (
	// KfAdminUserRoleModel is an interface to be customized, add more methods here,
	// and implement the added methods in customKfAdminUserRoleModel.
	KfAdminUserRoleModel interface {
		kfAdminUserRoleModel
	}

	customKfAdminUserRoleModel struct {
		*defaultKfAdminUserRoleModel
	}
)

// NewKfAdminUserRoleModel returns a model for the database table.
func NewKfAdminUserRoleModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) KfAdminUserRoleModel {
	return &customKfAdminUserRoleModel{
		defaultKfAdminUserRoleModel: newKfAdminUserRoleModel(conn, c, opts...),
	}
}
