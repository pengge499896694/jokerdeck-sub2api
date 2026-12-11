-- 被动健康监控：用真实用户请求的首字耗时作为零成本探针。
--
-- 设计要点：
--   1. 不额外发任何探测请求，全部数据来自转发成功路径上已有的 first_token_ms。
--   2. 单次超阈值不停用：只有连续 N 次超阈值才停用（避免长上下文等等待误判）。
--   3. 阈值相对账号自身基线，避免思考型模型正常首字就高而被误停。
--   4. 同一窗口内大面积账号异常判定为上游故障，只告警不停用（全局保护）。

CREATE TABLE IF NOT EXISTS account_health_ttft_samples (
    id             BIGSERIAL PRIMARY KEY,
    account_id     BIGINT       NOT NULL,
    model          VARCHAR(100) NOT NULL DEFAULT '',
    ttft_ms        INTEGER      NOT NULL,
    -- 该次采样使用的判定阈值 = max(absolute_floor, baseline * factor)
    threshold_ms   INTEGER      NOT NULL DEFAULT 0,
    -- 该次采样是否超出阈值（超阈值才计入连续计数）
    breach         BOOLEAN      NOT NULL DEFAULT FALSE,
    -- 判定发生时的连续超阈值次数（含本次）
    breach_streak  INTEGER      NOT NULL DEFAULT 0,
    sampled_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- 按账号回看最近一段时间的采样，用于连续计数与基线计算。
CREATE INDEX IF NOT EXISTS idx_account_health_ttft_samples_account_time
    ON account_health_ttft_samples (account_id, sampled_at DESC);

-- 全局保护需要按时间窗口统计"多少账号在超阈值"。
CREATE INDEX IF NOT EXISTS idx_account_health_ttft_samples_time_breach
    ON account_health_ttft_samples (sampled_at DESC, breach, account_id);

-- 保留窗口：采样是高频数据，只保留最近 7 天。
CREATE INDEX IF NOT EXISTS idx_account_health_ttft_samples_time
    ON account_health_ttft_samples (sampled_at);

-- 自动停用/复活事件，用于审计与"为什么停的号"追溯。
CREATE TABLE IF NOT EXISTS account_health_auto_events (
    id             BIGSERIAL PRIMARY KEY,
    account_id     BIGINT       NOT NULL,
    account_name   VARCHAR(100) NOT NULL DEFAULT '',
    -- auto_disabled / auto_restored / streak_reset / protected_skip
    event          VARCHAR(32)  NOT NULL,
    reason         VARCHAR(32)  NOT NULL DEFAULT '',
    model          VARCHAR(100) NOT NULL DEFAULT '',
    ttft_ms        INTEGER      NOT NULL DEFAULT 0,
    threshold_ms   INTEGER      NOT NULL DEFAULT 0,
    breach_streak  INTEGER      NOT NULL DEFAULT 0,
    -- 全局保护触发时的账号占比（0-1），普通事件为 0。
    breach_ratio   DOUBLE PRECISION NOT NULL DEFAULT 0,
    detail         TEXT         NOT NULL DEFAULT '',
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_account_health_auto_events_account_time
    ON account_health_auto_events (account_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_account_health_auto_events_time
    ON account_health_auto_events (created_at DESC);

-- 分组"无可用账号"告警去重：同一分组持续故障只发一次邮件，
-- 恢复后清零，再次故障重新通知。
CREATE TABLE IF NOT EXISTS account_health_group_alerts (
    group_id        BIGINT      PRIMARY KEY,
    group_name      VARCHAR(100) NOT NULL DEFAULT '',
    alerted_at      TIMESTAMPTZ NULL,
    recovered_at    TIMESTAMPTZ NULL,
    last_checked_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
