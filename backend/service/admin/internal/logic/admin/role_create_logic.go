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

type RoleCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRoleCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RoleCreateLogic {
	return &RoleCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RoleCreateLogic) RoleCreate(req *types.RoleCreateRequest) (resp *types.IdResponse, err error) {
	// Validate code uniqueness via raw SQL check
	var count int64
	err = l.svcCtx.SqlConn.QueryRow(&count,
		"SELECT COUNT(*) FROM kf_admin_role WHERE `code` = ?", req.Code)
	if err != nil {
		logx.WithContext(l.ctx).Errorw("RoleCreate code check failed", logx.Field("err", err))
		return &types.IdResponse{
			Code: 70001,
			Msg:  "创建角色失败",
		}, nil
	}
	if count > 0 {
		return &types.IdResponse{
			Code: 70001,
			Msg:  "角色编码已存在",
		}, nil
	}

	// Insert new role via model.Insert
	nowUnix := uint64(time.Now().Unix())
	role := &model.KfAdminRole{
		Name:        req.Name,
		Code:        req.Code,
		Description: req.Description,
		Status:      uint64(req.Status),
		CreatedAt:   nowUnix,
		UpdatedAt:   nowUnix,
	}

	result, err := l.svcCtx.KfAdminRoleModel.Insert(l.ctx, role)
	if err != nil {
		logx.WithContext(l.ctx).Errorw("RoleCreate Insert failed", logx.Field("err", err))
		return &types.IdResponse{
			Code: 70001,
			Msg:  "创建角色失败",
		}, nil
	}

	id, err := result.LastInsertId()
	if err != nil {
		logx.WithContext(l.ctx).Errorw("RoleCreate LastInsertId failed", logx.Field("err", err))
		return &types.IdResponse{
			Code: 70001,
			Msg:  "创建角色失败",
		}, nil
	}

	return &types.IdResponse{
		Code: 0,
		Msg:  "ok",
		Data: types.IdData{
			Id: id,
		},
	}, nil
}
