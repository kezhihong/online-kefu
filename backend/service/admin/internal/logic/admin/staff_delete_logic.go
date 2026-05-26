// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package admin

import (
	"context"

	"admin/internal/model"
	"admin/internal/svc"
	"admin/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type StaffDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewStaffDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *StaffDeleteLogic {
	return &StaffDeleteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *StaffDeleteLogic) StaffDelete(req *types.IdRequest) (resp *types.SuccessResponse, err error) {
	if err := l.svcCtx.KfStaffModel.Delete(l.ctx, uint64(req.Id)); err != nil {
		if err == model.ErrNotFound {
			return nil, err
		}
		logx.WithContext(l.ctx).Errorw("staff_delete failed", logx.Field("err", err), logx.Field("staff_id", req.Id))
		return nil, err
	}

	return &types.SuccessResponse{
		Code: 0,
		Msg:  "ok",
	}, nil
}
