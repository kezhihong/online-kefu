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

type QuickReplyUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQuickReplyUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QuickReplyUpdateLogic {
	return &QuickReplyUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QuickReplyUpdateLogic) QuickReplyUpdate(req *types.QuickReplyUpdateRequest) (resp *types.SuccessResponse, err error) {
	item, err := l.svcCtx.KfQuickReplyModel.FindOne(l.ctx, uint64(req.Id))
	if err != nil {
		if err == model.ErrNotFound {
			return &types.SuccessResponse{Code: 404, Msg: "quick reply not found"}, nil
		}
		l.Logger.Errorf("find quick reply error: %v", err)
		return nil, err
	}

	item.CategoryId = uint64(req.CategoryId)
	item.Title = req.Title
	item.Content = req.Content
	item.Type = uint64(req.Type)
	item.Sort = uint64(req.Sort)
	item.UpdatedAt = uint64(time.Now().Unix())

	err = l.svcCtx.KfQuickReplyModel.Update(l.ctx, item)
	if err != nil {
		l.Logger.Errorf("update quick reply error: %v", err)
		return nil, err
	}

	return &types.SuccessResponse{Code: 0, Msg: "success"}, nil
}
