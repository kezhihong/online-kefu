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

type AdminEnableAgentLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminEnableAgentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminEnableAgentLogic {
	return &AdminEnableAgentLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminEnableAgentLogic) AdminEnableAgent(req *types.AdminEnableAgentRequest) (resp *types.SuccessResponse, err error) {
	admin, err := l.svcCtx.KfAdminModel.FindOne(l.ctx, uint64(req.AdminId))
	if err != nil {
		logx.WithContext(l.ctx).Errorw("enable_agent find admin failed", logx.Field("err", err), logx.Field("admin_id", req.AdminId))
		return nil, err

	if admin.IsDelete == 1 {
		logx.WithContext(l.ctx).Errorw("enable_agent admin is deleted", logx.Field("admin_id", req.AdminId))
		return &types.SuccessResponse{Code: 404, Msg: "管理员不存在"}, nil
	}
	}

	now := uint64(time.Now().Unix())

	if req.Enabled == 1 {
		// 开启坐席：已有 staff_id 则启用旧数据，否则新建
		if admin.StaffId > 0 {
			staff, err := l.svcCtx.KfStaffModel.FindOne(l.ctx, admin.StaffId)
			if err != nil && err != model.ErrNotFound {
				logx.WithContext(l.ctx).Errorw("enable_agent find staff failed", logx.Field("err", err), logx.Field("staff_id", admin.StaffId))
				return nil, err
			}
			if staff != nil {
				staff.IsCheck = 1
				staff.UpdatedAt = now
				if err := l.svcCtx.KfStaffModel.Update(l.ctx, staff); err != nil {
					logx.WithContext(l.ctx).Errorw("enable_agent update staff failed", logx.Field("err", err))
					return nil, err
				}
				return &types.SuccessResponse{Code: 0, Msg: "ok"}, nil
			}
		}

		// 无 staff 记录，新建并关联
		var maxStaffId uint64
		if err := l.svcCtx.SqlConn.QueryRow(&maxStaffId, "SELECT COALESCE(MAX(staff_id), 0) FROM kf_staff"); err != nil {
			logx.WithContext(l.ctx).Errorw("enable_agent get max staff_id failed", logx.Field("err", err))
			return nil, err
		}

		staff := &model.KfStaff{
			StaffName: admin.Name,
			StaffNo:   fmt.Sprintf("KF%d", maxStaffId+1),
			Status:    0,
			MaxServe:  5,
			IsCheck:   1,
			CreatedAt: now,
			UpdatedAt: now,
		}

		result, err := l.svcCtx.KfStaffModel.Insert(l.ctx, staff)
		if err != nil {
			logx.WithContext(l.ctx).Errorw("enable_agent insert staff failed", logx.Field("err", err))
			return nil, err
		}

		newStaffId, _ := result.LastInsertId()
		admin.StaffId = uint64(newStaffId)
		admin.UpdatedAt = now
		if err := l.svcCtx.KfAdminModel.Update(l.ctx, admin); err != nil {
			logx.WithContext(l.ctx).Errorw("enable_agent update admin staff_id failed", logx.Field("err", err))
			return nil, err
		}
	} else {
		// 关闭坐席：禁用 staff 记录
		if admin.StaffId > 0 {
			staff, err := l.svcCtx.KfStaffModel.FindOne(l.ctx, admin.StaffId)
			if err != nil && err != model.ErrNotFound {
				logx.WithContext(l.ctx).Errorw("enable_agent find staff failed", logx.Field("err", err), logx.Field("staff_id", admin.StaffId))
				return nil, err
			}
			if staff != nil {
				staff.IsCheck = 0
				staff.UpdatedAt = now
				if err := l.svcCtx.KfStaffModel.Update(l.ctx, staff); err != nil {
					logx.WithContext(l.ctx).Errorw("enable_agent disable staff failed", logx.Field("err", err))
					return nil, err
				}
			}
		}
	}

	return &types.SuccessResponse{Code: 0, Msg: "ok"}, nil
}
