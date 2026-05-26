package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ KfSystemConfigModel = (*customKfSystemConfigModel)(nil)

type (
	// KfSystemConfigModel is an interface to be customized, add more methods here,
	// and implement the added methods in customKfSystemConfigModel.
	KfSystemConfigModel interface {
		kfSystemConfigModel
	}

	customKfSystemConfigModel struct {
		*defaultKfSystemConfigModel
	}
)

// NewKfSystemConfigModel returns a model for the database table.
func NewKfSystemConfigModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) KfSystemConfigModel {
	return &customKfSystemConfigModel{
		defaultKfSystemConfigModel: newKfSystemConfigModel(conn, c, opts...),
	}
}
