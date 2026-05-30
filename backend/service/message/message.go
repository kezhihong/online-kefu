// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package message

import (
	"context"
	"flag"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"message/internal/config"
	"message/internal/handler"
	"message/internal/svc"
	"message/internal/ws"
	"message/internal/ws/pb"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
	"google.golang.org/grpc"
)

var configFile = flag.String("f", "etc/message.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	ctx := svc.NewServiceContext(c)

	// 将 DB 模型注入 WebSocket Hub，使会话和消息操作持久化
	ws.DefaultHub.SessionModel = ctx.KfSessionModel
	ws.DefaultHub.MessageModel = ctx.KfMessageModel
	ws.DefaultHub.VisitorModel = ctx.KfVisitorModel

	// 多节点集群模式：初始化路由表、HTTP 转发器、gRPC 服务端/客户端
	var grpcServer *grpc.Server
	if c.Cluster.NodeID != "" && c.Cluster.NodeAddr != "" {
		ws.DefaultHub.NodeID = c.Cluster.NodeID
		ws.DefaultHub.NodeAddr = c.Cluster.NodeAddr

		// Redis 路由表
		ws.DefaultHub.RouteTable = ws.NewRouteTable(ctx.Redis, c.Cluster.NodeID)

		// HTTP 批量转发器（gRPC 不可用时的 fallback）
		ws.DefaultHub.Forwarder = ws.NewForwarder(c.Cluster.NodeID, c.Cluster.NodeAddr)
		if len(c.Cluster.Peers) > 0 {
			ws.DefaultHub.Forwarder.SetPeers(c.Cluster.Peers)
		}

		// gRPC 流式转发器（优先使用，零连接开销）
		ws.DefaultHub.GrpcForwarder = ws.NewGrpcForwarder(c.Cluster.NodeID, c.Cluster.NodeAddr, ws.DefaultHub)

		// 启动 gRPC 服务端（监听 NodeAddr，接收其他节点的转发请求）
		grpcForwardSvc := ws.NewGrpcForwardServer(ws.DefaultHub)
		grpcServer = grpc.NewServer(
			grpc.MaxConcurrentStreams(1024),
		)
		pb.RegisterMessageForwardServer(grpcServer, grpcForwardSvc)

		go func() {
			lis, err := net.Listen("tcp", c.Cluster.NodeAddr)
			if err != nil {
				logx.Errorw("gRPC server listen failed",
					logx.Field("addr", c.Cluster.NodeAddr),
					logx.Field("err", err))
				return
			}
			logx.Infow("gRPC forward server started",
				logx.Field("addr", c.Cluster.NodeAddr))
			if err := grpcServer.Serve(lis); err != nil {
				logx.Errorw("gRPC server stopped", logx.Field("err", err))
			}
		}()

		// 将当前节点注册到 Redis，供其他节点发现（gRPC 和 HTTP 共用同一 NodeAddr）
		_ = ws.RegisterNode(context.Background(), ctx.Redis, ws.NodeInfo{
			NodeID:   c.Cluster.NodeID,
			NodeAddr: c.Cluster.NodeAddr,
		}, 90*time.Second)

		// 主动发现其他节点并建立 gRPC 双向流
		if ws.DefaultHub.RouteTable != nil {
			ws.DefaultHub.GrpcForwarder.DiscoverAndConnect(context.Background(), ws.DefaultHub.RouteTable)
		}

		logx.Infow("Multi-node cluster mode enabled",
			logx.Field("node_id", c.Cluster.NodeID),
			logx.Field("node_addr", c.Cluster.NodeAddr))
	} else {
		logx.Infow("Running in single-node mode (no cluster config)")
	}

	// 启动路由表后台心跳续期（多节点模式下）
	if ws.DefaultHub.RouteTable != nil {
		ws.DefaultHub.RouteTable.StartRefreshLoop(context.Background(), ws.DefaultHub)
	}

	// 从数据库恢复服务重启前的会话状态
	if err := ws.DefaultHub.LoadFromDB(context.Background()); err != nil {
		logx.Errorw("Failed to load sessions from DB", logx.Field("err", err))
	} else {
		logx.Infow("Hub state restored from database")
	}

	// 启动 DB 异步写入池（固定 worker 复用 goroutine，替代每条消息 go func()）
	if ws.DefaultHub.MessageModel != nil {
		ws.DefaultHub.StartDBWriter()
	}

	// WebSocket 中间件（必须在最外层，拿到原始 ResponseWriter 才能 Upgrade）
	// go-zero 的 ngin 引擎会包裹 ResponseWriter，导致 Hijacker 接口丢失，
	// 因此必须在中间件链最前端直接处理 WebSocket 升级，不经过 ngin 包裹。
	server.Use(func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/api/v1/ws" || strings.HasPrefix(r.URL.Path, "/api/v1/ws?") {
				ws.WebSocketHandler(w, r)
				return
			}
			next(w, r)
		}
	})

	handler.RegisterHandlers(server, ctx)

	// 优雅关闭：停止 gRPC 转发器和 HTTP 转发器
	defer func() {
		if ws.DefaultHub.GrpcForwarder != nil {
			ws.DefaultHub.GrpcForwarder.Stop()
		}
		if grpcServer != nil {
			grpcServer.GracefulStop()
		}
	}()

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
