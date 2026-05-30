package svc

import (
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"message/internal/config"
	"message/internal/model"
)

type ServiceContext struct {
	Config config.Config

	// sql connection for raw queries
	SqlConn        sqlx.SqlConn
	KfSessionModel model.KfSessionModel
	KfMessageModel model.KfMessageModel
	KfVisitorModel model.KfVisitorModel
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

	return &ServiceContext{
		Config:  c,
		SqlConn: conn,

		KfSessionModel: model.NewKfSessionModel(conn),
		KfMessageModel: model.NewKfMessageModel(conn),
		KfVisitorModel: model.NewKfVisitorModel(conn),
		Redis:          rds,
	}
}
