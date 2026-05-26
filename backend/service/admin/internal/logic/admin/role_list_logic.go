// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package admin

import (
	"context"
	"fmt"
	"strings"

	"admin/internal/model"
	"admin/internal/svc"
	"admin/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type RoleListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRoleListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RoleListLogic {
	return &RoleListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RoleListLogic) RoleList(req *types.RoleListRequest) (resp *types.RoleListResponse, err error) {
	var conditions []string
	var args []interface{}

	if req.Status != -1 {
		conditions = append(conditions, "`status` = ?")
		args = append(args, req.Status)
	}
	if req.Keyword != "" {
		conditions = append(conditions, "(`name` LIKE ? OR `code` LIKE ?)")
		keyword := "%" + req.Keyword + "%"
		args = append(args, keyword, keyword)
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM kf_admin_role%s", whereClause)
	var total int64
	err = l.svcCtx.SqlConn.QueryRow(&total, countQuery, args...)
	if err != nil {
		logx.WithContext(l.ctx).Errorw("RoleList count query failed", logx.Field("err", err))
		return &types.RoleListResponse{
			Code: 70001,
			Msg:  "查询角色列表失败",
		}, nil
	}

	// Query list with pagination
	offset := (req.Page - 1) * req.PageSize
	listQuery := fmt.Sprintf("SELECT * FROM kf_admin_role%s ORDER BY `id` DESC LIMIT ? OFFSET ?", whereClause)
	queryArgs := make([]interface{}, len(args))
	copy(queryArgs, args)
	queryArgs = append(queryArgs, req.PageSize, offset)

	var rawRoles []model.KfAdminRole
	err = l.svcCtx.SqlConn.QueryRows(&rawRoles, listQuery, queryArgs...)
	if err != nil {
		logx.WithContext(l.ctx).Errorw("RoleList query failed", logx.Field("err", err))
		return &types.RoleListResponse{
			Code: 70001,
			Msg:  "查询角色列表失败",
		}, nil
	}

	roleList := make([]types.RoleInfo, 0, len(rawRoles))
	for _, r := range rawRoles {
		roleList = append(roleList, types.RoleInfo{
			Id:          int64(r.Id),
			Name:        r.Name,
			Code:        r.Code,
			Description: r.Description,
			Status:      int(r.Status),
			CreatedAt:   int64(r.CreatedAt),
		})
	}

	return &types.RoleListResponse{
		Code: 0,
		Msg:  "ok",
		Data: types.RoleListData{
			List:     roleList,
			Total:    total,
			Page:     req.Page,
			PageSize: req.PageSize,
		},
	}, nil
}
