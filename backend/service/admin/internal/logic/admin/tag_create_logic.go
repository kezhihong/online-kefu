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

type TagCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTagCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TagCreateLogic {
	return &TagCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *TagCreateLogic) TagCreate(req *types.TagCreateRequest) (resp *types.IdResponse, err error) {
	if req.Name == "" {
		logx.WithContext(l.ctx).Errorw("tag_create name is required")
		return &types.IdResponse{Code: 70008, Msg: "标签名称不能为空"}, nil
	}

	tag := &model.KfTag{
		Name:      req.Name,
		Type:      uint64(req.Type),
		Color:     req.Color,
		Status:    1,
		CreatedAt: uint64(time.Now().Unix()),
	}

	result, err := l.svcCtx.KfTagModel.Insert(l.ctx, tag)
	if err != nil {
		logx.WithContext(l.ctx).Errorw("tag_create insert failed", logx.Field("err", err))
		return nil, err
	}

	tagId, _ := result.LastInsertId()

	return &types.IdResponse{
		Code: 0,
		Msg:  "ok",
		Data: types.IdData{
			Id: tagId,
		},
	}, nil
}
