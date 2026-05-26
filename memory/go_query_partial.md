---
name: go-query-partial
description: 自定义结构体查询时用 QueryRowPartialCtx / QueryRowsPartialCtx 而非 QueryRowCtx / QueryRowsCtx
metadata:
  type: feedback
---

写 Go 代码查询数据库时，尤其是用了自定义结构体（只取部分字段）的情况，优先用 `QueryRowPartialCtx` 和 `QueryRowsPartialCtx`，不要用 `QueryRowCtx` 和 `QueryRowsCtx`。

**Why:** `QueryRowCtx` 要求 SELECT 返回的所有列都在结构体中有对应字段，列不匹配会报错。`QueryRowPartialCtx` 只映射结构体中存在的字段，忽略多余列，自定义结构体时更灵活、不会因列不匹配而 panic。

**How to apply:** 在 `sqlx.SqlConn` 上调用的 `conn.QueryRowCtx` → `conn.QueryRowPartialCtx`，`conn.QueryRowsCtx` → `conn.QueryRowsPartialCtx`。注意：`sqlc.CachedConn`（即 `m.QueryRowCtx`）没有 Partial 变体，在 model 的 FindOne 等缓存方法里保持 `m.QueryRowCtx` 不变。
