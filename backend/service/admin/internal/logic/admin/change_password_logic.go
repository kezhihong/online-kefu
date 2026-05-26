package admin

import (
	"context"
	"time"

	"admin/internal/svc"
	"admin/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/crypto/bcrypt"
)

type ChangePasswordLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewChangePasswordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChangePasswordLogic {
	return &ChangePasswordLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ChangePasswordLogic) ChangePassword(req *types.ChangePasswordRequest) (resp *types.SuccessResponse, err error) {
	if req.OldPassword == "" || req.NewPassword == "" {
		return &types.SuccessResponse{Code: 70004, Msg: "密码不能为空"}, nil
	}
	if len(req.NewPassword) < 8 || len(req.NewPassword) > 32 {
		return &types.SuccessResponse{Code: 70004, Msg: "新密码长度需在 8-32 位之间"}, nil
	}

	adminId, ok := l.ctx.Value("admin_id").(int64)
	if !ok || adminId == 0 {
		return &types.SuccessResponse{Code: 70005, Msg: "未登录"}, nil
	}

	admin, err := l.svcCtx.KfAdminModel.FindOne(l.ctx, uint64(adminId))
	if err != nil {
		l.Errorf("ChangePassword FindOne error: %v", err)
		return nil, err

	if admin.IsDelete == 1 {
		return &types.SuccessResponse{Code: 70006, Msg: "账号异常"}, nil
	}
	}

	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(req.OldPassword)); err != nil {
		return &types.SuccessResponse{Code: 70006, Msg: "旧密码错误"}, nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		l.Errorf("ChangePassword bcrypt error: %v", err)
		return nil, err
	}

	admin.PasswordHash = string(hash)
	admin.UpdatedAt = uint64(time.Now().Unix())
	if err := l.svcCtx.KfAdminModel.Update(l.ctx, admin); err != nil {
		l.Errorf("ChangePassword Update error: %v", err)
		return nil, err
	}

	return &types.SuccessResponse{Code: 0, Msg: "ok"}, nil
}
