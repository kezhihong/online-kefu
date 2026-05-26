package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ KfQuickReplyModel = (*customKfQuickReplyModel)(nil)

type (
	// KfQuickReplyModel is an interface to be customized, add more methods here,
	// and implement the added methods in customKfQuickReplyModel.
	KfQuickReplyModel interface {
		kfQuickReplyModel
	}

	customKfQuickReplyModel struct {
		*defaultKfQuickReplyModel
	}
)

// NewKfQuickReplyModel returns a model for the database table.
func NewKfQuickReplyModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) KfQuickReplyModel {
	return &customKfQuickReplyModel{
		defaultKfQuickReplyModel: newKfQuickReplyModel(conn, c, opts...),
	}
}
