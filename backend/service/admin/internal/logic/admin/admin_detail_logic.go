// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package admin

import (
	"context"

	"admin/internal/model"
	"admin/internal/svc"
	"admin/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminDetailLogic {
	return &AdminDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminDetailLogic) AdminDetail(req *types.IdRequest) (resp *types.AdminDetailResponse, err error) {
	admin, err := l.svcCtx.KfAdminModel.FindOne(l.ctx, uint64(req.Id))
	if err != nil {
		if err == model.ErrNotFound {
			return &types.AdminDetailResponse{Code: 404, Msg: "管理员不存在"}, nil
		}
		l.Errorf("AdminDetail FindOne error: %v", err)
		return nil, err

	if admin.IsDelete == 1 {
		return &types.AdminDetailResponse{Code: 404, Msg: "管理员不存在"}, nil
	}
	}

	// query roles
	roles, err := l.queryRoles(uint64(req.Id))
	if err != nil {
		l.Errorf("AdminDetail queryRoles error: %v", err)
		return nil, err
	}

	isAgent := 0
	if admin.StaffId > 0 {
		staff, err := l.svcCtx.KfStaffModel.FindOne(l.ctx, admin.StaffId)
		if err == nil && staff.IsCheck == 1 {
			isAgent = 1
		}
	}

	return &types.AdminDetailResponse{
		Code: 0,
		Msg:  "success",
		Data: types.AdminInfo{
			Id:           int64(admin.Id),
			Account:      admin.Account,
			Name:         admin.Name,
			Avatar:       admin.Avatar,
			Phone:        admin.Phone,
			Email:        admin.Email,
			StaffId:      int64(admin.StaffId),
			IsAgent:      isAgent,
			Status:       int(admin.Status),
			TokenVersion: int(admin.TokenVersion),
			CreatedAt:    int64(admin.CreatedAt),
			UpdatedAt:    int64(admin.UpdatedAt),
			Roles:        roles,
		},
	}, nil
}

func (l *AdminDetailLogic) queryRoles(adminId uint64) ([]types.RoleInfo, error) {
	query := `SELECT r.id, r.name, r.code, r.description, r.status, r.created_at
		FROM kf_admin_role r
		INNER JOIN kf_admin_user_role ur ON r.id = ur.role_id
		WHERE ur.admin_id = ?`

	type roleRow struct {
		Id          uint64 `db:"id"`
		Name        string `db:"name"`
		Code        string `db:"code"`
		Description string `db:"description"`
		Status      uint64 `db:"status"`
		CreatedAt   uint64 `db:"created_at"`
	}

	var rows []roleRow
	err := l.svcCtx.SqlConn.QueryRows(&rows, query, adminId)
	if err != nil {
		return nil, err
	}

	roles := make([]types.RoleInfo, 0, len(rows))
	for _, row := range rows {
		roles = append(roles, types.RoleInfo{
			Id:          int64(row.Id),
			Name:        row.Name,
			Code:        row.Code,
			Description: row.Description,
			Status:      int(row.Status),
			CreatedAt:   int64(row.CreatedAt),
		})
	}

	return roles, nil
}
