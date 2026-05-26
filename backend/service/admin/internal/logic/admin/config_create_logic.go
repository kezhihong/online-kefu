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

type ConfigCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewConfigCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ConfigCreateLogic {
	return &ConfigCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ConfigCreateLogic) ConfigCreate(req *types.ConfigCreateRequest) (resp *types.SuccessResponse, err error) {
	now := uint64(time.Now().Unix())

	_, err = l.svcCtx.KfSystemConfigModel.Insert(l.ctx, &model.KfSystemConfig{
		Key:         req.Key,
		Value:       req.Value,
		Description: req.Description,
		CreatedAt:   now,
		UpdatedAt:   now,
	})
	if err != nil {
		logx.WithContext(l.ctx).Errorw("config_create insert failed", logx.Field("err", err))
		return nil, err
	}

	return &types.SuccessResponse{
		Code: 0,
		Msg:  "ok",
	}, nil
}
