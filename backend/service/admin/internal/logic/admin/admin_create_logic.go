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
	"golang.org/x/crypto/bcrypt"
)

type AdminCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminCreateLogic {
	return &AdminCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminCreateLogic) AdminCreate(req *types.AdminCreateRequest) (resp *types.IdResponse, err error) {
	// validate account uniqueness
	existing, err := l.svcCtx.KfAdminModel.FindOneByAccount(l.ctx, req.Account)
	if err != nil && err != model.ErrNotFound {
		l.Errorf("AdminCreate FindOneByAccount error: %v", err)
		return nil, err
	}
	if existing != nil {
		return &types.IdResponse{Code: 400, Msg: "账号已存在"}, nil
	}

	// default status
	status := req.Status
	if status == 0 {
		status = 1
	}

	// hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		l.Errorf("AdminCreate bcrypt error: %v", err)
		return nil, err
	}

	now := uint64(time.Now().Unix())

	admin := &model.KfAdmin{
		Account:      req.Account,
		PasswordHash: string(hashedPassword),
		Name:         req.Name,
		Avatar:       req.Avatar,
		Phone:        req.Phone,
		Email:        req.Email,
		StaffId:      0,
		Status:       uint64(status),
		TokenVersion: 0,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	result, err := l.svcCtx.KfAdminModel.Insert(l.ctx, admin)
	if err != nil {
		l.Errorf("AdminCreate Insert error: %v", err)
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		l.Errorf("AdminCreate LastInsertId error: %v", err)
		return nil, err
	}

	// insert role associations
	if len(req.RoleIds) > 0 {
		for _, roleId := range req.RoleIds {
			userRole := &model.KfAdminUserRole{
				AdminId:   uint64(id),
				RoleId:    uint64(roleId),
				CreatedAt: now,
			}
			_, err := l.svcCtx.KfAdminUserRoleModel.Insert(l.ctx, userRole)
			if err != nil {
				l.Errorf("AdminCreate insert user_role error: admin_id=%d role_id=%d err=%v", id, roleId, err)
				return nil, err
			}
		}
	}

	return &types.IdResponse{
		Code: 0,
		Msg:  "success",
		Data: types.IdData{Id: id},
	}, nil
}
