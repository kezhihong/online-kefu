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

type LogBatchDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLogBatchDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LogBatchDeleteLogic {
	return &LogBatchDeleteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LogBatchDeleteLogic) LogBatchDelete(req *types.IdsRequest) (resp *types.SuccessResponse, err error) {
	if len(req.Ids) == 0 {
		return &types.SuccessResponse{Code: 400, Msg: "ids is empty"}, nil
	}

	placeholders := make([]string, len(req.Ids))
	args := make([]interface{}, len(req.Ids))
	for i, id := range req.Ids {
		placeholders[i] = "?"
		args[i] = id
	}

	query := fmt.Sprintf("DELETE FROM `kf_admin_log` WHERE `id` IN (%s)", strings.Join(placeholders, ","))
	_, err = l.svcCtx.SqlConn.Exec(query, args...)
	if err != nil {
		l.Logger.Errorf("batch delete logs error: %v", err)
		return nil, err
	}

	return &types.SuccessResponse{Code: 0, Msg: "success"}, nil
}
