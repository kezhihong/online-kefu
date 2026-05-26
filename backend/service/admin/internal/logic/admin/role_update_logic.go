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

type RoleUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRoleUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RoleUpdateLogic {
	return &RoleUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RoleUpdateLogic) RoleUpdate(req *types.RoleUpdateRequest) (resp *types.SuccessResponse, err error) {
	// Find existing role
	existing, err := l.svcCtx.KfAdminRoleModel.FindOne(l.ctx, uint64(req.Id))
	if err != nil {
		if err == model.ErrNotFound {
			return &types.SuccessResponse{
				Code: 70001,
				Msg:  "角色不存在",
			}, nil
		}
		logx.WithContext(l.ctx).Errorw("RoleUpdate FindOne failed", logx.Field("err", err))
		return &types.SuccessResponse{
			Code: 70001,
			Msg:  "更新角色失败",
		}, nil
	}

	// Check code uniqueness if code is changed
	if existing.Code != req.Code {
		var count int64
		err = l.svcCtx.SqlConn.QueryRow(&count,
			"SELECT COUNT(*) FROM kf_admin_role WHERE `code` = ? AND `id` != ?", req.Code, req.Id)
		if err != nil {
			logx.WithContext(l.ctx).Errorw("RoleUpdate code check failed", logx.Field("err", err))
			return &types.SuccessResponse{
				Code: 70001,
				Msg:  "更新角色失败",
			}, nil
		}
		if count > 0 {
			return &types.SuccessResponse{
				Code: 70001,
				Msg:  "角色编码已存在",
			}, nil
		}
	}

	// Update fields
	existing.Name = req.Name
	existing.Code = req.Code
	existing.Description = req.Description
	existing.Status = uint64(req.Status)
	existing.UpdatedAt = uint64(time.Now().Unix())

	err = l.svcCtx.KfAdminRoleModel.Update(l.ctx, existing)
	if err != nil {
		logx.WithContext(l.ctx).Errorw("RoleUpdate Update failed", logx.Field("err", err))
		return &types.SuccessResponse{
			Code: 70001,
			Msg:  "更新角色失败",
		}, nil
	}

	return &types.SuccessResponse{
		Code: 0,
		Msg:  "ok",
	}, nil
}
