// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package session

import (
	"context"

	"message/internal/svc"
	"message/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type WebSocketLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewWebSocketLogic(ctx context.Context, svcCtx *svc.ServiceContext) *WebSocketLogic {
	return &WebSocketLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *WebSocketLogic) WebSocket(req *types.VisitorRegisterRequest) (resp *types.SuccessResponse, err error) {

	return
}
