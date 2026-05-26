// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package admin

import (
	"context"
	"fmt"

	"admin/internal/model"
	"admin/internal/svc"
	"admin/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type RoleDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRoleDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RoleDetailLogic {
	return &RoleDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RoleDetailLogic) RoleDetail(req *types.IdRequest) (resp *types.RoleDetailResponse, err error) {
	role, err := l.svcCtx.KfAdminRoleModel.FindOne(l.ctx, uint64(req.Id))
	if err != nil {
		if err == model.ErrNotFound {
			return &types.RoleDetailResponse{
				Code: 70001,
				Msg:  "角色不存在",
			}, nil
		}
		logx.WithContext(l.ctx).Errorw("RoleDetail FindOne failed", logx.Field("err", err))
		return &types.RoleDetailResponse{
			Code: 70001,
			Msg:  "查询角色失败",
		}, nil
	}

	// Query assigned permission IDs
	type permRow struct {
		PermissionId uint64 `db:"permission_id"`
	}
	var permRows []permRow
	permQuery := fmt.Sprintf("SELECT `permission_id` FROM kf_admin_role_permission WHERE `role_id` = ?")
	if err := l.svcCtx.SqlConn.QueryRows(&permRows, permQuery, role.Id); err != nil {
		logx.WithContext(l.ctx).Errorw("RoleDetail query permissions failed", logx.Field("err", err))
	}
	permIds := make([]int64, 0, len(permRows))
	for _, row := range permRows {
		permIds = append(permIds, int64(row.PermissionId))
	}

	return &types.RoleDetailResponse{
		Code: 0,
		Msg:  "ok",
		Data: types.RoleInfo{
			Id:            int64(role.Id),
			Name:          role.Name,
			Code:          role.Code,
			Description:   role.Description,
			Status:        int(role.Status),
			CreatedAt:     int64(role.CreatedAt),
			PermissionIds: permIds,
		},
	}, nil
}
