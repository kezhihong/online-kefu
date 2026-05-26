package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ KfStaffModel = (*customKfStaffModel)(nil)

type (
	// KfStaffModel is an interface to be customized, add more methods here,
	// and implement the added methods in customKfStaffModel.
	KfStaffModel interface {
		kfStaffModel
	}

	customKfStaffModel struct {
		*defaultKfStaffModel
	}
)

// NewKfStaffModel returns a model for the database table.
func NewKfStaffModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) KfStaffModel {
	return &customKfStaffModel{
		defaultKfStaffModel: newKfStaffModel(conn, c, opts...),
	}
}
