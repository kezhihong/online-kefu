package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ KfAdminPermissionModel = (*customKfAdminPermissionModel)(nil)

type (
	// KfAdminPermissionModel is an interface to be customized, add more methods here,
	// and implement the added methods in customKfAdminPermissionModel.
	KfAdminPermissionModel interface {
		kfAdminPermissionModel
	}

	customKfAdminPermissionModel struct {
		*defaultKfAdminPermissionModel
	}
)

// NewKfAdminPermissionModel returns a model for the database table.
func NewKfAdminPermissionModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) KfAdminPermissionModel {
	return &customKfAdminPermissionModel{
		defaultKfAdminPermissionModel: newKfAdminPermissionModel(conn, c, opts...),
	}
}
