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

type AdminDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminDeleteLogic {
	return &AdminDeleteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminDeleteLogic) AdminDelete(req *types.IdRequest) (resp *types.SuccessResponse, err error) {
	currentAdminId, ok := l.ctx.Value("admin_id").(int64)
	if !ok {
		return &types.SuccessResponse{Code: 401, Msg: "未登录"}, nil
	}

	if req.Id == currentAdminId {
		return &types.SuccessResponse{Code: 70001, Msg: "不能删除自己"}, nil
	}

	adminId := uint64(req.Id)

	admin, err := l.svcCtx.KfAdminModel.FindOne(l.ctx, adminId)
	if err != nil {
		if err == model.ErrNotFound {
			return &types.SuccessResponse{Code: 404, Msg: "管理员不存在"}, nil
		}
		l.Errorf("AdminDelete FindOne error: %v", err)
		return nil, err
	}

	if admin.IsDelete == 1 {
		return &types.SuccessResponse{Code: 70001, Msg: "管理员已删除"}, nil
	}

	admin.IsDelete = 1
	admin.UpdatedAt = uint64(time.Now().Unix())
	err = l.svcCtx.KfAdminModel.Update(l.ctx, admin)
	if err != nil {
		l.Errorf("AdminDelete soft delete error: %v", err)
		return nil, err
	}

	return &types.SuccessResponse{Code: 0, Msg: "ok"}, nil
}
