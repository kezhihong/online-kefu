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

type AdminAssignRoleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminAssignRoleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminAssignRoleLogic {
	return &AdminAssignRoleLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// AdminAssignRoleLogic handles the logic for assigning roles to an admin user
func (l *AdminAssignRoleLogic) AdminAssignRole(req *types.AdminAssignRoleRequest) (resp *types.SuccessResponse, err error) {
	// Convert admin ID from request to uint64
	adminId := uint64(req.AdminId)

	// Verify admin exists in the database
	admin, err := l.svcCtx.KfAdminModel.FindOne(l.ctx, adminId)
	if err != nil {
		if err == model.ErrNotFound {
			// Return error if admin is not found
			return &types.SuccessResponse{
				Code: 70001,
				Msg:  "管理员不存在",
			}, nil
		}
		// Log database error and return failure response
		logx.WithContext(l.ctx).Errorw("AdminAssignRole FindOne failed", logx.Field("err", err))
		return &types.SuccessResponse{
			Code: 70001,
			Msg:  "分配角色失败",
		}, nil
	}

	// Check if admin has been deleted
	if admin.IsDelete == 1 {
		return &types.SuccessResponse{Code: 70001, Msg: "管理员不存在"}, nil
	}

	// Delete all existing role assignments for this admin
	deleteQuery := fmt.Sprintf("DELETE FROM kf_admin_user_role WHERE `admin_id` = ?")
	_, err = l.svcCtx.SqlConn.Exec(deleteQuery, adminId)
	if err != nil {
		// Log error if deletion fails
		logx.WithContext(l.ctx).Errorw("AdminAssignRole delete existing failed", logx.Field("err", err))
		return &types.SuccessResponse{
			Code: 70001,
			Msg:  "分配角色失败",
		}, nil
	}

	// Insert new role assignments in batch
	nowUnix := uint64(time.Now().Unix()) // Get current Unix timestamp
	insertQuery := fmt.Sprintf("INSERT INTO kf_admin_user_role (`admin_id`, `role_id`, `created_at`) VALUES (?, ?, ?)")
	// Iterate through role IDs from request and insert them
	for _, roleId := range req.RoleIds {
		_, err = l.svcCtx.SqlConn.Exec(insertQuery, adminId, uint64(roleId), nowUnix)
		if err != nil {
			// Log error if insertion fails
			logx.WithContext(l.ctx).Errorw("AdminAssignRole insert failed",
				logx.Field("err", err),
				logx.Field("admin_id", adminId),
				logx.Field("role_id", roleId),
			)
			return &types.SuccessResponse{
				Code: 70001,
				Msg:  "分配角色失败",
			}, nil
		}
	}

	// Return success response if all operations completed successfully
	return &types.SuccessResponse{
		Code: 0,
		Msg:  "ok",
	}, nil
}
