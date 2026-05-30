package config

import "github.com/zeromicro/go-zero/rest"

type Config struct {
	rest.RestConf
	Mysql struct {
		DataSource string
	}
	Redis struct {
		Addr     string
		Password string
		DB       int
	}
	// Cluster 多节点集群配置（可选，不配置则单节点模式运行）
	Cluster struct {
		// NodeID 当前节点唯一标识，如 "msg-node-1"
		NodeID string
		// NodeAddr 当前节点内部通信地址 host:port，如 "msg-node-1:8882"
		// 其他节点通过此地址向本节点转发消息
		NodeAddr string
		// Peers 其他节点地址列表（可选，用于批量广播场景）
		Peers []string
	}
}
