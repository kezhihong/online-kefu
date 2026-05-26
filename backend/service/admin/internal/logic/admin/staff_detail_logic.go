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

type StaffDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewStaffDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *StaffDetailLogic {
	return &StaffDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *StaffDetailLogic) StaffDetail(req *types.IdRequest) (resp *types.StaffDetailResponse, err error) {
	staff, err := l.svcCtx.KfStaffModel.FindOne(l.ctx, uint64(req.Id))
	if err != nil {
		if err == model.ErrNotFound {
			return nil, err
		}
		logx.WithContext(l.ctx).Errorw("staff_detail find failed", logx.Field("err", err), logx.Field("staff_id", req.Id))
		return nil, err
	}

	return &types.StaffDetailResponse{
		Code: 0,
		Msg:  "ok",
		Data: types.StaffInfo{
			StaffId:       int64(staff.StaffId),
			StaffName:     staff.StaffName,
			StaffNo:       staff.StaffNo,
			Avatar:        staff.Avatar,
			Phone:         staff.Phone,
			Status:        int(staff.Status),
			MaxServe:      int(staff.MaxServe),
			CurrentServe:  int(staff.CurrentServe),
			IsCheck:       int(staff.IsCheck),
			LastLoginTime: int64(staff.LastLoginTime),
			CreatedAt:     int64(staff.CreatedAt),
		},
	}, nil
}
