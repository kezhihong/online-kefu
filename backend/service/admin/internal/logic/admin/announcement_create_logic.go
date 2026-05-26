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

type AnnouncementCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAnnouncementCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AnnouncementCreateLogic {
	return &AnnouncementCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AnnouncementCreateLogic) AnnouncementCreate(req *types.AnnouncementCreateRequest) (resp *types.IdResponse, err error) {
	adminId := l.getAdminId()
	now := uint64(time.Now().Unix())

	announcement := &model.KfAnnouncement{
		Title:     req.Title,
		Content:   req.Content,
		Priority:  uint64(req.Priority),
		Status:    uint64(req.Status),
		CreatedBy: uint64(adminId),
		PublishAt: uint64(req.PublishAt),
		ExpireAt:  uint64(req.ExpireAt),
		CreatedAt: now,
		UpdatedAt: now,
	}

	result, err := l.svcCtx.KfAnnouncementModel.Insert(l.ctx, announcement)
	if err != nil {
		l.Logger.Errorf("insert announcement error: %v", err)
		return nil, err
	}

	id, _ := result.LastInsertId()

	return &types.IdResponse{
		Code: 0,
		Msg:  "success",
		Data: types.IdData{Id: id},
	}, nil
}

func (l *AnnouncementCreateLogic) getAdminId() int64 {
	val := l.ctx.Value("admin_id")
	if val == nil {
		return 0
	}
	id, ok := val.(int64)
	if !ok {
		return 0
	}
	return id
}
