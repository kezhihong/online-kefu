// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package admin

import (
	"context"
	"fmt"
	"time"

	"admin/internal/model"
	"admin/internal/svc"
	"admin/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type StaffCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewStaffCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *StaffCreateLogic {
	return &StaffCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *StaffCreateLogic) StaffCreate(req *types.StaffCreateRequest) (resp *types.IdResponse, err error) {
	// auto-generate staff_no if empty
	staffNo := req.StaffNo
	if staffNo == "" {
		var maxStaffId uint64
		countQuery := "SELECT COALESCE(MAX(staff_id), 0) FROM kf_staff"
		if err := l.svcCtx.SqlConn.QueryRow(&maxStaffId, countQuery); err != nil {
			logx.WithContext(l.ctx).Errorw("staff_create get max staff_id failed", logx.Field("err", err))
			return nil, err
		}
		staffNo = fmt.Sprintf("KF%d", maxStaffId+1)
	}

	now := uint64(time.Now().Unix())

	staff := &model.KfStaff{
		StaffName:    req.StaffName,
		StaffNo:      staffNo,
		Avatar:       req.Avatar,
		Phone:        req.Phone,
		Status:       0,
		MaxServe:     uint64(req.MaxServe),
		CurrentServe: 0,
		IsCheck:      uint64(req.IsCheck),
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	result, err := l.svcCtx.KfStaffModel.Insert(l.ctx, staff)
	if err != nil {
		logx.WithContext(l.ctx).Errorw("staff_create insert failed", logx.Field("err", err))
		return nil, err
	}

	staffId, _ := result.LastInsertId()

	return &types.IdResponse{
		Code: 0,
		Msg:  "ok",
		Data: types.IdData{
			Id: staffId,
		},
	}, nil
}
