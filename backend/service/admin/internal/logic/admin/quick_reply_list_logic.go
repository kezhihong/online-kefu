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

type QuickReplyListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQuickReplyListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QuickReplyListLogic {
	return &QuickReplyListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QuickReplyListLogic) QuickReplyList(req *types.QuickReplyListRequest) (resp *types.QuickReplyListResponse, err error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 20
	}

	var conditions []string
	var args []interface{}

	if req.CategoryId > 0 {
		conditions = append(conditions, "`category_id` = ?")
		args = append(args, req.CategoryId)
	}
	if req.Type >= 0 {
		conditions = append(conditions, "`type` = ?")
		args = append(args, req.Type)
	}
	if req.Keyword != "" {
		conditions = append(conditions, "(`title` LIKE ? OR `content` LIKE ?)")
		keyword := "%" + req.Keyword + "%"
		args = append(args, keyword, keyword)
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " WHERE " + strings.Join(conditions, " AND ")
	}

	// count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM `kf_quick_reply` %s", whereClause)
	var total int64
	err = l.svcCtx.SqlConn.QueryRow(&total, countQuery, args...)
	if err != nil {
		l.Logger.Errorf("count quick replies error: %v", err)
		return nil, err
	}

	// query list
	offset := (req.Page - 1) * req.PageSize
	listQuery := fmt.Sprintf("SELECT * FROM `kf_quick_reply` %s ORDER BY `sort` ASC, `id` DESC LIMIT ? OFFSET ?", whereClause)
	listArgs := append(args, req.PageSize, offset)

	var rows []struct {
		Id         uint64 `db:"id"`
		CategoryId uint64 `db:"category_id"`
		Title      string `db:"title"`
		Content    string `db:"content"`
		Type       uint64 `db:"type"`
		Sort       uint64 `db:"sort"`
		StaffId    uint64 `db:"staff_id"`
		CreatedAt  uint64 `db:"created_at"`
		UpdatedAt  uint64 `db:"updated_at"`
	}
	err = l.svcCtx.SqlConn.QueryRows(&rows, listQuery, listArgs...)
	if err != nil {
		l.Logger.Errorf("query quick replies error: %v", err)
		return nil, err
	}

	replies := make([]types.QuickReplyInfo, 0, len(rows))
	for _, row := range rows {
		replies = append(replies, types.QuickReplyInfo{
			Id:         int64(row.Id),
			CategoryId: int64(row.CategoryId),
			Title:      row.Title,
			Content:    row.Content,
			Type:       int(row.Type),
			Sort:       int(row.Sort),
			CreatedAt:  int64(row.CreatedAt),
			UpdatedAt:  int64(row.UpdatedAt),
		})
	}

	return &types.QuickReplyListResponse{
		Code: 0,
		Msg:  "success",
		Data: types.QuickReplyListData{
			List:     replies,
			Total:    total,
			Page:     req.Page,
			PageSize: req.PageSize,
		},
	}, nil
}
