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

type AdminListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminListLogic {
	return &AdminListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminListLogic) AdminList(req *types.AdminListRequest) (resp *types.AdminListResponse, err error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 20
	}

	// build WHERE conditions
	var conditions []string
	var args []interface{}

	conditions = append(conditions, "a.is_delete = 0")

	if req.Keyword != "" {
		conditions = append(conditions, "(a.account LIKE ? OR a.name LIKE ?)")
		kw := "%" + req.Keyword + "%"
		args = append(args, kw, kw)
	}

	if req.Status >= 0 {
		conditions = append(conditions, "a.status = ?")
		args = append(args, req.Status)
	}

	if req.RoleId > 0 {
		conditions = append(conditions, "EXISTS (SELECT 1 FROM kf_admin_user_role ur WHERE ur.admin_id = a.id AND ur.role_id = ?)")
		args = append(args, req.RoleId)
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM kf_admin a %s", whereClause)
	var total int64
	err = l.svcCtx.SqlConn.QueryRow(&total, countQuery, args...)
	if err != nil {
		l.Errorf("AdminList count error: %v", err)
		return nil, err
	}

	// query paginated admins
	offset := (req.Page - 1) * req.PageSize
	selectQuery := fmt.Sprintf(
		"SELECT a.id, a.account, a.password_hash, a.name, a.avatar, a.phone, a.email, a.staff_id, a.status, a.token_version, a.is_delete, a.created_at, a.updated_at FROM kf_admin a %s ORDER BY a.id DESC LIMIT ? OFFSET ?",
		whereClause,
	)
	queryArgs := append(args, req.PageSize, offset)

	var adminList []model.KfAdmin
	err = l.svcCtx.SqlConn.QueryRows(&adminList, selectQuery, queryArgs...)
	if err != nil {
		l.Errorf("AdminList query error: %v", err)
		return nil, err
	}

	// collect admin ids for batch role query
	adminIDs := make([]uint64, 0, len(adminList))
	for _, admin := range adminList {
		adminIDs = append(adminIDs, admin.Id)
	}

	// batch query roles for all admins
	roleMap := make(map[uint64][]types.RoleInfo)
	if len(adminIDs) > 0 {
		placeholders := make([]string, len(adminIDs))
		roleArgs := make([]interface{}, len(adminIDs))
		for i, id := range adminIDs {
			placeholders[i] = "?"
			roleArgs[i] = id
		}

		roleQuery := fmt.Sprintf(
			"SELECT ur.admin_id, r.id, r.name, r.code, r.description, r.status, r.created_at FROM kf_admin_role r INNER JOIN kf_admin_user_role ur ON r.id = ur.role_id WHERE ur.admin_id IN (%s)",
			strings.Join(placeholders, ","),
		)

		type roleRow struct {
			AdminId     uint64 `db:"admin_id"`
			Id          uint64 `db:"id"`
			Name        string `db:"name"`
			Code        string `db:"code"`
			Description string `db:"description"`
			Status      uint64 `db:"status"`
			CreatedAt   uint64 `db:"created_at"`
		}

		var roleRows []roleRow
		err = l.svcCtx.SqlConn.QueryRows(&roleRows, roleQuery, roleArgs...)
		if err != nil {
			l.Errorf("AdminList roles query error: %v", err)
			return nil, err
		}

		for _, row := range roleRows {
			roleMap[row.AdminId] = append(roleMap[row.AdminId], types.RoleInfo{
				Id:          int64(row.Id),
				Name:        row.Name,
				Code:        row.Code,
				Description: row.Description,
				Status:      int(row.Status),
				CreatedAt:   int64(row.CreatedAt),
			})
		}
	}

	// batch query staff check for linked agents
	agentMap := make(map[uint64]int)
	{
		staffIDs := make([]uint64, 0)
		for _, admin := range adminList {
			if admin.StaffId > 0 {
				staffIDs = append(staffIDs, admin.StaffId)
			}
		}
		if len(staffIDs) > 0 {
			placeholders := make([]string, len(staffIDs))
			staffArgs := make([]interface{}, len(staffIDs))
			for i, id := range staffIDs {
				placeholders[i] = "?"
				staffArgs[i] = id
			}
			staffQuery := fmt.Sprintf(
				"SELECT staff_id, is_check FROM kf_staff WHERE staff_id IN (%s)",
				strings.Join(placeholders, ","),
			)
			type staffCheckRow struct {
				StaffId uint64 `db:"staff_id"`
				IsCheck uint64 `db:"is_check"`
			}
			var staffRows []staffCheckRow
			if err := l.svcCtx.SqlConn.QueryRows(&staffRows, staffQuery, staffArgs...); err != nil {
				l.Errorf("AdminList staff query error: %v", err)
				return nil, err
			}
			for _, row := range staffRows {
				if row.IsCheck == 1 {
					agentMap[row.StaffId] = 1
				}
			}
		}
	}

	// build response list
	list := make([]types.AdminInfo, 0, len(adminList))
	for _, admin := range adminList {
		roles := roleMap[admin.Id]
		if roles == nil {
			roles = []types.RoleInfo{}
		}
		list = append(list, types.AdminInfo{
			Id:           int64(admin.Id),
			Account:      admin.Account,
			Name:         admin.Name,
			Avatar:       admin.Avatar,
			Phone:        admin.Phone,
			Email:        admin.Email,
			StaffId:      int64(admin.StaffId),
			IsAgent:      agentMap[admin.StaffId],
			Status:       int(admin.Status),
			TokenVersion: int(admin.TokenVersion),
			CreatedAt:    int64(admin.CreatedAt),
			UpdatedAt:    int64(admin.UpdatedAt),
			Roles:        roles,
		})
	}

	return &types.AdminListResponse{
		Code: 0,
		Msg:  "success",
		Data: types.AdminListData{
			List:     list,
			Total:    total,
			Page:     req.Page,
			PageSize: req.PageSize,
		},
	}, nil
}
