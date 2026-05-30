package admin

import (
	"context"
	"time"

	"admin/internal/model"
	"admin/internal/svc"
	"admin/internal/types"

	"github.com/golang-jwt/jwt/v4"
	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/crypto/bcrypt"
)

type LoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LoginLogic) Login(req *types.LoginRequest) (resp *types.LoginResponse, err error) {
	if req.Account == "" || req.Password == "" {
		return &types.LoginResponse{Code: 70001, Msg: "账号和密码不能为空"}, nil
	}

	admin, err := l.svcCtx.KfAdminModel.FindOneByAccount(l.ctx, req.Account)
	if err != nil {
		if err == model.ErrNotFound {
			l.logLogin(nil, 0, req.Account, "账号不存在", false)
			return &types.LoginResponse{Code: 70002, Msg: "账号或密码错误"}, nil
		}
		l.Errorf("Login FindOneByAccount error: %v", err)
		return nil, err
	}

	if admin.Status != 1 {
		l.logLogin(admin, admin.Id, req.Account, "账号已被禁用", false)
		return &types.LoginResponse{Code: 70003, Msg: "账号已被禁用，请联系管理员"}, nil
	}

		if admin.IsDelete == 1 {
			l.logLogin(admin, admin.Id, req.Account, "账号已删除", false)
			return &types.LoginResponse{Code: 70002, Msg: "账号或密码错误"}, nil
		}

	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(req.Password)); err != nil {
		l.logLogin(admin, admin.Id, req.Account, "密码错误", false)
		return &types.LoginResponse{Code: 70002, Msg: "账号或密码错误"}, nil
	}

	now := time.Now()
	expire := time.Duration(l.svcCtx.Config.JWT.Expire) * time.Second

	claims := &jwt.MapClaims{
		"admin_id":      admin.Id,
		"account":       admin.Account,
		"token_version": admin.TokenVersion,
		"exp":           now.Add(expire).Unix(),
		"iat":           now.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := token.SignedString([]byte(l.svcCtx.Config.JWT.Secret))
	if err != nil {
		l.Errorf("Login SignToken error: %v", err)
		return nil, err
	}

	// Query permissions for this admin
	perms, err := l.svcCtx.KfAdminModel.FindPermissions(l.ctx, admin.Id)
	if err != nil {
		l.Errorf("Login FindPermissions error: %v", err)
		perms = []string{}
	}

	l.logLogin(admin, admin.Id, req.Account, "登录成功", true)

	// Check if admin is also an agent
	var isAgent int
	var staffId int64
	if admin.StaffId > 0 {
		staff, err := l.svcCtx.KfStaffModel.FindOne(l.ctx, admin.StaffId)
		if err == nil && staff != nil && staff.IsCheck == 1 {
			isAgent = 1
			staffId = int64(staff.StaffId)
		}
	}

	return &types.LoginResponse{
		Code: 0,
		Msg:  "ok",
		Data: types.LoginData{
			Token:       tokenStr,
			AdminId:     int64(admin.Id),
			Account:     admin.Account,
			Name:        admin.Name,
			Avatar:      admin.Avatar,
			StaffId:     staffId,
			IsAgent:     isAgent,
			Permissions: perms,
		},
	}, nil
}

func (l *LoginLogic) logLogin(admin *model.KfAdmin, adminId uint64, account, desc string, success bool) {
	status := uint64(1)
	if !success {
		status = 0
	}
	log := &model.KfAdminLog{
		AdminId:     adminId,
		LogAction:   "POST /api/v1/admin/login",
		LogMethod:   "POST",
		RequestUrl:  "/api/v1/admin/login",
		RequestData: `{"account":"` + account + `","password":"***"}`,
		Description: desc,
		LogStatus:   status,
		CreatedIp:   "",
		BrowserType: "",
		CreatedAt:   uint64(time.Now().Unix()),
	}
	_, _ = l.svcCtx.KfAdminLogModel.Insert(l.ctx, log)
}
