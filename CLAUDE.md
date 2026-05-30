# Online Kefu — Project Instructions

## 命令
- 前端：`npm run dev` / `npm run build` / `npm run lint`（目录 `frontend/`）
- 后端：`go run main.go` / `go vet ./...`（目录 `backend/`）
- **生成 Model**：`goctl model mysql ddl -src ./sql/xxx.sql -dir ./internal/model -cache --style go_zero`
- **生成 API**：`goctl api go --api xxx.api -dir . --style go_zero --home ./template`

## 代码位置
| 层               | 路径                         | 职责                                         |
|-----------------|----------------------------|--------------------------------------------|
| 后台 UI           | `frontend/admin/`          | 登录、管理员、角色、菜单、系统配置、坐席管理、公告、标签、快捷回复、工单       |
| 工作台 UI          | `frontend/workbench/`      | 登录、会话、客户管理、报表                              |
| 共享前端            | `frontend/shared/`         | 组件、Pinia stores、API、路由、WebSocket、工具        |
| admin-service   | `backend/service/admin/`   | 后台认证、RBAC、坐席管理、系统配置、公告、标签、快捷回复、工单          |
| message-service | `backend/service/message/` | 消息收发、WebSocket、会话生命周期、排队分配、坐席状态、访客注册、跨节点路由 |
| upload-service  | `backend/service/upload/`  | 文件上传、签名 URL（规划中）                           |
| 共享库             | `backend/pkg/`             | 错误码、WS 工具                                  |
| 建表              | `sql/install.sql`          | 所有建表语句统一维护于此                               |

## 强制规则

### 数据库
- 表/字段 `snake_case`，`NOT NULL` + DEFAULT + COMMENT
- 主键 `BIGINT` 自增；高频表 `session_id`/`msg_id`  int64
- 时间仅 `int`（Unix 秒），禁止 `datetime`/`timestamp`
- 金额 `DECIMAL(16,4)`，状态枚举用 `TINYINT`
- 字符集 `utf8mb4`，引擎 `InnoDB`，不建外键
- 建表统一在 `sql/install.sql`

### Go
- `gofmt`、驼峰、显式 error、`context.Context`
- 分层：handler(HTTP绑定) → logic(业务) → model，`svc/ServiceContext` 注入依赖
- 优先 `QueryRowPartialCtx`/`QueryRowsPartialCtx`（自定义结构体必须用）
- API 响应 `{code, msg, data}`
- 日志 `logx.Infow`/`Errorw` 带 `request_id`
- 文件命名使用下划线分割，如 user_logic.go
- 必须使用 gofmt 和 goimports 格式化所有代码
- 导出函数必须有注释，格式 // FuncName 功能描述。

### Go错误处理
- 使用 go-zero 的 errors 包或自定义错误类型，所有错误必须携带上下文信息。
- 业务错误码统一管理在 common/errorx 中，按模块分段

| 范围 | 服务 |
|------|------|
| 70000–79999 | admin-service |
| 60000–69999 | 通用（鉴权、限流、参数校验） |

。

### 日志规范
- 统一使用 logx，从 svcCtx 获取，禁止使用 fmt.Println。
- 日志必须带 traceId，在入口层通过 context 传递。
- Info 记录核心流程节点，Debug 记录调试详情，Error 记录错误信息。
- 禁止打印敏感信息（密码、身份证号等），可脱敏处理。

### API 规范

- RESTful：`/api/v1/{resource}[/:id][/{action}]`
- 响应：`{code:0, msg:"ok", data:{...}}`
- 分页：`{code:0, data:{list:[], total:100, page:1, page_size:20}}`




### Vue 3
- Composition API + `<script setup>`，组件 PascalCase/文件 kebab-case，Pinia，scoped 样式
- el-input 替代 el-input-number；el-select 均 `filterable`
- 新建/编辑共用表单，竖排布局，紧凑

### 流程
- 涉及数据 → 先改 `sql/install.sql` → 生成 Model → 改 service
- 涉及 API → 先写 `.api` → goctl 生成 handler → 实现 logic
- 搜索：跨目录委托 Explore 子代理；Glob/Grep 仅精确查找

## 架构参考
> 完整 DB 结构、API 列表、模块职责、账号体系、权限设计、软删除规则详见 [`系统架构.md`](系统架构.md)。
