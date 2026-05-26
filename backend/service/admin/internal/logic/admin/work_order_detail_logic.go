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

type WorkOrderDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewWorkOrderDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *WorkOrderDetailLogic {
	return &WorkOrderDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *WorkOrderDetailLogic) WorkOrderDetail(req *types.IdRequest) (resp *types.WorkOrderDetailResponse, err error) {
	item, err := l.svcCtx.KfWorkOrderModel.FindOne(l.ctx, uint64(req.Id))
	if err != nil {
		if err == model.ErrNotFound {
			return &types.WorkOrderDetailResponse{Code: 404, Msg: "work order not found"}, nil
		}
		l.Logger.Errorf("find work order error: %v", err)
		return nil, err
	}

	return &types.WorkOrderDetailResponse{
		Code: 0,
		Msg:  "success",
		Data: types.WorkOrderInfo{
			Id:          int64(item.Id),
			OrderNo:     item.OrderNo,
			Title:       item.Title,
			Description: item.Description,
			SessionId:   int64(item.SessionId),
			VisitorId:   int64(item.VisitorId),
			StaffId:     int64(item.StaffId),
			Status:      int(item.Status),
			Priority:    int(item.Priority),
			AssigneeId:  int64(item.AssigneeId),
			Department:  item.Department,
			CreatedAt:   int64(item.CreatedAt),
			UpdatedAt:   int64(item.UpdatedAt),
		},
	}, nil
}
