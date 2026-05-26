package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ KfTagModel = (*customKfTagModel)(nil)

type (
	// KfTagModel is an interface to be customized, add more methods here,
	// and implement the added methods in customKfTagModel.
	KfTagModel interface {
		kfTagModel
	}

	customKfTagModel struct {
		*defaultKfTagModel
	}
)

// NewKfTagModel returns a model for the database table.
func NewKfTagModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) KfTagModel {
	return &customKfTagModel{
		defaultKfTagModel: newKfTagModel(conn, c, opts...),
	}
}
