## Why

分组（group）下的账号池目前只能逐个点「测试」才能发现问题：一个分组几十上百个账号，运营不知道此刻哪些已经 403 封号、502 上游故障、401 凭证失效，也不知道哪些能通但慢到 20s 以上。

现有能力缺口：
- `POST /admin/accounts/:id/test` 是单账号 SSE 测试，没有分组维度、不产出可聚合的结构化结果。
- 批量停用/删除（`bulk-update` / `batch-delete`）都要求**先知道要处置哪些 ID**。

本方案新增**分组体检（Account Health Sweep）**：对分组内全部账号并发探活，按结果分三桶，并把分桶结果直接接到批量处置上。

## What Changes

- 新增 `POST /admin/accounts/health-sweep`：对指定分组内全部账号并发探活，**异步执行**，立即返回 `sweep_id`。
- 新增 `GET /admin/accounts/health-sweep/:id`：轮询进度与结果（含分桶后的账号列表）。
- 三个桶：
  - **failed（报错）** —— 探活失败（403/401/502/超时/传输错误）。支持**直接删除账户**。
  - **slow（慢）** —— 探活成功但耗时 ≥ 阈值（默认 20s）。**只标记**，供人工决定。
  - **healthy** —— 成功且不慢。
- 新增 `POST /admin/accounts/health-sweep/:id/apply`：对选定的桶/账号执行**批量停用**或**批量删除**。
- 前端账号管理页新增「分组体检」抽屉：发起 → 进度 → 三桶列表 → 一键停用 / 一键删除。
- **BREAKING**：无。全部为新增接口与可选 UI 入口，不改既有契约。

## Capabilities

### New Capabilities

- `account-health-sweep`：分组级并发探活、结果分桶（failed / slow / healthy）、异步进度查询。
- `account-health-sweep-apply`：基于体检结果的批量停用与批量删除。

### Modified Capabilities

<!-- 无。处置复用既有 bulk-update / batch-delete 的写库路径。 -->

## Impact

- **数据库**：新增 `account_health_sweeps`、`account_health_sweep_items` 两张表。不改动 `accounts` / `groups`。
- **后端**：
  - `ent/schema` 两个新 schema + 迁移 SQL（`//go:embed *.sql` 自动收录）。
  - `internal/service/account_health_sweep_service.go`：编排、并发、分桶、处置。
  - `internal/handler/admin/account_health_sweep_handler.go` + `routes/admin.go`。
  - `account_test_service.go`：`TestEvent` / `ScheduledTestResult` 增加 `HTTPStatus`（additive）。
- **上游影响**：一次体检对该分组每个账号发 1 次探活请求，并发默认 5。
- **前端**：`AccountsView.vue`、`api/admin/accounts.ts`、`types`、中英文 i18n。
- **不改动**：调度器选号、网关热路径、既有 `/:id/test`。
