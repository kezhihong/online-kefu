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

type AdminUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminUpdateLogic {
	return &AdminUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminUpdateLogic) AdminUpdate(req *types.AdminUpdateRequest) (resp *types.SuccessResponse, err error) {
	admin, err := l.svcCtx.KfAdminModel.FindOne(l.ctx, uint64(req.Id))
	if err != nil {
		if err == model.ErrNotFound {
			return &types.SuccessResponse{Code: 404, Msg: "管理员不存在"}, nil
		}
		l.Errorf("AdminUpdate FindOne error: %v", err)
		return nil, err

	if admin.IsDelete == 1 {
		return &types.SuccessResponse{Code: 404, Msg: "管理员不存在"}, nil
	}
	}

	// update basic fields
	admin.Name = req.Name
	admin.Avatar = req.Avatar
	admin.Phone = req.Phone
	admin.Email = req.Email
	admin.UpdatedAt = uint64(time.Now().Unix())

	// hash and update password if provided
	if req.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			l.Errorf("AdminUpdate bcrypt error: %v", err)
			return nil, err
		}
		admin.PasswordHash = string(hashedPassword)
	}

	err = l.svcCtx.KfAdminModel.Update(l.ctx, admin)
	if err != nil {
		l.Errorf("AdminUpdate Update error: %v", err)
		return nil, err
	}

	return &types.SuccessResponse{Code: 0, Msg: "success"}, nil
}
