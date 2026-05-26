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

type LogDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLogDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LogDeleteLogic {
	return &LogDeleteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LogDeleteLogic) LogDelete(req *types.IdRequest) (resp *types.SuccessResponse, err error) {
	err = l.svcCtx.KfAdminLogModel.Delete(l.ctx, uint64(req.Id))
	if err != nil {
		if err == model.ErrNotFound {
			return &types.SuccessResponse{Code: 404, Msg: "log not found"}, nil
		}
		l.Logger.Errorf("delete log error: %v", err)
		return nil, err
	}

	return &types.SuccessResponse{Code: 0, Msg: "success"}, nil
}
