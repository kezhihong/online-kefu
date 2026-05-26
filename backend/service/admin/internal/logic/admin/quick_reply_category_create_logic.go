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

type QuickReplyCategoryCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQuickReplyCategoryCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QuickReplyCategoryCreateLogic {
	return &QuickReplyCategoryCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QuickReplyCategoryCreateLogic) QuickReplyCategoryCreate(req *types.QuickReplyCategoryCreateRequest) (resp *types.IdResponse, err error) {
	now := uint64(time.Now().Unix())

	cat := &model.KfQuickReplyCategory{
		Name:      req.Name,
		ParentId:  uint64(req.ParentId),
		Type:      2, // team type
		StaffId:   0,
		Sort:      uint64(req.Sort),
		CreatedAt: now,
		UpdatedAt: now,
	}

	result, err := l.svcCtx.KfQuickReplyCatModel.Insert(l.ctx, cat)
	if err != nil {
		l.Logger.Errorf("insert quick reply category error: %v", err)
		return nil, err
	}

	id, _ := result.LastInsertId()

	return &types.IdResponse{
		Code: 0,
		Msg:  "success",
		Data: types.IdData{Id: id},
	}, nil
}
