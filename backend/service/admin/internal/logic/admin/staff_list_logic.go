// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package admin

import (
	"context"
	"fmt"
	"strings"

	"admin/internal/svc"
	"admin/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type StaffListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewStaffListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *StaffListLogic {
	return &StaffListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *StaffListLogic) StaffList(req *types.StaffListRequest) (resp *types.StaffListResponse, err error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 20
	}

	whereClauses := []string{"1=1"}
	args := []interface{}{}

	if req.Keyword != "" {
		whereClauses = append(whereClauses, "(staff_name LIKE ? OR staff_no LIKE ?)")
		kw := "%" + req.Keyword + "%"
		args = append(args, kw, kw)
	}
	if req.Status >= 0 {
		whereClauses = append(whereClauses, "status = ?")
		args = append(args, req.Status)
	}

	whereStr := strings.Join(whereClauses, " AND ")

	// count
	var total int64
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM kf_staff WHERE %s", whereStr)
	if err := l.svcCtx.SqlConn.QueryRow(&total, countQuery, args...); err != nil {
		logx.WithContext(l.ctx).Errorw("staff_list count failed", logx.Field("err", err))
		return nil, err
	}

	// list
	offset := (req.Page - 1) * req.PageSize
	listQuery := fmt.Sprintf("SELECT staff_id, staff_name, staff_no, avatar, phone, status, max_serve, current_serve, is_check, last_login_time, created_at FROM kf_staff WHERE %s ORDER BY staff_id DESC LIMIT ? OFFSET ?", whereStr)
	listArgs := append(args, req.PageSize, offset)

	type row struct {
		StaffId       uint64
		StaffName     string
		StaffNo       string
		Avatar        string
		Phone         string
		Status        uint64
		MaxServe      uint64
		CurrentServe  uint64
		IsCheck       uint64
		LastLoginTime uint64
		CreatedAt     uint64
	}

	var rows []row
	if err := l.svcCtx.SqlConn.QueryRows(&rows, listQuery, listArgs...); err != nil {
		logx.WithContext(l.ctx).Errorw("staff_list query failed", logx.Field("err", err))
		return nil, err
	}

	list := make([]types.StaffInfo, 0, len(rows))
	for _, r := range rows {
		list = append(list, types.StaffInfo{
			StaffId:       int64(r.StaffId),
			StaffName:     r.StaffName,
			StaffNo:       r.StaffNo,
			Avatar:        r.Avatar,
			Phone:         r.Phone,
			Status:        int(r.Status),
			MaxServe:      int(r.MaxServe),
			CurrentServe:  int(r.CurrentServe),
			IsCheck:       int(r.IsCheck),
			LastLoginTime: int64(r.LastLoginTime),
			CreatedAt:     int64(r.CreatedAt),
		})
	}

	return &types.StaffListResponse{
		Code: 0,
		Msg:  "ok",
		Data: types.StaffListData{
			List:     list,
			Total:    total,
			Page:     req.Page,
			PageSize: req.PageSize,
		},
	}, nil
}
