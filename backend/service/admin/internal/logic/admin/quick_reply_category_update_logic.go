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

type QuickReplyCategoryUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQuickReplyCategoryUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QuickReplyCategoryUpdateLogic {
	return &QuickReplyCategoryUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QuickReplyCategoryUpdateLogic) QuickReplyCategoryUpdate(req *types.QuickReplyCategoryUpdateRequest) (resp *types.SuccessResponse, err error) {
	item, err := l.svcCtx.KfQuickReplyCatModel.FindOne(l.ctx, uint64(req.Id))
	if err != nil {
		if err == model.ErrNotFound {
			return &types.SuccessResponse{Code: 404, Msg: "category not found"}, nil
		}
		l.Logger.Errorf("find category error: %v", err)
		return nil, err
	}

	item.Name = req.Name
	item.ParentId = uint64(req.ParentId)
	item.Sort = uint64(req.Sort)
	item.UpdatedAt = uint64(time.Now().Unix())

	err = l.svcCtx.KfQuickReplyCatModel.Update(l.ctx, item)
	if err != nil {
		l.Logger.Errorf("update category error: %v", err)
		return nil, err
	}

	return &types.SuccessResponse{Code: 0, Msg: "success"}, nil
}
