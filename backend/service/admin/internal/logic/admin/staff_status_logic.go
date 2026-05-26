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

type StaffStatusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewStaffStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *StaffStatusLogic {
	return &StaffStatusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *StaffStatusLogic) StaffStatus(req *types.StaffStatusRequest) (resp *types.SuccessResponse, err error) {
	staff, err := l.svcCtx.KfStaffModel.FindOne(l.ctx, uint64(req.StaffId))
	if err != nil {
		if err == model.ErrNotFound {
			return nil, err
		}
		logx.WithContext(l.ctx).Errorw("staff_status find failed", logx.Field("err", err), logx.Field("staff_id", req.StaffId))
		return nil, err
	}

	staff.IsCheck = uint64(req.IsCheck)
	staff.UpdatedAt = uint64(time.Now().Unix())

	if err := l.svcCtx.KfStaffModel.Update(l.ctx, staff); err != nil {
		logx.WithContext(l.ctx).Errorw("staff_status update failed", logx.Field("err", err))
		return nil, err
	}

	return &types.SuccessResponse{
		Code: 0,
		Msg:  "ok",
	}, nil
}
