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

type WorkOrderCloseLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewWorkOrderCloseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *WorkOrderCloseLogic {
	return &WorkOrderCloseLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *WorkOrderCloseLogic) WorkOrderClose(req *types.IdRequest) (resp *types.SuccessResponse, err error) {
	item, err := l.svcCtx.KfWorkOrderModel.FindOne(l.ctx, uint64(req.Id))
	if err != nil {
		if err == model.ErrNotFound {
			return &types.SuccessResponse{Code: 404, Msg: "work order not found"}, nil
		}
		l.Logger.Errorf("find work order error: %v", err)
		return nil, err
	}

	item.Status = 3 // closed
	item.ClosedAt = uint64(time.Now().Unix())
	item.UpdatedAt = uint64(time.Now().Unix())

	err = l.svcCtx.KfWorkOrderModel.Update(l.ctx, item)
	if err != nil {
		l.Logger.Errorf("close work order error: %v", err)
		return nil, err
	}

	return &types.SuccessResponse{Code: 0, Msg: "success"}, nil
}
