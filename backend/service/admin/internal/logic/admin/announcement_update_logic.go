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

type AnnouncementUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAnnouncementUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AnnouncementUpdateLogic {
	return &AnnouncementUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AnnouncementUpdateLogic) AnnouncementUpdate(req *types.AnnouncementUpdateRequest) (resp *types.SuccessResponse, err error) {
	item, err := l.svcCtx.KfAnnouncementModel.FindOne(l.ctx, uint64(req.Id))
	if err != nil {
		if err == model.ErrNotFound {
			return &types.SuccessResponse{Code: 404, Msg: "announcement not found"}, nil
		}
		l.Logger.Errorf("find announcement error: %v", err)
		return nil, err
	}

	item.Title = req.Title
	item.Content = req.Content
	item.Priority = uint64(req.Priority)
	item.Status = uint64(req.Status)
	item.PublishAt = uint64(req.PublishAt)
	item.ExpireAt = uint64(req.ExpireAt)
	item.UpdatedAt = uint64(time.Now().Unix())

	err = l.svcCtx.KfAnnouncementModel.Update(l.ctx, item)
	if err != nil {
		l.Logger.Errorf("update announcement error: %v", err)
		return nil, err
	}

	return &types.SuccessResponse{Code: 0, Msg: "success"}, nil
}
