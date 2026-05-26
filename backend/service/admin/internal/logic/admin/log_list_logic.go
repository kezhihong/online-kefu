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

type LogListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLogListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LogListLogic {
	return &LogListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LogListLogic) LogList(req *types.LogListRequest) (resp *types.LogListResponse, err error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 20
	}

	var conditions []string
	var args []interface{}

	if req.AdminId > 0 {
		conditions = append(conditions, "l.`admin_id` = ?")
		args = append(args, req.AdminId)
	}
	if req.LogAction != "" {
		conditions = append(conditions, "l.`log_action` = ?")
		args = append(args, req.LogAction)
	}
	if req.LogStatus >= 0 {
		conditions = append(conditions, "l.`log_status` = ?")
		args = append(args, req.LogStatus)
	}
	if req.StartTime > 0 {
		conditions = append(conditions, "l.`created_at` >= ?")
		args = append(args, req.StartTime)
	}
	if req.EndTime > 0 {
		conditions = append(conditions, "l.`created_at` <= ?")
		args = append(args, req.EndTime)
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " WHERE " + strings.Join(conditions, " AND ")
	}

	// count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM `kf_admin_log` AS l %s", whereClause)
	var total int64
	err = l.svcCtx.SqlConn.QueryRow(&total, countQuery, args...)
	if err != nil {
		l.Logger.Errorf("count logs error: %v", err)
		return nil, err
	}

	// query list with join on kf_admin to get admin name
	offset := (req.Page - 1) * req.PageSize
	listQuery := fmt.Sprintf(
		"SELECT l.*, COALESCE(a.`name`, '') AS admin_name FROM `kf_admin_log` AS l "+
			"LEFT JOIN `kf_admin` AS a ON l.`admin_id` = a.`id` "+
			"%s ORDER BY l.`id` DESC LIMIT ? OFFSET ?",
		whereClause,
	)
	listArgs := append(args, req.PageSize, offset)

	var rows []struct {
		Id          uint64 `db:"id"`
		AdminId     uint64 `db:"admin_id"`
		CreatedIp   string `db:"created_ip"`
		BrowserType string `db:"browser_type"`
		LogStatus   uint64 `db:"log_status"`
		Description string `db:"description"`
		LogAction   string `db:"log_action"`
		LogMethod   string `db:"log_method"`
		RequestData string `db:"request_data"`
		RequestUrl  string `db:"request_url"`
		CreatedAt   uint64 `db:"created_at"`
		UpdatedAt   uint64 `db:"updated_at"`
		AdminName   string `db:"admin_name"`
	}
	err = l.svcCtx.SqlConn.QueryRows(&rows, listQuery, listArgs...)
	if err != nil {
		l.Logger.Errorf("query logs error: %v", err)
		return nil, err
	}

	logs := make([]types.LogInfo, 0, len(rows))
	for _, row := range rows {
		logs = append(logs, types.LogInfo{
			Id:          int64(row.Id),
			AdminId:     int64(row.AdminId),
			AdminName:   row.AdminName,
			LogAction:   row.LogAction,
			LogMethod:   row.LogMethod,
			RequestUrl:  row.RequestUrl,
			RequestData: row.RequestData,
			CreatedIp:   row.CreatedIp,
			BrowserType: row.BrowserType,
			LogStatus:   int(row.LogStatus),
			CreatedAt:   int64(row.CreatedAt),
		})
	}

	return &types.LogListResponse{
		Code: 0,
		Msg:  "success",
		Data: types.LogListData{
			List:     logs,
			Total:    total,
			Page:     req.Page,
			PageSize: req.PageSize,
		},
	}, nil
}
