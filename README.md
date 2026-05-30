# Online Kefu — 开源在线客服系统

基于 go-zero 微服务框架 + Vue 3 构建的高并发在线客服系统，支持 50 万注册用户、15 万并发在线。

## 功能

- **实时消息**：文本、图片、语音、视频、文件、富文本
- **会话管理**：自动排队、坐席分配、接起/关闭/转接
- **坐席工作台**：在线状态管理、快捷回复、客户信息面板、外呼邀请
- **后台管理**：RBAC 权限管理、坐席账号管理、公告、标签、工单、系统配置
- **满意度评价**：星级评分 + 标签 + 评论反馈
- **高并发支持**：WebSocket 集群、一致性哈希路由、Kafka 异步削峰、消息表两级分片

## 架构

```
                     ┌─────────────────┐
                     │   Nginx / L4 LB │
                     └───┬───────┬─────┘
                         │       │
            ┌────────────▼──┐  ┌─▼──────────────┐
            │ admin-service │  │ message-service │
            │ (HTTP CRUD)   │  │ (WebSocket +    │
            │ RBAC / 配置    │  │  消息 / 会话 /   │
            │ 工单 / 公告    │  │  排队 / 坐席状态) │
            └───────┬───────┘  └────────┬────────┘
                    │                   │
                    └─────────┬─────────┘
                              │
               ┌──────────────┼──────────────┐
               ▼              ▼              ▼
           ┌───────┐    ┌─────────┐    ┌──────────┐
           │ MySQL │    │  Redis   │    │  Kafka   │
           └───────┘    └─────────┘    └──────────┘
```

仅 **3 个微服务**覆盖全部需求：

| 服务                  | 职责                                            | 状态     |
|---------------------|-----------------------------------------------|--------|
| **admin-service**   | 后台认证、RBAC、坐席管理、系统配置、公告、标签、快捷回复、工单             | ✅ 已实现  |
| **message-service** | WebSocket 管理、消息收发、会话生命周期、排队分配、坐席状态、访客注册、跨节点路由 | ✅ 已实现  |
| **upload-service**  | 文件上传、签名 URL                                   | 📋 规划中 |

## 技术栈

| 层    | 技术                                 |
|------|------------------------------------|
| 后端框架 | go-zero（服务发现、API 代码生成）             |
| 数据库  | MySQL 8.0                          |
| 缓存   | Redis 7.x                          |
| 消息队列 | Kafka                              |
| 对象存储 | MinIO / 阿里云 OSS                    |
| 服务注册 | etcd                               |
| 前端   | Vue 3 + Element Plus               |
| 实时通信 | gorilla/websocket（多节点集群 + 一致性哈希路由） |

## 项目结构

```
online-kefu/
├── backend/
│   ├── service/
│   │   ├── admin/         # admin-service — 后台管理
│   │   ├── message/       # message-service — 实时通信核心
│   │   └── upload/        # upload-service — 文件上传（规划）
│   └── pkg/               # 共享库（错误码、WS 工具）
├── frontend/
│   ├── admin/             # 后台管理 UI
│   ├── workbench/         # 客服工作台 UI
│   └── shared/            # 共享组件、Stores、API、WebSocket 工具
├── sql/
│   └── install.sql        # 所有建表语句
└── deploy/                # Docker / K8s 部署配置
```

## 快速开始

### 环境要求

- Go 1.24+
- Node.js 18+
- MySQL 8.0
- Redis 7.x

### 1. 初始化数据库

```bash
mysql -u root -p < sql/install.sql
```

### 2. 启动后端

```bash
# admin-service（端口 8080）
cd backend/service/admin
go run admin.go

# message-service（端口 8881）
cd backend/service/message
go run message.go
```

### 3. 启动前端

```bash
# 后台管理
cd frontend/admin
npm install
npm run dev

# 客服工作台
cd frontend/workbench
npm install
npm run dev
```

用户名： admin 123456

### 4. 访问

- 后台管理：`http://localhost:5173`（默认账号 `admin` / `admin123`）
- 客服工作台：`http://localhost:5174`

## 文档

- [系统架构](系统架构.md) — 数据库设计、WebSocket 集群、高并发优化方案
- [客服坐席需求文档](客服坐席需求文档.md) — 完整产品需求说明

## 高并发设计要点

- **一致性哈希路由**：同一会话的访客和坐席始终路由到同一节点，消息内存直推 < 1ms
- **Kafka 异步削峰**：消息收发与持久化解耦，批量写入 MySQL
- **两级分表**（32 Hash × 按月）：单表始终 < 1400 万行，DROP TABLE 即可清理旧数据
- **Redis ZSET 坐席分配**：O(log N) 原子分配，Lua 脚本保证一致性
- **三级缓存**：本地内存 → Redis → MySQL，权限查询 < 0.1ms

## License

MIT
