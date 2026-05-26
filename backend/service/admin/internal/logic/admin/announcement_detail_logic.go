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

type AnnouncementDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAnnouncementDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AnnouncementDetailLogic {
	return &AnnouncementDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AnnouncementDetailLogic) AnnouncementDetail(req *types.IdRequest) (resp *types.AnnouncementDetailResponse, err error) {
	item, err := l.svcCtx.KfAnnouncementModel.FindOne(l.ctx, uint64(req.Id))
	if err != nil {
		if err == model.ErrNotFound {
			return &types.AnnouncementDetailResponse{Code: 404, Msg: "announcement not found"}, nil
		}
		l.Logger.Errorf("find announcement error: %v", err)
		return nil, err
	}

	return &types.AnnouncementDetailResponse{
		Code: 0,
		Msg:  "success",
		Data: types.AnnouncementInfo{
			Id:        int64(item.Id),
			Title:     item.Title,
			Content:   item.Content,
			Priority:  int(item.Priority),
			Status:    int(item.Status),
			CreatedBy: int64(item.CreatedBy),
			PublishAt: int64(item.PublishAt),
			ExpireAt:  int64(item.ExpireAt),
			CreatedAt: int64(item.CreatedAt),
			UpdatedAt: int64(item.UpdatedAt),
		},
	}, nil
}
