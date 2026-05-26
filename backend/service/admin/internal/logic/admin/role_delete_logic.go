// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package admin

import (
	"context"
	"fmt"

	"admin/internal/model"
	"admin/internal/svc"
	"admin/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type RoleDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRoleDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RoleDeleteLogic {
	return &RoleDeleteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RoleDeleteLogic) RoleDelete(req *types.IdRequest) (resp *types.SuccessResponse, err error) {
	// Find existing role to check its code
	existing, err := l.svcCtx.KfAdminRoleModel.FindOne(l.ctx, uint64(req.Id))
	if err != nil {
		if err == model.ErrNotFound {
			return &types.SuccessResponse{
				Code: 70001,
				Msg:  "角色不存在",
			}, nil
		}
		logx.WithContext(l.ctx).Errorw("RoleDelete FindOne failed", logx.Field("err", err))
		return &types.SuccessResponse{
			Code: 70001,
			Msg:  "删除角色失败",
		}, nil
	}

	// Prevent deletion of super_admin role
	if existing.Code == "super_admin" {
		return &types.SuccessResponse{
			Code: 70001,
			Msg:  "超级管理员角色不可删除",
		}, nil
	}

	roleId := uint64(req.Id)

	// Delete all entries in kf_admin_role_permission WHERE role_id = ?
	deletePermQuery := fmt.Sprintf("DELETE FROM kf_admin_role_permission WHERE `role_id` = ?")
	_, err = l.svcCtx.SqlConn.Exec(deletePermQuery, roleId)
	if err != nil {
		logx.WithContext(l.ctx).Errorw("RoleDelete delete permissions failed", logx.Field("err", err))
		return &types.SuccessResponse{
			Code: 70001,
			Msg:  "删除角色失败",
		}, nil
	}

	// Delete all entries in kf_admin_user_role WHERE role_id = ?
	deleteUserRoleQuery := fmt.Sprintf("DELETE FROM kf_admin_user_role WHERE `role_id` = ?")
	_, err = l.svcCtx.SqlConn.Exec(deleteUserRoleQuery, roleId)
	if err != nil {
		logx.WithContext(l.ctx).Errorw("RoleDelete delete user roles failed", logx.Field("err", err))
		return &types.SuccessResponse{
			Code: 70001,
			Msg:  "删除角色失败",
		}, nil
	}

	// Delete role from kf_admin_role
	err = l.svcCtx.KfAdminRoleModel.Delete(l.ctx, roleId)
	if err != nil {
		logx.WithContext(l.ctx).Errorw("RoleDelete delete role failed", logx.Field("err", err))
		return &types.SuccessResponse{
			Code: 70001,
			Msg:  "删除角色失败",
		}, nil
	}

	return &types.SuccessResponse{
		Code: 0,
		Msg:  "ok",
	}, nil
}
