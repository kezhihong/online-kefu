// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package admin

import (
	"context"

	"admin/internal/svc"
	"admin/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QuickReplyCategoryDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQuickReplyCategoryDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QuickReplyCategoryDeleteLogic {
	return &QuickReplyCategoryDeleteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QuickReplyCategoryDeleteLogic) QuickReplyCategoryDelete(req *types.IdRequest) (resp *types.SuccessResponse, err error) {
	// 1. collect all category IDs in the subtree (parent + all descendants)
	var allRows []struct {
		Id       uint64 `db:"id"`
		ParentId uint64 `db:"parent_id"`
	}
	query := "SELECT `id`, `parent_id` FROM `kf_quick_reply_category` WHERE `type` = 2 AND `staff_id` = 0"
	err = l.svcCtx.SqlConn.QueryRows(&allRows, query)
	if err != nil {
		l.Logger.Errorf("query categories for delete error: %v", err)
		return nil, err
	}

	// build child map
	childrenMap := make(map[uint64][]uint64)
	for _, row := range allRows {
		childrenMap[row.ParentId] = append(childrenMap[row.ParentId], row.Id)
	}

	// collect all IDs in subtree
	var idsToDelete []uint64
	var collectIds func(pid uint64)
	collectIds = func(pid uint64) {
		for _, childId := range childrenMap[pid] {
			idsToDelete = append(idsToDelete, childId)
			collectIds(childId)
		}
	}
	idsToDelete = append(idsToDelete, uint64(req.Id))
	collectIds(uint64(req.Id))

	// 2. delete all quick replies in all affected categories
	for _, catId := range idsToDelete {
		deleteRepliesQuery := "DELETE FROM `kf_quick_reply` WHERE `category_id` = ?"
		_, err = l.svcCtx.SqlConn.Exec(deleteRepliesQuery, catId)
		if err != nil {
			l.Logger.Errorf("delete quick replies in category %d error: %v", catId, err)
			return nil, err
		}
	}

	// 3. delete categories from bottom up (descendants first)
	for i := len(idsToDelete) - 1; i >= 0; i-- {
		err = l.svcCtx.KfQuickReplyCatModel.Delete(l.ctx, idsToDelete[i])
		if err != nil {
			l.Logger.Errorf("delete category %d error: %v", idsToDelete[i], err)
			return nil, err
		}
	}

	return &types.SuccessResponse{Code: 0, Msg: "success"}, nil
}
