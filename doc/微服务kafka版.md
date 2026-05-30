# Online Kefu — 微服务拆分方案 (Kafka 版)

## 1. 当前现状

```
admin-service (单体)
├── RBAC 认证鉴权        (kf_admin/*)
├── 坐席管理             (kf_staff/*)
├── 系统配置/公告/标签/快捷回复/工单
├── WebSocket Hub        (连接管理 + 消息路由 + 排队调度)  ← 最重，独立扩缩
├── 会话生命周期         (创建/接起/关闭/转接)
├── 消息收发             (routeChatMessage + 持久化)
└── 文件上传             (规划中)
```

## 2. 目标架构

```
 gateway ─┬─ admin-service     (RBAC / 配置 / 工单)         轻量，低频
          ├─ user-service      (访客 & 坐席认证)             轻量，低频
          ├─ session-service   (会话生命周期 / 排队 / 分配)   中量，中频
          ├─ message-service   (WebSocket / 消息收发)        重量，高频 ← 独立扩缩
          ├─ agent-service     (坐席状态 / 负载均衡)         轻量，高频
          └─ upload-service    (文件上传 / 签名 URL)         重量，低频

           etcd (服务注册发现)  +  Redis Cluster (状态/队列)  +  Kafka (异步事件)
```

### 通信矩阵

```
                  ┌─────────┐
                  │ gateway │  (HTTP 鉴权 + 限流 + 路由)
                  └────┬────┘
         ┌─────────────┼─────────────┐
    ┌────▼────┐   ┌────▼────┐   ┌────▼────┐
    │ admin   │   │ session │   │ agent   │   ← HTTP/gRPC 同步调用
    │-service │   │-service │   │-service │
    └─────────┘   └───┬─────┘   └───┬─────┘
                      │             │
                 ┌────▼─────────────▼────┐
                 │       Kafka           │  ← 异步事件总线
                 │  session-events       │
                 │  agent-status-events  │
                 └───────────┬───────────┘
                             │
         ┌───────────────────▼───────────────────┐
         │           message-service             │  ← 消费事件 + WebSocket
         │  (Hub 内存 + 一致性哈希路由)            │
         └───────────────────┬───────────────────┘
                             │
                    ┌────────▼────────┐
                    │  Redis Cluster  │   ← 状态 / 队列 / 缓存
                    └─────────────────┘
```

| 路径                  | 方式                 | 场景              |
|---------------------|--------------------|-----------------|
| gateway → 各 service | HTTP               | 所有 API 入口       |
| session → agent     | gRPC               | 分配坐席（低延迟，< 5ms） |
| session → message   | **Kafka**          | 会话状态变更通知        |
| agent → message     | **Kafka**          | 坐席上下线广播         |
| message ↔ Redis     | TCP                | 坐席状态查询、消息热缓存    |
| 客户端 ↔ message       | **WebSocket** (直连) | 实时消息推送          |

---

## 3. 各服务详细设计

### 3.1 gateway（统一入口）

**职责**：鉴权 → 限流 → 路由转发

```go
// 路由表 — 通过 etcd 服务发现自动更新
var routeMap = map[string]string{
"/api/v1/admin/*":       "admin-service:8080",
"/api/v1/sessions*":     "session-service:8080",
"/api/v1/agents/*":      "agent-service:8080",
"/api/v1/messages*":     "message-service:8080",
"/api/v1/upload/*":      "upload-service:8080",
}
// 例外：/api/v1/ws 不走 gateway，L4 一致性哈希直连 message-service
```

**关键点**：

- JWT 解析后注入 Header `X-Admin-ID`、`X-Staff-ID` 传递给下游
- 权限校验下沉到各 service（gateway 不做 RBAC，只做 token 有效性校验）
- 限流按 `admin_id + API path` 维度，默认 100 QPS/用户

### 3.2 message-service（最高优先级拆分）

**迁出内容**：

```
admin-service/internal/ws/  ──→  message-service/internal/ws/      (完整 ws 包)
                                                                   ├── hub.go      (WebSocket Hub)
                                                                   ├── handler.go  (WS 升级)
                                                                   ├── internal/logic/message/
                                                                   ├── internal/model/kf_message*
                                                                   └── internal/kafka/consumer.go
```

**核心设计 — 事件驱动状态同步**：

message-service 不再直接处理会话状态变更（接起/关闭/转接），改为消费 Kafka 事件更新 Hub 内存：

```go
// message-service 消费 Kafka 事件
func (h *Hub) OnSessionEvent(evt SessionEvent) {
h.Mu.Lock()
defer h.Mu.Unlock()

session, ok := h.Sessions[evt.SessionID]
if !ok {
session = &Session{SessionID: evt.SessionID}
h.Sessions[evt.SessionID] = session
}

switch evt.Type {
case "session_created":
session.VisitorID = evt.VisitorID
session.Status = 0
case "session_accepted":
session.Status = 1
session.StaffID = evt.StaffID
case "session_closed":
session.Status = 2
case "session_transferred":
session.StaffID = evt.TargetStaffID
}
h.incrSessionVersion()
h.NotifyAgentsRefresh()
}
```

**消息流**：

```
客户端 → WebSocket → message-service 节点
  ├→ 本地直推同会话另一端（一致性哈希保证同节点，零延迟）
  ├→ Kafka (异步持久化，分区键 = session_id 保证顺序)
  │    └→ message-worker 批量 INSERT 到 MySQL 分表
  └→ Redis Stream 缓存最新 50 条消息（快速翻页）
```

**一致性哈希路由**：

```
Nginx / L4 LB (IP Hash / 一致性哈希)
  ├─ message-service-1  (会话 0% ~ 25%)
  ├─ message-service-2  (会话 25% ~ 50%)
  ├─ message-service-3  (会话 50% ~ 75%)
  └─ message-service-4  (会话 75% ~ 100%)

同一 session_id 的访客和坐席始终路由到同一节点 → 本地内存直推
```

**部署规格**（50 万注册，15 万在线）：

- 4 节点 × 16C 32G
- 每节点维持 ~4 万 WebSocket 连接
- `ulimit -n 200000`

### 3.3 session-service（会话生命周期）

**迁出内容**：

```
admin-service/internal/logic/admin/session_*_logic.go  ──→  session-service/
admin-service/internal/handler/admin/session_handler.go       ├── session.api
admin-service/internal/model/kf_session_model.go              ├── internal/logic/session/
admin-service/internal/ws/hub.go  (会话生命周期部分)           ├── internal/model/kf_session*
                                                               └── internal/kafka/producer.go
```

**API 定义**：

```go
// session.api
@server(prefix: /api/v1, group: session)
service session-service {
@handler GetSessions
get /sessions (SessionListRequest) returns (SessionListResponse)
// ?since=0 全量，?since={version} 增量（VT 协议）

@handler AcceptSession
post /sessions/:id/accept (AcceptSessionRequest)

@handler CloseSession
post /sessions/:id/close (CloseSessionRequest)

@handler TransferSession
post /sessions/:id/transfer (TransferSessionRequest)
}
```

**排队队列从 Hub 内存迁移到 Redis**：

```redis
# 按优先级分离队列
session:queue:vip     → LIST（VIP 客户优先）
session:queue:normal  → LIST（普通客户）
```

```go
// session-service：排队入队
func (l *CreateSessionLogic) enqueue(sessionID int64, priority string) error {
key := "session:queue:" + priority // "session:queue:normal"
return redis.LPush(ctx, key, sessionID)
}

// session-service：分配坐席
func (l *AcceptSessionLogic) allocateAgent(sessionID int64) (int64, error) {
// 1. 调用 agent-service 获取最优坐席
staffID, err := l.agentClient.GetIdleAgent(ctx, &GetIdleAgentReq{
SkillGroup: l.skillGroup,
})
if err != nil || staffID == 0 {
return 0, ErrNoIdleAgent // 继续排队
}

// 2. 更新会话状态
session.Status = 1
session.StaffID = staffID
l.sessionModel.UpdateStatus(ctx, sessionID, 1, staffID)

// 3. 通知 message-service（Kafka 事件）
l.kafka.Produce("session-events", SessionEvent{
Type:      "session_accepted",
SessionID: sessionID,
StaffID:   staffID,
Timestamp: time.Now().Unix(),
})

return staffID, nil
}
```

### 3.4 agent-service（坐席状态 + 负载均衡）

**迁出内容**：

```
admin-service/internal/logic/admin/agent_*_logic.go  ──→  agent-service/
admin-service/internal/model/kf_staff_model.go              ├── agent.api
admin-service/internal/ws/hub.go (AgentQueue / 负载均衡)     ├── internal/logic/agent/
                                                             ├── internal/redis/
                                                             └── internal/kafka/producer.go
```

**API 定义**：

```go
// agent.api
service agent-service {
@handler UpdateStatus
post /agents/status (AgentStatusRequest)

@handler GetIdleAgent // session-service 通过 gRPC 调用
get /agents/idle (IdleAgentRequest) returns (IdleAgentResponse)

@handler GetAgentLoad
get /agents/:id/load
}
```

**Redis 数据结构**：

```redis
# 一级索引：按空闲名额排序的 ZSET（用于快速匹配空闲坐席）
agent:online:zset           → ZSET  {score=空闲名额, member=staff_id}
# 示例：staff_1 空闲 3 个 → score=3；staff_2 满载 → score=0

# 二级详情：坐席完整状态
agent:status:{staff_id}     → HASH  {status, max_serve, current_serve, skill_group}
agent:heartbeat:{staff_id}  → STRING  TTL 90s  (message-service 定期刷新)
```

**核心分配 Lua 脚本（原子操作）**：

```lua
-- 原子获取最优坐席：取空闲名额最多 + 扣减
local staffId = redis.call('ZREVRANGEBYSCORE',
    'agent:online:zset', '+inf', '1', 'LIMIT', 0, 1)[1]

if staffId then
    redis.call('ZINCRBY', 'agent:online:zset', -1, staffId)
    redis.call('HINCRBY', 'agent:status:' .. staffId, 'current_serve', 1)
    return staffId
end
return nil  -- 无空闲坐席 → 访客进入排队
```

**分配策略（按优先级叠加）**：

| 策略     | 实现                            | 说明                                |
|--------|-------------------------------|-----------------------------------|
| 空闲优先   | ZSET 按空闲名额排序                  | 基础策略                              |
| 技能组匹配  | ZSET 分 skill_group 前缀         | `agent:online:{skill_group}:zset` |
| 粘性分配   | 优先查 `agent:last:{visitor_id}` | 上次接待的坐席                           |
| VIP 优先 | 从 `session:queue:vip` 出队      | VIP 队列空 → 普通队列                    |

### 3.5 admin-service（瘦身后）

**保留职责**（纯 CRUD，低频低负载）：

```
admin-service (瘦身后)
├── POST /login, /logout               ← 认证
├── GET/POST/PUT/DELETE /role/*        ← 角色管理
├── GET/POST/PUT/DELETE /user/*        ← 管理员管理
├── GET/POST/PUT/DELETE /staff/*       ← 坐席档案 (运营数据，非实时状态)
├── GET/POST/PUT/DELETE /config/*      ← 系统配置
├── GET/POST/PUT/DELETE /announcement/*← 公告管理
├── GET/POST/PUT/DELETE /tag/*         ← 标签管理
├── GET/POST/PUT/DELETE /quick-reply/* ← 快捷回复
└── GET/PUT /work-order/*              ← 工单管理
```

**权限三级缓存（admin-service 内部）**：

```
请求 → RouteToPerm 中间件
  ├── L1 本地内存 (go-cache, TTL 5min)    < 0.1ms
  ├── L2 Redis Hash                         < 1ms
  └── L3 MySQL (仅前两级未命中)              < 10ms
```

### 3.6 user-service + upload-service

| 服务             | 职责                       | 优先级                    |
|----------------|--------------------------|------------------------|
| user-service   | 访客注册/登录、坐席认证独立化          | 低（admin-service 当前可复用） |
| upload-service | 文件上传、签名 URL、MinIO/OSS 对接 | 中（消息中的图片/文件依赖）         |

---

## 4. Kafka Topic 设计

```
Topic: session-events      分区键: session_id      保留: 7天
├── session_created      {session_id, visitor_id, timestamp}
├── session_accepted     {session_id, staff_id, timestamp}
├── session_closed       {session_id, closed_by, close_reason, timestamp}
└── session_transferred  {session_id, from_staff, to_staff, timestamp}

Topic: agent-status-events  分区键: staff_id        保留: 3天
├── agent_online        {staff_id, max_serve, timestamp}
├── agent_offline       {staff_id, timestamp}
├── agent_busy          {staff_id, timestamp}
└── agent_idle          {staff_id, timestamp}

Topic: chat-messages        分区键: session_id      保留: 3天
└── message             {msg_id, session_id, type, content, ...}

消费者组:
├── message-service     → session-events, agent-status-events     (更新 Hub 内存)
├── message-worker      → chat-messages                          (批量写入 MySQL)
└── analytics-worker    → chat-messages, session-events           (质检 / 报表)
```

**Kafka 部署**：3 节点，partition 数 = 12（方便后续扩容），`retention.ms = 604800000` (7天)。

---

## 5. 消息表分表策略（两级分表）

纯按 `session_id % N` 哈希分表扩分片数需要全量迁移，纯按月分表单月表过大。推荐**两级分表**：

```sql
-- 第一级：按月（自然扩容 + DROP TABLE 删旧数据）
-- 第二级：按 session_id % 32（控制单表行数）
-- 命名：kf_message_{YYYYMM}_{00~31}

CREATE TABLE kf_message_202606_00 LIKE kf_message;
CREATE TABLE kf_message_202606_01 LIKE kf_message;
...
CREATE TABLE kf_message_202606_31 LIKE kf_message;
```

```go
// 业务代码定位目标表
func GetMessageTable(sessionID int64, sendTime int64) string {
month := time.Unix(sendTime, 0).Format("200601") // "202606"
shard := sessionID % 32 // 0~31
return fmt.Sprintf("kf_message_%s_%02d", month, shard)
}
```

**关键优势**：下个月想从 32 片扩到 64 片，只需新建 `_202607_00` ~ `_202607_63`，老数据不用动。

数据量测算（15 万在线，人均 1 条/10s = 1.5 万条/秒）：

| 策略               | 单表月行数       | 扩容成本      | 删旧数据           |
|------------------|-------------|-----------|----------------|
| 64 Hash          | 700 万       | 全量迁移      | 逐表 DELETE      |
| 纯按月              | 4.5 亿       | natural   | DROP TABLE     |
| **32 Hash × 按月** | **1,400 万** | **下月改参数** | **DROP TABLE** |

**冷热分离**：

| 层级  | 存储              | 范围         | 用途         |
|-----|-----------------|------------|------------|
| 热数据 | Redis Stream    | 最近 50 条/会话 | 聊天窗口即时翻页   |
| 温数据 | MySQL 两级分表      | 近 6 个月     | 历史消息查询     |
| 冷数据 | ClickHouse / ES | 6 个月以上     | 质检、报表、全文检索 |

---

## 6. 迁移顺序

```
Phase 1 (基础)      etcd + Redis Cluster + Kafka 部署
                    backend/pkg/ 共享库提取（errorx、snowflake、工具函数）
                    预计工期：1~2 周

Phase 2 (高价值)    message-service 剥离                                  ★ 最高优先级
                    ├── ws/ 包完整迁出
                    ├── WebSocket 直连 + 一致性哈希
                    ├── Kafka 消费 session-events
                    └── 独立部署 4 节点
                    预计工期：2~3 周

Phase 3 (核心)      session-service + agent-service 剥离
                    ├── 排队队列迁移到 Redis List
                    ├── 坐席分配迁移到 Redis ZSET + Lua
                    ├── gRPC 调用链（session → agent）
                    └── Kafka 生产/消费事件
                    预计工期：2~3 周

Phase 4 (收尾)      admin-service 瘦身
                    ├── 移除已迁出的 handler/logic/model
                    ├── 权限三级缓存落地
                    └── gateway 统一鉴权路由
                    预计工期：1~2 周

Phase 5 (扩展)      user-service + upload-service
                    ├── 访客/坐席认证独立
                    └── 文件上传 + MinIO 对接
                    预计工期：1~2 周
```

**每阶段原则**：先拆数据边界，再拆逻辑。每阶段完成后可独立上线，不影响现有功能。

---

## 7. 容量规划总表

| 组件                  | 规格          | 数量      | 承载                    |
|---------------------|-------------|---------|-----------------------|
| gateway             | 4C 8G       | 2       | 鉴权 + 限流               |
| admin-service       | 4C 8G       | 2       | RBAC CRUD             |
| session-service     | 4C 16G      | 2       | 会话 / 排队 / 分配          |
| agent-service       | 4C 8G       | 2       | 坐席状态 / 负载均衡           |
| **message-service** | **16C 32G** | **4**   | **每节点 4 万 WebSocket** |
| message-worker      | 4C 8G       | 8       | 批量消费写入 MySQL          |
| MySQL               | 16C 64G SSD | 1 主 2 从 | 2 万写 QPS              |
| Redis Cluster       | 8C 16G      | 3 主 3 从 | 10 万 QPS              |
| Kafka               | 8C 16G      | 3       | 吞吐 50 MB/s            |
| etcd                | 2C 4G       | 3       | 服务发现                  |

**总节点数**：~30 个（含 worker / 中间件），支持 50 万注册用户、峰值 15 万在线。

---

## 8. 服务间错误处理

```
调用链超时控制：
  gateway → session-service    HTTP 超时 3s
  session → agent              gRPC 超时 500ms（分配坐席必须快）
  session → Kafka              异步，失败重试 3 次 → DLQ
  Kafka → message-service      异步，offset 管理保证 at-least-once

降级策略：
  agent-service 不可用 → session-service 返回"排队中"，不做分配
  Kafka 不可用 → 消息仍实时推送（WebSocket 直推），丢失持久化（可接受短时）
  Redis 不可用 → agent-service 降级为内存状态（丧失跨节点一致性）
```

---

## 9. 监控埋点

```
每个 service 暴露：
  /metrics         → Prometheus 拉取 (QPS, 延迟 P50/P99, 错误率)
  /health          → K8s liveness probe
  /ready           → K8s readiness probe

关键告警：
  message-service WebSocket 连接数 > 节点容量 80%
  Kafka consumer lag > 5000
  Redis agent:online:zset 为空 > 30s (无在线坐席)
  session:queue:normal 长度 > 500 (排队积压)
  消息推送 P99 > 200ms
```
