## Context

动机见 proposal.md。以下是**已核对过的代码事实**，方案全部建立在其上。

### 探活原语（复用，不重写）

- `AccountTestService.RunTestBackground(ctx, accountID, modelID)`（`account_test_service.go:3367`）已是「无真实 HTTP 客户端」的后台探针：用 `gin.CreateTestContext(httptest.NewRecorder())` 包一层，调用 `TestAccountConnection`，再 `parseTestSSEOutput` 解析 SSE，返回 `ScheduledTestResult{Status, ResponseText, ErrorMessage, LatencyMs, StartedAt, FinishedAt}`。
- 已被 `ScheduledTestRunnerService.runOnePlan` 在生产使用，是成熟路径。
- `TestAccountConnection` 内部按平台分流（OAuth/apikey/Gemini/Grok/Antigravity/OpenCode…），**平台分流不需要我们再写一遍**。
- 缺陷：错误信息是纯文本，状态码被拼进字符串（`API returned %d: %s`），没有独立的 `HTTPStatus`。

### 账号可调度性（停用的正确语义）

`account_repo.go:2112` 的 `schedulableAccountsQuery` 与 `:2168` 的 SQL 都带：

```
AND a.status = 'active' AND a.schedulable = TRUE
AND (a.temp_unschedulable_until IS NULL OR a.temp_unschedulable_until <= now)
```

结论：**`schedulable=false` 立刻把账号踢出调度，但不改 `status`、不从管理端列表消失**（`accountListFilteredQuery` 不按 schedulable 过滤）。这正是「可一键恢复的停用」。

### 既有批量能力（处置直接复用）

- `POST /admin/accounts/bulk-update`：`BulkUpdateAccountsRequest` 有 `Schedulable *bool`、`Status string`。
- `POST /admin/accounts/batch-delete`：已处理 spark 影子级联、并发 5、逐账号返回 `success_ids/failed_ids/errors`。
- `repository.BulkUpdate` 在 schedulable 变化时同步 `schedulerCache` 与 outbox（见 `account_repo_integration_test.go:821`），**停用立即生效**。
- `AccountRepository.ListByGroup(ctx, groupID)` 已存在（`account_service.go:75`）。

### 探活超时（不改探活内部）

`RunTestBackground` 没有 timeout 参数，但内部用 `c.Request.Context()` 构造请求上下文，所以**外层 ctx 的超时会传播到每一次 body 读取**：

```go
probeCtx, cancel := context.WithTimeout(sweepCtx, timeout)
defer cancel()
res, err := s.testSvc.RunTestBackground(probeCtx, accountID, modelID)
```

**注意**：探活错误会被扁平化成 `ErrorMessage`，超时表现为 `context deadline exceeded` 而不是 `err`。分类必须先查 `errors.Is(probeCtx.Err(), context.DeadlineExceeded)`。

## Goals / Non-Goals

**Goals**
- 一次调用完成「分组 → 全量探活 → 分桶」。
- 探活结果结构化：状态码、耗时、错误分类。
- 失败隔离：单账号 panic/超时不影响整批。
- 处置直接复用既有批量路径，不新写写库逻辑。

**Non-Goals**
- 不做常驻后台轮询（长期巡检用既有 `scheduled_test_plans`）。
- 不改调度器与网关热路径。
- 不自动建「慢账号分组」（慢号只标记，由人决定）。
- 不自动删账号之外的任何副作用动作。

## Decisions

### D1：异步任务 + 轮询

分组内几十个账号、每个最长 30s，同步接口会打满反向代理超时。

- `POST /admin/accounts/health-sweep` 创建任务并**立即返回** `{sweep_id, total}`，后台 goroutine 执行。
- 前端轮询 `GET /admin/accounts/health-sweep/:id`（含 `progress{running,succeeded,failed,total}`），1s 间隔，`status` 终态即停。

备选 SSE 流：账号数不定、连接易被中间层掐断、断线要续传，成本远高于轮询。

并发度默认 **5**（与 `BatchDelete` 的 `maxConcurrency` 一致），上限 20。单账号超时默认 **30s**（高于 20s 慢阈值，避免把「慢」误判成「超时失败」）。

### D2：数据模型 —— 任务 + 明细 两张表

`account_health_sweeps`

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigserial | |
| `group_id` | bigint | 目标分组 |
| `group_name` | varchar(100) | 快照，分组被删也能读 |
| `status` | varchar(20) | `pending / running / completed / failed / cancelled` |
| `concurrency` | int | |
| `slow_threshold_ms` | int | 慢阈值快照 |
| `timeout_ms` | int | 单账号超时 |
| `model_id` | varchar(100) 可空 | 指定探测模型；空 = 各平台默认 |
| `total / succeeded / failed_count / slow_count / healthy_count / skipped_count` | int | 聚合 |
| `error_message` | text 可空 | 任务级错误 |
| `created_by` | bigint | |
| `started_at / finished_at` | timestamptz 可空 | |
| `created_at / updated_at` | timestamptz | |

`account_health_sweep_items`（一条 = 一次探活）

| 字段 | 说明 |
|---|---|
| `sweep_id` FK CASCADE, `account_id`, `account_name`, `platform` | 基础 |
| `snapshot_schedulable`, `snapshot_status` | 探活时刻状态，用于处置前漂移检查 |
| `verdict` | `healthy / slow / failed / skipped` |
| `http_status` | int 可空；空表示传输层失败 |
| `latency_ms` | int |
| `error_category` | varchar(40) |
| `error_message` | text（截断 2000 + 脱敏） |
| `probe_model` | varchar(100) |
| `finished_at` | timestamptz |

索引：`(sweep_id, verdict)`、`(sweep_id, account_id)` 唯一、`sweeps(group_id, created_at desc)`。

### D3：错误分类 —— 状态码优先，文本兜底

`RunTestBackground` 的 `ErrorMessage` 是文本，需解析状态码。新增**纯函数** `classifyHealthSweepFailure(errorMessage string) (httpStatus int, category string)`：

1. 正则优先匹配 `returned (\d{3})` / `API returned (\d{3})` / `status=(\d{3})`。
2. 分类词汇与 `channel_monitor_v2_error_taxonomy.go` 对齐（`authentication / upstream_forbidden / upstream_5xx / rate_or_capacity / timeout / transport_or_stream / quota_or_balance / model_unsupported / context_limit / invalid_request / not_found / other`），但**不调用** `ClassifyChannelMonitorV2Error`（其顺序被版本化绑定，改它会牵连已存数据）。新增同语义独立函数，文案与既有 UI 一致。
3. 无状态码时按关键词：`context deadline exceeded / timeout` → `timeout`；`connection refused / reset / unexpected eof / tls` → `transport_or_stream`；其余 → `other`。

**分桶**（`verdict`）：

```
skipped : 探活开始前已是 terminal（disabled/error）或 schedulable=false（除非 include_disabled）
failed  : err != nil 或 result.Status == "failed"
slow    : 成功，且 latency_ms >= slow_threshold_ms
healthy : 成功，且 latency_ms <  slow_threshold_ms
```

**状态码怎么拿**：给 `TestEvent` 加 `HTTPStatus int`，在 `account_test_service.go` 中 ~20 处 `sendErrorAndEnd` 调用点带上状态码；`parseTestSSEOutput` 顺带带回 `ScheduledTestResult.HTTPStatus`。这样体检与既有「测试」按钮共享同一份数据，前端测试弹窗也能显示状态码，是纯增益。

> 过渡期两者都实现：先读字段，字段为 0 再走正则兜底。

**延迟口径**：`ScheduledTestResult.LatencyMs` 是「整次流式响应读完」的墙钟。响应里明确标注它是整次探活耗时而非 TTFT；真正的首包延迟（`first_token_ms`）只在网关热路径里，不掺进来，避免概念混淆。

### D4：处置 = 批量停用 / 批量删除，复用既有路径

`POST /admin/accounts/health-sweep/:id/apply`：

```jsonc
{
  "verdict": "failed",       // failed | slow | healthy
  "account_ids": [1,2,3],    // 可选；给定时只处置这些（且必须属于该桶）
  "action": "delete",        // disable | delete
  "confirm_count": 3,        // 必须等于实际受影响数，否则 400
  "dry_run": false
}
```

| action | 实现 | 可逆性 |
|---|---|---|
| `disable` | `BulkUpdateAccounts{Schedulable: false}` | 一键恢复 |
| `delete` | `BatchDelete([]int64)` | **不可逆** |

**安全默认**：`dry_run: true` 只返回 `would_affect[]` 与数量、不写库；前端「一键」实际是「预览 → 确认」。`confirm_count` 强制对齐预览数量，防并发下多处置。

**漂移检查**：处置前重读账号当前状态，与 `snapshot_*` 不符或已不满足条件的进 `skipped[]` 并带原因（例如「已被他人手动删除」）。

> 本版**不做** `move_group` / 慢分组自动建组：`BulkUpdateAccounts.GroupIDs` 是全量覆盖语义，算错会把账号从其它分组一齐摘掉；慢号只标记，交人工决定，风险最低。

### D5：为什么不复用 Channel Monitor

`channel_monitor` 探的是 **endpoint + api_key**（第三方渠道），字段是 `Endpoint/APIKey/PrimaryModel`，没有分组维度，关联账号只有单账号 `AccountID`，无法枚举分组下的账号池。混用会让渠道监控语义变脏。**仅复用其 error taxonomy 词汇表。**

### D6：清理与保留

- `account_health_sweeps` 保留最近 **30 天**（按 `created_at`）。
- 明细随任务 `ON DELETE CASCADE`。
- 删除分组不删体检记录（快照里有 `group_name`）。

### D7：探活消耗上游额度

会。每账号 1 次请求，`max_tokens` 取极小值（沿用 `createTestPayload` 既有默认，不放大）。因此：

- 默认**跳过** `status` 为 terminal 或 `schedulable == false` 的账号（`verdict=skipped`），不浪费额度。
- 提供 `include_inactive: bool`（默认 false）供复检。
- UI 显示「本次将消耗 N 次探活请求」。

### D8：进程重启的僵尸任务

`running` 且 `finished_at IS NULL` 的任务在重启后成为僵尸。启动时统一标 `failed`（reason=interrupted），与既有 `subscription_maintenance_queue` 恢复范式一致。

## Risks / Trade-offs

- **探活打上游**：大分组 + 高并发会形成瞬时压力。缓解：并发默认 5、默认跳过停用号、UI 明示消耗、单账号超时 30s。
- **删除不可逆**：缓解：`dry_run` 预览 + `confirm_count` 双重确认；`delete` 需前端额外二次弹窗。
- **慢阈值误判**：20s 在长思考模型上可能正常。缓解：只标记不自动停用；阈值可调。
- **状态码靠解析**：结构化改造前正则可能漏。缓解：两者并行，单测覆盖常见文本。
- **权限**：停用/删除是高危操作，进 `adminaccess/catalog.go` 并走既有 audit middleware（admin 路由已统一挂载）。

## Migration Plan

1. 迁移 SQL 建两张表 + 索引。
2. `TestEvent.HTTPStatus` + `ScheduledTestResult.HTTPStatus`（additive，旧调用方零影响）。
3. 新 service + handler + 路由 + 权限目录。
4. 前端抽屉 + i18n。
5. feature flag `account_health_sweep_enabled`（setting key，默认 false），关闭时 503。

**Rollback**：关 flag 即让接口 503；两张表可保留不回滚（无外键指向它们）。

## Open Questions

- 慢阈值是否分平台（推理模型天然慢）？第一版全局 20s、可配，收集数据后再定。
