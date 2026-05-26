package admin

import (
	"context"

	"admin/internal/svc"
	"admin/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DashboardLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDashboardLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DashboardLogic {
	return &DashboardLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DashboardLogic) Dashboard() (resp *types.DashboardResponse, err error) {
	var adminCount, staffCount, onlineStaffCount int64

	if err := l.svcCtx.SqlConn.QueryRow(&adminCount,
		"SELECT COUNT(*) FROM kf_admin WHERE status = 1"); err != nil {
		l.Errorf("Dashboard count admin error: %v", err)
		return nil, err
	}

	if err := l.svcCtx.SqlConn.QueryRow(&staffCount,
		"SELECT COUNT(*) FROM kf_staff WHERE is_check = 1"); err != nil {
		l.Errorf("Dashboard count staff error: %v", err)
		return nil, err
	}

	if err := l.svcCtx.SqlConn.QueryRow(&onlineStaffCount,
		"SELECT COUNT(*) FROM kf_staff WHERE is_check = 1 AND status IN (1, 2)"); err != nil {
		l.Errorf("Dashboard count online error: %v", err)
		return nil, err
	}

	var systemEnabled string
	err = l.svcCtx.SqlConn.QueryRow(&systemEnabled,
		"SELECT value FROM kf_system_config WHERE `key` = 'kefu_system_enabled'")
	enabled := 0
	if err == nil && systemEnabled == "1" {
		enabled = 1
	}

	return &types.DashboardResponse{
		Code: 0,
		Msg:  "ok",
		Data: types.DashboardStats{
			AdminCount:      adminCount,
			StaffCount:      staffCount,
			OnlineStaffCount: onlineStaffCount,
			SystemEnabled:   enabled,
		},
	}, nil
}
