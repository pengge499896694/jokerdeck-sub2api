# Jokerdeck sub2api v0.2.28 零停机升级

北京时间 2026-12-12 执行。本次是在**已部署的 `v0.2.28-jokerdeck-20261211-health-cost-controls-refined` 之上**继续叠加 `upgrade/v0.2.28` 分支最新代码（commit `92ae999890ab2337c120596843dab4aadb8c6bb6`），保留当前全部 Jokerdeck 二开能力（客户端节点、供应商策略、画布/无限画布、财务面板、闲鱼店铺、反馈、会话日志、渠道监控、管理员 API Key、店铺页文案、充值中心/订单入口关闭、健康巡检等）。

## 变更内容

- 合并 upstream v0.2.28（含 2026-12-07 `Merge tag 'v0.2.28'`）。
- 新增被动首字延迟健康监控（passive first-token monitoring）与多分组巡检（multi-group sweep）：
  - 新增迁移（候选启动时自动应用，纯新增、可回滚）：
    - `259_account_health_passive.sql`：`account_health_ttft_samples`、`account_health_auto_events`、`account_health_group_alerts` 表及索引
    - `260_account_health_sweep_batches.sql`：`account_health_sweeps.batch_id` 列、`account_health_sweep_batches` 表
  - 新增前端：`GroupHealthView.vue`、`GroupHealthCard`、HealthSweep 批量面板、`PaidGroupProbe`、`HealthMonitorView`（admin）等页面与测试。
- 保留当前线上所有功能；仅修复了两个测试桩问题（`internal/server/api_contract_test.go` 补 `GetAccountUsageDetail` stub；`GroupHealthView.spec.ts` i18n locale mock 改用真实 ref），以及按惯例重建无限画布静态资源。

## 兼容性与回滚安全性

- 259/260 均为**纯新增**（`CREATE TABLE IF NOT EXISTS` / `ADD COLUMN IF NOT EXISTS` + 新索引），不改动既有列。
- 候选容器启动时自动应用上述两个迁移；旧版本二进制启动时：
  - 对自己已知的 001–258 迁移做校验和校验（与部署前一致，已通过校验）；
  - 忽略 DB 中它不认识的 259/260 行（迁移器只校验自身清单，不会因多出来的行报错）。
- 因此部署后若回滚，旧容器可正常启动，新增表全部闲置，无损。
- 数据库备份由 `backup.py` 完成（pg_dump 自定义格式 + schema.sql），并在隔离网络 `sub2api-migration-rehearsal-jokerdeck-20261212` 中完整恢复验证。

## 发布流程

```sh
scp sub2api.gz SHA256SUMS migrations.json build-info.json \
    deploy.py deploy.sh backup.py rehearse.py rollback.py postflight.py test_deploy.py \
    root@<server>:/opt/sub2api/staging/v0.2.28-jokerdeck-20261212/
ssh root@<server> python3 /opt/sub2api/staging/v0.2.28-jokerdeck-20261212/backup.py
ssh root@<server> python3 /opt/sub2api/staging/v0.2.28-jokerdeck-20261212/rehearse.py
ssh root@<server> bash   /opt/sub2api/staging/v0.2.28-jokerdeck-20261212/deploy.sh
```

`deploy.sh` 依次执行：备份校验 → 构建候选镜像（base 复用线上活动镜像，只替换 `/app/sub2api`）→ 候选健康检查 → 校验新迁移已应用 → 认证接口对比（线上容器 vs 候选）→ 静态资源（含旧 hash 兼容路径）→ nginx graceful reload 切流 → 600 秒观察窗口 → 收尾（compose/current.env/.deploy-state 同步）→ 排空旧 nginx worker 后优雅停止旧容器（保留，不删除）。

## 回滚

```sh
python3 /opt/sub2api/staging/v0.2.28-jokerdeck-20261212/rollback.py
```

回滚会重新指向旧容器并恢复 nginx/compose/env 备份；旧容器默认已停止，可用 `docker start` 拉起。

## 发布记录

- 发布日期：2026-12-12（UTC+8）
- 源码 commit：`92ae999890ab2337c120596843dab4aadb8c6bb6`（`upgrade/v0.2.28`）
- 迁移基线：部署前 319 个迁移 checksum 与线上 `schema_migrations` 完全一致（含已应用的 `257`/`258`）；本次新增 `259`/`260`。
- 前端测试：vitest 全部通过；`vue-tsc -b` 与 `go test -tags=unit ./...`全部通过。
