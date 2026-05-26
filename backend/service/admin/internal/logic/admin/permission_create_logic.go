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

type PermissionCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPermissionCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PermissionCreateLogic {
	return &PermissionCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PermissionCreateLogic) PermissionCreate(req *types.PermissionCreateRequest) (resp *types.IdResponse, err error) {
	// Validate code uniqueness
	_, err = l.svcCtx.KfAdminPermModel.FindOneByCode(l.ctx, req.Code)
	if err == nil {
		return &types.IdResponse{Code: 1, Msg: "permission code already exists"}, nil
	}
	if err != model.ErrNotFound {
		l.Errorf("PermissionCreate check code failed: %v", err)
		return nil, err
	}

	now := uint64(time.Now().Unix())
	data := &model.KfAdminPermission{
		Name:      req.Name,
		Code:      req.Code,
		ParentId:  uint64(req.ParentId),
		Sort:      uint64(req.Sort),
		Type:      uint64(req.Type),
		Path:      req.Path,
		Component: req.Component,
		Icon:      req.Icon,
		Hidden:    uint64(req.Hidden),
		Status:    1,
		CreatedAt: now,
		UpdatedAt: now,
	}

	result, err := l.svcCtx.KfAdminPermModel.Insert(l.ctx, data)
	if err != nil {
		l.Errorf("PermissionCreate insert failed: %v", err)
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		l.Errorf("PermissionCreate get last insert id failed: %v", err)
		return nil, err
	}

	return &types.IdResponse{
		Code: 0,
		Msg:  "success",
		Data: types.IdData{Id: id},
	}, nil
}
