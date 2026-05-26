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

type RoleAssignPermissionLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRoleAssignPermissionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RoleAssignPermissionLogic {
	return &RoleAssignPermissionLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RoleAssignPermissionLogic) RoleAssignPermission(req *types.RoleAssignPermissionRequest) (resp *types.SuccessResponse, err error) {
	roleId := uint64(req.RoleId)

	// Verify role exists
	_, err = l.svcCtx.KfAdminRoleModel.FindOne(l.ctx, roleId)
	if err != nil {
		if err == model.ErrNotFound {
			return &types.SuccessResponse{
				Code: 70001,
				Msg:  "角色不存在",
			}, nil
		}
		logx.WithContext(l.ctx).Errorw("RoleAssignPermission FindOne failed", logx.Field("err", err))
		return &types.SuccessResponse{
			Code: 70001,
			Msg:  "分配权限失败",
		}, nil
	}

	// Delete all existing permissions for this role
	deleteQuery := fmt.Sprintf("DELETE FROM kf_admin_role_permission WHERE `role_id` = ?")
	_, err = l.svcCtx.SqlConn.Exec(deleteQuery, roleId)
	if err != nil {
		logx.WithContext(l.ctx).Errorw("RoleAssignPermission delete existing failed", logx.Field("err", err))
		return &types.SuccessResponse{
			Code: 70001,
			Msg:  "分配权限失败",
		}, nil
	}

	// Insert new permission associations in batch
	nowUnix := uint64(time.Now().Unix())
	insertQuery := fmt.Sprintf("INSERT INTO kf_admin_role_permission (`role_id`, `permission_id`, `created_at`) VALUES (?, ?, ?)")
	for _, permId := range req.PermissionIds {
		_, err = l.svcCtx.SqlConn.Exec(insertQuery, roleId, uint64(permId), nowUnix)
		if err != nil {
			logx.WithContext(l.ctx).Errorw("RoleAssignPermission insert failed",
				logx.Field("err", err),
				logx.Field("role_id", roleId),
				logx.Field("permission_id", permId),
			)
			return &types.SuccessResponse{
				Code: 70001,
				Msg:  "分配权限失败",
			}, nil
		}
	}

	return &types.SuccessResponse{
		Code: 0,
		Msg:  "ok",
	}, nil
}
