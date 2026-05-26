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

type AnnouncementPublishLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAnnouncementPublishLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AnnouncementPublishLogic {
	return &AnnouncementPublishLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AnnouncementPublishLogic) AnnouncementPublish(req *types.AnnouncementPublishRequest) (resp *types.SuccessResponse, err error) {
	item, err := l.svcCtx.KfAnnouncementModel.FindOne(l.ctx, uint64(req.Id))
	if err != nil {
		if err == model.ErrNotFound {
			return &types.SuccessResponse{Code: 404, Msg: "announcement not found"}, nil
		}
		l.Logger.Errorf("find announcement error: %v", err)
		return nil, err
	}

	item.Status = uint64(req.Status)
	item.UpdatedAt = uint64(time.Now().Unix())

	err = l.svcCtx.KfAnnouncementModel.Update(l.ctx, item)
	if err != nil {
		l.Logger.Errorf("update announcement status error: %v", err)
		return nil, err
	}

	return &types.SuccessResponse{Code: 0, Msg: "success"}, nil
}
