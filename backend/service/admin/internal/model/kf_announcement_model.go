package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ KfAnnouncementModel = (*customKfAnnouncementModel)(nil)

type (
	// KfAnnouncementModel is an interface to be customized, add more methods here,
	// and implement the added methods in customKfAnnouncementModel.
	KfAnnouncementModel interface {
		kfAnnouncementModel
	}

	customKfAnnouncementModel struct {
		*defaultKfAnnouncementModel
	}
)

// NewKfAnnouncementModel returns a model for the database table.
func NewKfAnnouncementModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) KfAnnouncementModel {
	return &customKfAnnouncementModel{
		defaultKfAnnouncementModel: newKfAnnouncementModel(conn, c, opts...),
	}
}
