// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package admin

import (
	"context"
	"time"

	"admin/internal/model"
	"admin/internal/svc"
	"admin/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ConfigUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewConfigUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ConfigUpdateLogic {
	return &ConfigUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ConfigUpdateLogic) ConfigUpdate(req *types.ConfigUpdateRequest) (resp *types.SuccessResponse, err error) {
	config, err := l.svcCtx.KfSystemConfigModel.FindOne(l.ctx, uint64(req.Id))
	if err != nil {
		if err == model.ErrNotFound {
			return nil, err
		}
		logx.WithContext(l.ctx).Errorw("config_update find failed", logx.Field("err", err), logx.Field("id", req.Id))
		return nil, err
	}

	config.Value = req.Value
	config.UpdatedAt = uint64(time.Now().Unix())

	if err := l.svcCtx.KfSystemConfigModel.Update(l.ctx, config); err != nil {
		logx.WithContext(l.ctx).Errorw("config_update update failed", logx.Field("err", err))
		return nil, err
	}

	return &types.SuccessResponse{
		Code: 0,
		Msg:  "ok",
	}, nil
}
