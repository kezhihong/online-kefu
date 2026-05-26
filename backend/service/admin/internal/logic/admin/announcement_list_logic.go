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

type AnnouncementListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAnnouncementListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AnnouncementListLogic {
	return &AnnouncementListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AnnouncementListLogic) AnnouncementList(req *types.AnnouncementListRequest) (resp *types.AnnouncementListResponse, err error) {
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

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " WHERE " + strings.Join(conditions, " AND ")
	}

	// count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM `kf_announcement` %s", whereClause)
	var total int64
	err = l.svcCtx.SqlConn.QueryRow(&total, countQuery, args...)
	if err != nil {
		l.Logger.Errorf("count announcements error: %v", err)
		return nil, err
	}

	// query list
	offset := (req.Page - 1) * req.PageSize
	listQuery := fmt.Sprintf("SELECT * FROM `kf_announcement` %s ORDER BY `id` DESC LIMIT ? OFFSET ?", whereClause)
	listArgs := append(args, req.PageSize, offset)

	var rows []struct {
		Id        uint64 `db:"id"`
		Title     string `db:"title"`
		Content   string `db:"content"`
		Priority  uint64 `db:"priority"`
		Status    uint64 `db:"status"`
		CreatedBy uint64 `db:"created_by"`
		PublishAt uint64 `db:"publish_at"`
		ExpireAt  uint64 `db:"expire_at"`
		CreatedAt uint64 `db:"created_at"`
		UpdatedAt uint64 `db:"updated_at"`
	}
	err = l.svcCtx.SqlConn.QueryRows(&rows, listQuery, listArgs...)
	if err != nil {
		l.Logger.Errorf("query announcements error: %v", err)
		return nil, err
	}

	announcements := make([]types.AnnouncementInfo, 0, len(rows))
	for _, row := range rows {
		announcements = append(announcements, types.AnnouncementInfo{
			Id:        int64(row.Id),
			Title:     row.Title,
			Content:   row.Content,
			Priority:  int(row.Priority),
			Status:    int(row.Status),
			CreatedBy: int64(row.CreatedBy),
			PublishAt: int64(row.PublishAt),
			ExpireAt:  int64(row.ExpireAt),
			CreatedAt: int64(row.CreatedAt),
			UpdatedAt: int64(row.UpdatedAt),
		})
	}

	return &types.AnnouncementListResponse{
		Code: 0,
		Msg:  "success",
		Data: types.AnnouncementListData{
			List:     announcements,
			Total:    total,
			Page:     req.Page,
			PageSize: req.PageSize,
		},
	}, nil
}
