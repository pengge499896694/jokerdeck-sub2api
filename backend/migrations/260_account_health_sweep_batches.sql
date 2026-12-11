-- 多分组巡检：一次"巡检所选分组"会为每个分组各建一条 sweep，
-- 用 batch_id 把它们归为同一次巡检，从而共用预算、进度与账单汇总。
--
-- 采用"分组各一条 sweep"而不是一张新的大表，是为了完整复用既有的
-- 单分组巡检逻辑（分桶、停用/删除、进度轮询），只在任务级别加聚合。

ALTER TABLE account_health_sweeps
    ADD COLUMN IF NOT EXISTS batch_id UUID NULL;

-- 按批次回查全部子任务（进度与账单汇总）。
CREATE INDEX IF NOT EXISTS idx_account_health_sweeps_batch
    ON account_health_sweeps (batch_id, group_id);

-- 批次级预算：同一次巡检的多个分组共享一个额度上限，避免"每组各给一份"导致总成本翻倍。
CREATE TABLE IF NOT EXISTS account_health_sweep_batches (
    id             UUID         PRIMARY KEY,
    -- 发起方：admin 由后台承担费用，user 由站内余额结算（沿用付费探测）。
    initiator      VARCHAR(16)  NOT NULL DEFAULT 'admin',
    initiator_id   BIGINT       NOT NULL DEFAULT 0,
    status         VARCHAR(20)  NOT NULL DEFAULT 'running',
    -- 本次巡检的总预算上限（美元）。0 表示不限。
    budget_usd     DOUBLE PRECISION NOT NULL DEFAULT 0,
    -- 已发出的真实请求与已计价费用，跑完后即为最终账单。
    requests       BIGINT       NOT NULL DEFAULT 0,
    cost_usd       DOUBLE PRECISION NOT NULL DEFAULT 0,
    error_message  TEXT         NOT NULL DEFAULT '',
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    finished_at    TIMESTAMPTZ  NULL
);

CREATE INDEX IF NOT EXISTS idx_account_health_sweep_batches_created
    ON account_health_sweep_batches (created_at DESC);
