package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ KfAdminLogModel = (*customKfAdminLogModel)(nil)

type (
	// KfAdminLogModel is an interface to be customized, add more methods here,
	// and implement the added methods in customKfAdminLogModel.
	KfAdminLogModel interface {
		kfAdminLogModel
	}

	customKfAdminLogModel struct {
		*defaultKfAdminLogModel
	}
)

// NewKfAdminLogModel returns a model for the database table.
func NewKfAdminLogModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) KfAdminLogModel {
	return &customKfAdminLogModel{
		defaultKfAdminLogModel: newKfAdminLogModel(conn, c, opts...),
	}
}
