package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ KfAdminRoleModel = (*customKfAdminRoleModel)(nil)

type (
	// KfAdminRoleModel is an interface to be customized, add more methods here,
	// and implement the added methods in customKfAdminRoleModel.
	KfAdminRoleModel interface {
		kfAdminRoleModel
	}

	customKfAdminRoleModel struct {
		*defaultKfAdminRoleModel
	}
)

// NewKfAdminRoleModel returns a model for the database table.
func NewKfAdminRoleModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) KfAdminRoleModel {
	return &customKfAdminRoleModel{
		defaultKfAdminRoleModel: newKfAdminRoleModel(conn, c, opts...),
	}
}
