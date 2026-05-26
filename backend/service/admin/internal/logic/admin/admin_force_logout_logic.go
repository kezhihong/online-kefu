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

type AdminForceLogoutLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminForceLogoutLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminForceLogoutLogic {
	return &AdminForceLogoutLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminForceLogoutLogic) AdminForceLogout(req *types.AdminForceLogoutRequest) (resp *types.SuccessResponse, err error) {
	admin, err := l.svcCtx.KfAdminModel.FindOne(l.ctx, uint64(req.AdminId))
	if err != nil {
		if err == model.ErrNotFound {
			return &types.SuccessResponse{Code: 404, Msg: "管理员不存在"}, nil
		}
		l.Errorf("AdminForceLogout FindOne error: %v", err)
		return nil, err

	if admin.IsDelete == 1 {
		return &types.SuccessResponse{Code: 404, Msg: "管理员不存在"}, nil
	}
	}

	admin.TokenVersion++
	admin.UpdatedAt = uint64(time.Now().Unix())

	err = l.svcCtx.KfAdminModel.Update(l.ctx, admin)
	if err != nil {
		l.Errorf("AdminForceLogout Update error: %v", err)
		return nil, err
	}

	return &types.SuccessResponse{Code: 0, Msg: "success"}, nil
}
