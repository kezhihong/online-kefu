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

type QuickReplyCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQuickReplyCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QuickReplyCreateLogic {
	return &QuickReplyCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QuickReplyCreateLogic) QuickReplyCreate(req *types.QuickReplyCreateRequest) (resp *types.IdResponse, err error) {
	now := uint64(time.Now().Unix())

	reply := &model.KfQuickReply{
		CategoryId: uint64(req.CategoryId),
		Title:      req.Title,
		Content:    req.Content,
		Type:       uint64(req.Type),
		Sort:       uint64(req.Sort),
		StaffId:    0, // team replies
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	result, err := l.svcCtx.KfQuickReplyModel.Insert(l.ctx, reply)
	if err != nil {
		l.Logger.Errorf("insert quick reply error: %v", err)
		return nil, err
	}

	id, _ := result.LastInsertId()

	return &types.IdResponse{
		Code: 0,
		Msg:  "success",
		Data: types.IdData{Id: id},
	}, nil
}
