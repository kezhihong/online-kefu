// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package admin

import (
	"context"

	"admin/internal/svc"
	"admin/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QuickReplyCategoryTreeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQuickReplyCategoryTreeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QuickReplyCategoryTreeLogic {
	return &QuickReplyCategoryTreeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QuickReplyCategoryTreeLogic) QuickReplyCategoryTree() (resp *types.QuickReplyCategoryTreeResponse, err error) {
	// query all team categories (type=2), staff_id=0
	var rows []struct {
		Id        uint64 `db:"id"`
		Name      string `db:"name"`
		ParentId  uint64 `db:"parent_id"`
		Type      uint64 `db:"type"`
		StaffId   uint64 `db:"staff_id"`
		Sort      uint64 `db:"sort"`
		CreatedAt uint64 `db:"created_at"`
		UpdatedAt uint64 `db:"updated_at"`
	}

	query := "SELECT * FROM `kf_quick_reply_category` WHERE `type` = 2 AND `staff_id` = 0 ORDER BY `sort` ASC, `id` ASC"
	err = l.svcCtx.SqlConn.QueryRows(&rows, query)
	if err != nil {
		l.Logger.Errorf("query quick reply categories error: %v", err)
		return nil, err
	}

	// build tree
	categoryMap := make(map[uint64][]types.QuickReplyCategoryInfo)
	for _, row := range rows {
		cat := types.QuickReplyCategoryInfo{
			Id:       int64(row.Id),
			Name:     row.Name,
			ParentId: int64(row.ParentId),
			Sort:     int(row.Sort),
			Children: []types.QuickReplyCategoryInfo{},
		}
		categoryMap[uint64(row.ParentId)] = append(categoryMap[uint64(row.ParentId)], cat)
	}

	// start from root (parent_id=0)
	tree := buildCategoryTree(categoryMap, 0)

	return &types.QuickReplyCategoryTreeResponse{
		Code: 0,
		Msg:  "success",
		Data: tree,
	}, nil
}

func buildCategoryTree(categoryMap map[uint64][]types.QuickReplyCategoryInfo, parentId uint64) []types.QuickReplyCategoryInfo {
	children, ok := categoryMap[parentId]
	if !ok {
		return []types.QuickReplyCategoryInfo{}
	}

	result := make([]types.QuickReplyCategoryInfo, 0, len(children))
	for _, child := range children {
		child.Children = buildCategoryTree(categoryMap, uint64(child.Id))
		result = append(result, child)
	}
	return result
}
