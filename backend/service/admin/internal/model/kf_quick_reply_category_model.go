package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ KfQuickReplyCategoryModel = (*customKfQuickReplyCategoryModel)(nil)

type (
	// KfQuickReplyCategoryModel is an interface to be customized, add more methods here,
	// and implement the added methods in customKfQuickReplyCategoryModel.
	KfQuickReplyCategoryModel interface {
		kfQuickReplyCategoryModel
	}

	customKfQuickReplyCategoryModel struct {
		*defaultKfQuickReplyCategoryModel
	}
)

// NewKfQuickReplyCategoryModel returns a model for the database table.
func NewKfQuickReplyCategoryModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) KfQuickReplyCategoryModel {
	return &customKfQuickReplyCategoryModel{
		defaultKfQuickReplyCategoryModel: newKfQuickReplyCategoryModel(conn, c, opts...),
	}
}
