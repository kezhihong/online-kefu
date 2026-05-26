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

type WorkOrderAssignLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewWorkOrderAssignLogic(ctx context.Context, svcCtx *svc.ServiceContext) *WorkOrderAssignLogic {
	return &WorkOrderAssignLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *WorkOrderAssignLogic) WorkOrderAssign(req *types.WorkOrderAssignRequest) (resp *types.SuccessResponse, err error) {
	item, err := l.svcCtx.KfWorkOrderModel.FindOne(l.ctx, uint64(req.Id))
	if err != nil {
		if err == model.ErrNotFound {
			return &types.SuccessResponse{Code: 404, Msg: "work order not found"}, nil
		}
		l.Logger.Errorf("find work order error: %v", err)
		return nil, err
	}

	item.AssigneeId = uint64(req.AssigneeId)
	item.Department = req.Department
	item.UpdatedAt = uint64(time.Now().Unix())

	err = l.svcCtx.KfWorkOrderModel.Update(l.ctx, item)
	if err != nil {
		l.Logger.Errorf("update work order assign error: %v", err)
		return nil, err
	}

	return &types.SuccessResponse{Code: 0, Msg: "success"}, nil
}
