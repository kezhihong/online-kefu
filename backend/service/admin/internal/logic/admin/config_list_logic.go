// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package admin

import (
	"context"

	"admin/internal/svc"
	"admin/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ConfigListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewConfigListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ConfigListLogic {
	return &ConfigListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ConfigListLogic) ConfigList(req *types.ConfigListRequest) (resp *types.ConfigListResponse, err error) {
	query := "SELECT id, `key`, value, description, updated_at FROM kf_system_config"
	args := make([]interface{}, 0)

	if req.Keyword != "" {
		query += " WHERE `key` LIKE ? OR description LIKE ?"
		kw := "%" + req.Keyword + "%"
		args = append(args, kw, kw)
	}

	query += " ORDER BY id ASC"

	type row struct {
		Id          uint64
		Key         string
		Value       string
		Description string
		UpdatedAt   uint64
	}

	var rows []row
	if err := l.svcCtx.SqlConn.QueryRows(&rows, query, args...); err != nil {
		logx.WithContext(l.ctx).Errorw("config_list query failed", logx.Field("err", err))
		return nil, err
	}

	list := make([]types.ConfigInfo, 0, len(rows))
	for _, r := range rows {
		list = append(list, types.ConfigInfo{
			Id:          int64(r.Id),
			Key:         r.Key,
			Value:       r.Value,
			Description: r.Description,
			UpdatedAt:   int64(r.UpdatedAt),
		})
	}

	return &types.ConfigListResponse{
		Code: 0,
		Msg:  "ok",
		Data: list,
	}, nil
}
