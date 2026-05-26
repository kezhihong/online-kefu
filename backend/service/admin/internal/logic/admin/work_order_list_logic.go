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

type WorkOrderListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewWorkOrderListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *WorkOrderListLogic {
	return &WorkOrderListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *WorkOrderListLogic) WorkOrderList(req *types.WorkOrderListRequest) (resp *types.WorkOrderListResponse, err error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 20
	}

	var conditions []string
	var args []interface{}

	if req.Status >= 0 {
		conditions = append(conditions, "`status` = ?")
		args = append(args, req.Status)
	}
	if req.Priority >= 0 {
		conditions = append(conditions, "`priority` = ?")
		args = append(args, req.Priority)
	}
	if req.AssigneeId > 0 {
		conditions = append(conditions, "`assignee_id` = ?")
		args = append(args, req.AssigneeId)
	}
	if req.Keyword != "" {
		conditions = append(conditions, "(`title` LIKE ? OR `order_no` LIKE ?)")
		keyword := "%" + req.Keyword + "%"
		args = append(args, keyword, keyword)
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " WHERE " + strings.Join(conditions, " AND ")
	}

	// count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM `kf_work_order` %s", whereClause)
	var total int64
	err = l.svcCtx.SqlConn.QueryRow(&total, countQuery, args...)
	if err != nil {
		l.Logger.Errorf("count work orders error: %v", err)
		return nil, err
	}

	// query list
	offset := (req.Page - 1) * req.PageSize
	listQuery := fmt.Sprintf("SELECT * FROM `kf_work_order` %s ORDER BY `id` DESC LIMIT ? OFFSET ?", whereClause)
	listArgs := append(args, req.PageSize, offset)

	var rows []struct {
		Id          uint64 `db:"id"`
		OrderNo     string `db:"order_no"`
		Title       string `db:"title"`
		Description string `db:"description"`
		SessionId   uint64 `db:"session_id"`
		VisitorId   uint64 `db:"visitor_id"`
		StaffId     uint64 `db:"staff_id"`
		Status      uint64 `db:"status"`
		Priority    uint64 `db:"priority"`
		AssigneeId  uint64 `db:"assignee_id"`
		Department  string `db:"department"`
		ClosedAt    uint64 `db:"closed_at"`
		CreatedAt   uint64 `db:"created_at"`
		UpdatedAt   uint64 `db:"updated_at"`
	}
	err = l.svcCtx.SqlConn.QueryRows(&rows, listQuery, listArgs...)
	if err != nil {
		l.Logger.Errorf("query work orders error: %v", err)
		return nil, err
	}

	orders := make([]types.WorkOrderInfo, 0, len(rows))
	for _, row := range rows {
		orders = append(orders, types.WorkOrderInfo{
			Id:          int64(row.Id),
			OrderNo:     row.OrderNo,
			Title:       row.Title,
			Description: row.Description,
			SessionId:   int64(row.SessionId),
			VisitorId:   int64(row.VisitorId),
			StaffId:     int64(row.StaffId),
			Status:      int(row.Status),
			Priority:    int(row.Priority),
			AssigneeId:  int64(row.AssigneeId),
			Department:  row.Department,
			CreatedAt:   int64(row.CreatedAt),
			UpdatedAt:   int64(row.UpdatedAt),
		})
	}

	return &types.WorkOrderListResponse{
		Code: 0,
		Msg:  "success",
		Data: types.WorkOrderListData{
			List:     orders,
			Total:    total,
			Page:     req.Page,
			PageSize: req.PageSize,
		},
	}, nil
}
