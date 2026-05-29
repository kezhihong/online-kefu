// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package admin

import (
	"context"
	"fmt"

	"admin/internal/svc"
	"admin/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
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

	// 2. delete all in a transaction for atomicity
	err = l.svcCtx.SqlConn.Transact(func(session sqlx.Session) error {
		// delete all quick replies in all affected categories
		for _, catId := range idsToDelete {
			_, err := session.Exec("DELETE FROM `kf_quick_reply` WHERE `category_id` = ?", catId)
			if err != nil {
				l.Logger.Errorf("delete quick replies in category %d error: %v", catId, err)
				return err
			}
		}
		// delete categories from bottom up (descendants first)
		for i := len(idsToDelete) - 1; i >= 0; i-- {
			_, err := session.Exec("DELETE FROM `kf_quick_reply_category` WHERE `id` = ?", idsToDelete[i])
			if err != nil {
				l.Logger.Errorf("delete category %d error: %v", idsToDelete[i], err)
				return err
			}
		}
		return nil
	})
	if err != nil {
		l.Logger.Errorf("transaction failed during category deletion: %v", err)
		return nil, err
	}

	// 3. invalidate cache for all deleted categories
	for _, catId := range idsToDelete {
		cacheKey := fmt.Sprintf("%s%v", "cache:kfQuickReplyCategory:id:", catId)
		l.svcCtx.Redis.Del(cacheKey)
	}

	return &types.SuccessResponse{Code: 0, Msg: "success"}, nil
}
