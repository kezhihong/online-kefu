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

type TagListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTagListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TagListLogic {
	return &TagListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *TagListLogic) TagList(req *types.TagListRequest) (resp *types.TagListResponse, err error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 20
	}

	whereClauses := []string{"1=1"}
	args := []interface{}{}

	if req.Type >= 0 {
		whereClauses = append(whereClauses, "type = ?")
		args = append(args, req.Type)
	}

	whereStr := strings.Join(whereClauses, " AND ")

	// count
	var total int64
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM kf_tag WHERE %s", whereStr)
	if err := l.svcCtx.SqlConn.QueryRow(&total, countQuery, args...); err != nil {
		logx.WithContext(l.ctx).Errorw("tag_list count failed", logx.Field("err", err))
		return nil, err
	}

	// list
	offset := (req.Page - 1) * req.PageSize
	listQuery := fmt.Sprintf("SELECT id, name, type, color, status, created_at FROM kf_tag WHERE %s ORDER BY id DESC LIMIT ? OFFSET ?", whereStr)
	listArgs := append(args, req.PageSize, offset)

	type row struct {
		Id        uint64
		Name      string
		Type      uint64
		Color     string
		Status    uint64
		CreatedAt uint64
	}

	var rows []row
	if err := l.svcCtx.SqlConn.QueryRows(&rows, listQuery, listArgs...); err != nil {
		logx.WithContext(l.ctx).Errorw("tag_list query failed", logx.Field("err", err))
		return nil, err
	}

	list := make([]types.TagInfo, 0, len(rows))
	for _, r := range rows {
		list = append(list, types.TagInfo{
			Id:        int64(r.Id),
			Name:      r.Name,
			Type:      int(r.Type),
			Color:     r.Color,
			Status:    int(r.Status),
			CreatedAt: int64(r.CreatedAt),
		})
	}

	return &types.TagListResponse{
		Code: 0,
		Msg:  "ok",
		Data: types.TagListData{
			List:     list,
			Total:    total,
			Page:     req.Page,
			PageSize: req.PageSize,
		},
	}, nil
}
