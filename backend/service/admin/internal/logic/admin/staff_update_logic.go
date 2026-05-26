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

type StaffUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewStaffUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *StaffUpdateLogic {
	return &StaffUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *StaffUpdateLogic) StaffUpdate(req *types.StaffUpdateRequest) (resp *types.SuccessResponse, err error) {
	staff, err := l.svcCtx.KfStaffModel.FindOne(l.ctx, uint64(req.StaffId))
	if err != nil {
		if err == model.ErrNotFound {
			return nil, err
		}
		logx.WithContext(l.ctx).Errorw("staff_update find failed", logx.Field("err", err), logx.Field("staff_id", req.StaffId))
		return nil, err
	}

	// update fields
	staff.StaffName = req.StaffName
	if req.StaffNo != "" {
		staff.StaffNo = req.StaffNo
	}
	staff.MaxServe = uint64(req.MaxServe)
	if req.Avatar != "" {
		staff.Avatar = req.Avatar
	}
	if req.Phone != "" {
		staff.Phone = req.Phone
	}
	staff.UpdatedAt = uint64(time.Now().Unix())

	if err := l.svcCtx.KfStaffModel.Update(l.ctx, staff); err != nil {
		logx.WithContext(l.ctx).Errorw("staff_update update failed", logx.Field("err", err))
		return nil, err
	}

	return &types.SuccessResponse{
		Code: 0,
		Msg:  "ok",
	}, nil
}
