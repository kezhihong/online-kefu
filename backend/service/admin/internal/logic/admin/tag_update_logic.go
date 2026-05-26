// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package admin

import (
	"context"

	"admin/internal/model"
	"admin/internal/svc"
	"admin/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type TagUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTagUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TagUpdateLogic {
	return &TagUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *TagUpdateLogic) TagUpdate(req *types.TagUpdateRequest) (resp *types.SuccessResponse, err error) {
	tag, err := l.svcCtx.KfTagModel.FindOne(l.ctx, uint64(req.Id))
	if err != nil {
		if err == model.ErrNotFound {
			return nil, err
		}
		logx.WithContext(l.ctx).Errorw("tag_update find failed", logx.Field("err", err), logx.Field("id", req.Id))
		return nil, err
	}

	tag.Name = req.Name
	tag.Type = uint64(req.Type)
	tag.Color = req.Color
	tag.Status = uint64(req.Status)

	if err := l.svcCtx.KfTagModel.Update(l.ctx, tag); err != nil {
		logx.WithContext(l.ctx).Errorw("tag_update update failed", logx.Field("err", err))
		return nil, err
	}

	return &types.SuccessResponse{
		Code: 0,
		Msg:  "ok",
	}, nil
}
