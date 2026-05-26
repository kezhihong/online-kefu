package svc

import (
	"admin/internal/config"
	"admin/internal/model"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config config.Config

	// sql connection for raw queries
	SqlConn sqlx.SqlConn

	// models
	KfAdminModel            model.KfAdminModel
	KfAdminUserRoleModel    model.KfAdminUserRoleModel
	KfAdminRoleModel        model.KfAdminRoleModel
	KfAdminRolePermModel    model.KfAdminRolePermissionModel
	KfAdminPermModel        model.KfAdminPermissionModel
	KfAdminLogModel         model.KfAdminLogModel
	KfStaffModel            model.KfStaffModel
	KfSystemConfigModel     model.KfSystemConfigModel
	KfAnnouncementModel     model.KfAnnouncementModel
	KfTagModel              model.KfTagModel
	KfQuickReplyCatModel    model.KfQuickReplyCategoryModel
	KfQuickReplyModel       model.KfQuickReplyModel
	KfWorkOrderModel        model.KfWorkOrderModel

	// redis
	Redis *redis.Redis
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.Mysql.DataSource)
	rds := redis.MustNewRedis(redis.RedisConf{
		Host: c.Redis.Addr,
		Pass: c.Redis.Password,
		Type: "node",
	})

	cacheConf := cache.CacheConf{
		cache.NodeConf{
			RedisConf: redis.RedisConf{
				Host: c.Redis.Addr,
				Pass: c.Redis.Password,
				Type: "node",
			},
			Weight: 100,
		},
	}

	return &ServiceContext{
		Config:                c,
		SqlConn:               conn,
		KfAdminModel:          model.NewKfAdminModel(conn, cacheConf),
		KfAdminUserRoleModel:  model.NewKfAdminUserRoleModel(conn, cacheConf),
		KfAdminRoleModel:      model.NewKfAdminRoleModel(conn, cacheConf),
		KfAdminRolePermModel:  model.NewKfAdminRolePermissionModel(conn, cacheConf),
		KfAdminPermModel:      model.NewKfAdminPermissionModel(conn, cacheConf),
		KfAdminLogModel:       model.NewKfAdminLogModel(conn, cacheConf),
		KfStaffModel:          model.NewKfStaffModel(conn, cacheConf),
		KfSystemConfigModel:   model.NewKfSystemConfigModel(conn, cacheConf),
		KfAnnouncementModel:   model.NewKfAnnouncementModel(conn, cacheConf),
		KfTagModel:            model.NewKfTagModel(conn, cacheConf),
		KfQuickReplyCatModel:  model.NewKfQuickReplyCategoryModel(conn, cacheConf),
		KfQuickReplyModel:     model.NewKfQuickReplyModel(conn, cacheConf),
		KfWorkOrderModel:      model.NewKfWorkOrderModel(conn, cacheConf),
		Redis:                 rds,
	}
}
