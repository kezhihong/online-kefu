package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ KfWorkOrderModel = (*customKfWorkOrderModel)(nil)

type (
	// KfWorkOrderModel is an interface to be customized, add more methods here,
	// and implement the added methods in customKfWorkOrderModel.
	KfWorkOrderModel interface {
		kfWorkOrderModel
	}

	customKfWorkOrderModel struct {
		*defaultKfWorkOrderModel
	}
)

// NewKfWorkOrderModel returns a model for the database table.
func NewKfWorkOrderModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) KfWorkOrderModel {
	return &customKfWorkOrderModel{
		defaultKfWorkOrderModel: newKfWorkOrderModel(conn, c, opts...),
	}
}
