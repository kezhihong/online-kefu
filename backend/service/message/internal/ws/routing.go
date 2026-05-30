// Package ws 路由表模块 — 多节点部署时通过 Redis 维护 user_id → node_addr 映射。
//
// 每个 WebSocket 连接建立时，Register 将 clientID 登记到当前节点；
// 断开时 Unregister 移除；心跳时 Refresh 续期 TTL。
// Resolve 查询目标用户所在节点地址，供跨节点转发使用。
package ws

import (
	"context"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

const (
	// routeKeyPrefix Redis key 前缀，完整 key 格式: route:user:{clientID}
	routeKeyPrefix = "route:user:"
	// routeTTL 路由表条目过期时间。超过此时间未心跳续期，认为客户端已离线。
	routeTTL = 90 * time.Second
	// routeRefreshInterval 心跳续期间隔（TTL 的 1/3）。
	routeRefreshInterval = 30 * time.Second
)

// RouteTable 基于 Redis 的用户路由表，记录每个在线用户在哪个节点。
// 多节点部署时，每个 message-service 实例持有一个 RouteTable 实例。
type RouteTable struct {
	redis  *redis.Redis
	nodeID string // 当前节点 ID，如 "msg-node-1"
}

// NewRouteTable 创建一个路由表实例。
// nodeID 是当前节点的唯一标识，nodeAddr 是该节点用于内部通信的地址（host:port）。
func NewRouteTable(rds *redis.Redis, nodeID string) *RouteTable {
	return &RouteTable{
		redis:  rds,
		nodeID: nodeID,
	}
}

// routeKey 构建 Redis key。
func routeKey(clientID int64) string {
	return fmt.Sprintf("%s%d", routeKeyPrefix, clientID)
}

// Register 将 clientID 注册到当前节点，设置 TTL。
// 在 WebSocket 连接建立时调用。
func (r *RouteTable) Register(ctx context.Context, clientID int64) error {
	if r == nil || r.redis == nil {
		return nil
	}
	err := r.redis.SetexCtx(ctx, routeKey(clientID), r.nodeID, int(routeTTL.Seconds()))
	if err != nil {
		logx.Errorw("RouteTable register failed",
			logx.Field("client_id", clientID),
			logx.Field("node_id", r.nodeID),
			logx.Field("err", err))
	}
	return err
}

// Unregister 从路由表中移除 clientID。
// 在 WebSocket 连接断开时调用。
func (r *RouteTable) Unregister(ctx context.Context, clientID int64) error {
	if r == nil || r.redis == nil {
		return nil
	}
	_, err := r.redis.DelCtx(ctx, routeKey(clientID))
	if err != nil {
		logx.Errorw("RouteTable unregister failed",
			logx.Field("client_id", clientID),
			logx.Field("err", err))
	}
	return err
}

// Refresh 续期路由表条目的 TTL，表示该用户仍然在线。
// 在收到心跳消息时调用。
func (r *RouteTable) Refresh(ctx context.Context, clientID int64) error {
	if r == nil || r.redis == nil {
		return nil
	}
	err := r.redis.ExpireCtx(ctx, routeKey(clientID), int(routeTTL.Seconds()))
	if err != nil {
		logx.Errorw("RouteTable refresh failed",
			logx.Field("client_id", clientID),
			logx.Field("err", err))
	}
	return err
}

// Resolve 查询 clientID 当前所在的节点 ID。
// 返回空字符串表示该用户不在线或路由表条目已过期。
func (r *RouteTable) Resolve(ctx context.Context, clientID int64) (string, error) {
	if r == nil || r.redis == nil {
		return "", nil
	}
	nodeID, err := r.redis.GetCtx(ctx, routeKey(clientID))
	if err != nil {
		if err == redis.Nil {
			return "", nil // key 不存在，用户不在线
		}
		logx.Errorw("RouteTable resolve failed",
			logx.Field("client_id", clientID),
			logx.Field("err", err))
		return "", err
	}
	return nodeID, nil
}

// IsLocal 判断 clientID 是否连接在当前节点。
func (r *RouteTable) IsLocal(ctx context.Context, clientID int64) bool {
	nodeID, err := r.Resolve(ctx, clientID)
	if err != nil {
		return false
	}
	return nodeID == r.nodeID
}

// StartRefreshLoop 启动后台心跳续期协程，定期为本地所有在线客户端续期路由表 TTL。
// 应在 Hub.Run() 启动后调用。
func (r *RouteTable) StartRefreshLoop(ctx context.Context, hub *Hub) {
	if r == nil || r.redis == nil {
		return
	}
	go func() {
		ticker := time.NewTicker(routeRefreshInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				r.refreshAllLocal(hub)
			}
		}
	}()
}

// refreshAllLocal 续期本地所有在线客户端的路由表 TTL。
func (r *RouteTable) refreshAllLocal(hub *Hub) {
	hub.Mu.RLock()
	clientIDs := make([]int64, 0, len(hub.Clients))
	for id := range hub.Clients {
		clientIDs = append(clientIDs, id)
	}
	hub.Mu.RUnlock()

	ctx := context.Background()
	for _, id := range clientIDs {
		if err := r.Refresh(ctx, id); err != nil {
			logx.Errorw("RouteTable batch refresh failed",
				logx.Field("client_id", id),
				logx.Field("err", err))
		}
	}
}
