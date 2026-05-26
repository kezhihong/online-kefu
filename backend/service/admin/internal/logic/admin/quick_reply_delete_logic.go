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

type QuickReplyDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQuickReplyDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QuickReplyDeleteLogic {
	return &QuickReplyDeleteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QuickReplyDeleteLogic) QuickReplyDelete(req *types.IdRequest) (resp *types.SuccessResponse, err error) {
	err = l.svcCtx.KfQuickReplyModel.Delete(l.ctx, uint64(req.Id))
	if err != nil {
		if err == model.ErrNotFound {
			return &types.SuccessResponse{Code: 404, Msg: "quick reply not found"}, nil
		}
		l.Logger.Errorf("delete quick reply error: %v", err)
		return nil, err
	}

	return &types.SuccessResponse{Code: 0, Msg: "success"}, nil
}
