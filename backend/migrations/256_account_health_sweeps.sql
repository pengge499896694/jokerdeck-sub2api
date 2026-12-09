-- 分组账号体检（Account Health Sweep）
-- 一次体检 = 一个 sweep 任务；每个账号一条明细，记录探活状态码、耗时与分桶结论。

CREATE TABLE IF NOT EXISTS account_health_sweeps (
    id                BIGSERIAL PRIMARY KEY,
    group_id          BIGINT NOT NULL,
    group_name        VARCHAR(100) NOT NULL DEFAULT '',
    status            VARCHAR(20)  NOT NULL DEFAULT 'pending',
    concurrency       INTEGER      NOT NULL DEFAULT 5,
    slow_threshold_ms INTEGER      NOT NULL DEFAULT 20000,
    timeout_ms        INTEGER      NOT NULL DEFAULT 30000,
    model_id          VARCHAR(100) NULL,
    total             INTEGER      NOT NULL DEFAULT 0,
    succeeded         INTEGER      NOT NULL DEFAULT 0,
    failed_count      INTEGER      NOT NULL DEFAULT 0,
    slow_count        INTEGER      NOT NULL DEFAULT 0,
    healthy_count     INTEGER      NOT NULL DEFAULT 0,
    skipped_count     INTEGER      NOT NULL DEFAULT 0,
    error_message     TEXT         NULL,
    created_by        BIGINT       NOT NULL DEFAULT 0,
    started_at        TIMESTAMPTZ  NULL,
    finished_at       TIMESTAMPTZ  NULL,
    created_at        TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_account_health_sweeps_group_created
    ON account_health_sweeps (group_id, created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_account_health_sweeps_created
    ON account_health_sweeps (created_at);

CREATE TABLE IF NOT EXISTS account_health_sweep_items (
    id                  BIGSERIAL PRIMARY KEY,
    sweep_id            BIGINT NOT NULL REFERENCES account_health_sweeps(id) ON DELETE CASCADE,
    account_id          BIGINT NOT NULL,
    account_name        VARCHAR(100) NOT NULL DEFAULT '',
    platform            VARCHAR(50)  NOT NULL DEFAULT '',
    snapshot_schedulable BOOLEAN     NOT NULL DEFAULT TRUE,
    snapshot_status     VARCHAR(20)  NOT NULL DEFAULT '',
    verdict             VARCHAR(20)  NOT NULL DEFAULT 'skipped',
    http_status         INTEGER      NULL,
    latency_ms          INTEGER      NOT NULL DEFAULT 0,
    error_category      VARCHAR(40)  NOT NULL DEFAULT '',
    error_message       TEXT         NOT NULL DEFAULT '',
    probe_model         VARCHAR(100) NOT NULL DEFAULT '',
    finished_at         TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_account_health_sweep_items_sweep_account
    ON account_health_sweep_items (sweep_id, account_id);
CREATE INDEX IF NOT EXISTS idx_account_health_sweep_items_sweep_verdict
    ON account_health_sweep_items (sweep_id, verdict);
