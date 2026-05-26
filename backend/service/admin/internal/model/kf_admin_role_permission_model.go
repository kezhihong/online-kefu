package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ KfAdminRolePermissionModel = (*customKfAdminRolePermissionModel)(nil)

type (
	// KfAdminRolePermissionModel is an interface to be customized, add more methods here,
	// and implement the added methods in customKfAdminRolePermissionModel.
	KfAdminRolePermissionModel interface {
		kfAdminRolePermissionModel
	}

	customKfAdminRolePermissionModel struct {
		*defaultKfAdminRolePermissionModel
	}
)

// NewKfAdminRolePermissionModel returns a model for the database table.
func NewKfAdminRolePermissionModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) KfAdminRolePermissionModel {
	return &customKfAdminRolePermissionModel{
		defaultKfAdminRolePermissionModel: newKfAdminRolePermissionModel(conn, c, opts...),
	}
}
