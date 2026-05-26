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

type PermissionDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPermissionDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PermissionDeleteLogic {
	return &PermissionDeleteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PermissionDeleteLogic) PermissionDelete(req *types.IdRequest) (resp *types.SuccessResponse, err error) {
	// Check if the permission has children
	var children []model.KfAdminPermission
	checkChildrenQuery := "SELECT * FROM kf_admin_permission WHERE parent_id = ?"
	err = l.svcCtx.SqlConn.QueryRows(&children, checkChildrenQuery, req.Id)
	if err != nil {
		l.Errorf("PermissionDelete check children failed: %v", err)
		return nil, err
	}
	if len(children) > 0 {
		return &types.SuccessResponse{Code: 1, Msg: "permission has children, cannot delete"}, nil
	}

	// Delete all role-permission associations for this permission
	deleteRolePermQuery := "DELETE FROM kf_admin_role_permission WHERE permission_id = ?"
	_, err = l.svcCtx.SqlConn.Exec(deleteRolePermQuery, req.Id)
	if err != nil {
		l.Errorf("PermissionDelete delete role permissions failed: %v", err)
		return nil, err
	}

	// Delete the permission itself
	err = l.svcCtx.KfAdminPermModel.Delete(l.ctx, uint64(req.Id))
	if err != nil {
		l.Errorf("PermissionDelete delete permission failed: %v", err)
		return nil, err
	}

	return &types.SuccessResponse{
		Code: 0,
		Msg:  "success",
	}, nil
}
