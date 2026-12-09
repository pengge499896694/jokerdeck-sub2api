# Tasks: account-health-sweep

> 状态标记：`[x]` 已完成。

## 1. 数据层

- [x] 1.1 迁移 `migrations/256_account_health_sweeps.sql`：建 `account_health_sweeps`、`account_health_sweep_items` + 索引，明细 `ON DELETE CASCADE`。
- [x] 1.2 `ent/schema/account_health_sweep.go`、`account_health_sweep_item.go`；已生成。
- [x] 1.3 `AccountHealthSweepRepository` 接口 + `internal/repository/account_health_sweep_repo.go`。

## 2. 探活结果结构化

- [x] 2.1 `TestEvent` 增 `HTTPStatus int`。
- [x] 2.2 状态码在 `sendErrorAndEnd` 统一解析（`extractUpstreamHTTPStatus`），避免改 ~170 个调用点。
- [x] 2.3 `ScheduledTestResult` 增 `HTTPStatus`；`RunTestBackground` / `parseTestSSEOutput` 带回。
- [x] 2.4 既有 `/:id/test` SSE 向后兼容（只增字段）；相关既有测试已回归。

## 3. 巡检服务

- [x] 3.1 `classifyHealthSweepFailure` 纯函数（状态码解析 + 关键词兜底）。
- [x] 3.2 `healthSweepVerdict` 纯函数：skipped / failed / slow / healthy。
- [x] 3.3 `run`：信号量限并发，`context.WithTimeout`，`defer recover()` 隔离 panic，逐条写 item 并累加计数。
- [x] 3.3b 超时优先判定：`isProbeTimeout` → `failed/timeout`。
- [x] 3.4 跳过规则：`!schedulable` 或 `status=disabled` → skipped。
- [x] 3.5 启动恢复：`RecoverInterruptedSweeps`（wire provider 内调用）。
- [x] 3.6 清理：`PurgeOldSweeps`（保留 30 天）。

## 4. 处置

- [x] 4.1 `ApplySweep`：`dry_run` 只算不写；`disable` → `SetSchedulable(false)`；`delete` → 级联删 spark 影子后删账号。
- [x] 4.2 `confirm_count` 校验：与预览数量不一致 → 400。
- [x] 4.3 逐账号漂移检查：不存在 / 已不可调度的 → `skipped[]` 带原因。

## 5. HTTP 层

- [x] 5.1 `POST /api/v1/admin/accounts/health-sweep`。
- [x] 5.2 `GET /api/v1/admin/accounts/health-sweep/:id`（进度 + 分桶明细）。
- [x] 5.3 `POST /api/v1/admin/accounts/health-sweep/:id/apply`。
- [x] 5.5 `adminaccess/catalog.go`：`accounts.health_sweep.read` / `.apply`。
- [x] 5.6 路由注册在 `registerAccountRoutes` 内（继承 adminAuth + audit + compliance）。
- [x] 5.7 wire 已重新生成。

## 6. 前端

- [x] 6.1 `api/admin/accounts.ts`：createHealthSweep / getHealthSweep / applyHealthSweep。
- [x] 6.2 `components/admin/account/HealthSweepDrawer.vue`：发起区 → 进度 → 三桶表格（可勾选）。
- [x] 6.3 处置条：disable/delete，`dry_run` 预览 + 确认弹窗。
- [x] 6.4 `AccountsView.vue` 更多操作菜单「分组体检」入口（需先选分组）。
- [x] 6.5 i18n `zh` / `en`，`check:i18n` 通过。

## 7. 测试

- [x] 7.1 `classifyHealthSweepFailure` 表驱动。
- [x] 7.2 `healthSweepVerdict` 边界值（恰好 = 阈值算慢）。
- [x] 7.3 service 单测：分桶、panic 隔离、dry run、confirm_count、disable/delete。
- [x] 7.4 handler 单测。
- [x] 7.5 迁移文件约定测试。
- [x] 7.6 前端 `HealthSweepDrawer.spec.ts`。

## 8. 验证

- [x] 8.1 `go build ./...` + `go test ./internal/service/ ./internal/handler/admin/ ./internal/server/routes/ ./internal/pkg/adminaccess/ ./migrations/` 全绿。
- [x] 8.2 `pnpm run check:i18n`、`pnpm run typecheck`、抽屉单测通过。
- [ ] 8.3 手工联调（需真实数据库与上游）：分组 → 体检 → 查 403 账号落入 failed → 停用后确认调度器不再选它。

## 遗留（未做，按需求裁剪）

- 取消运行中的体检（`DELETE` 接口）：当前未实现，前端也不提供入口。
- 自动创建「慢账号分组」：慢号只标记，由人工决定停用或删除。
