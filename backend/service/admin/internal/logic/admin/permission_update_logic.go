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

type PermissionUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPermissionUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PermissionUpdateLogic {
	return &PermissionUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PermissionUpdateLogic) PermissionUpdate(req *types.PermissionUpdateRequest) (resp *types.SuccessResponse, err error) {
	// Find existing permission
	perm, err := l.svcCtx.KfAdminPermModel.FindOne(l.ctx, uint64(req.Id))
	if err != nil {
		if err == model.ErrNotFound {
			return &types.SuccessResponse{Code: 1, Msg: "permission not found"}, nil
		}
		l.Errorf("PermissionUpdate find permission failed: %v", err)
		return nil, err
	}

	// Update fields
	perm.Name = req.Name
	perm.Code = req.Code
	perm.ParentId = uint64(req.ParentId)
	perm.Sort = uint64(req.Sort)
	perm.Type = uint64(req.Type)
	perm.Path = req.Path
	perm.Component = req.Component
	perm.Icon = req.Icon
	perm.Hidden = uint64(req.Hidden)
	perm.Status = uint64(req.Status)
	perm.UpdatedAt = uint64(time.Now().Unix())

	err = l.svcCtx.KfAdminPermModel.Update(l.ctx, perm)
	if err != nil {
		l.Errorf("PermissionUpdate update failed: %v", err)
		return nil, err
	}

	return &types.SuccessResponse{
		Code: 0,
		Msg:  "success",
	}, nil
}
