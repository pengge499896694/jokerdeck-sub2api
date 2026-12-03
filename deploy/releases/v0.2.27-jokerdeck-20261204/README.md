# Jokerdeck sub2api v0.2.27 Zero-Downtime Upgrade

This release upgrades the Jokerdeck-modified sub2api relay from upstream
`v0.2.26` to upstream `v0.2.27` while preserving every Jokerdeck custom
extension (client node policy/subscription, provider policy, commerce links,
optimized canvas, finance panel, Xianyu recharge orders, self channel monitors,
feedback tickets, conversation logs, custom admin API keys, storefront copy,
and the disabled recharge-center routes).

The target topology is the verified production layout: current app
`sub2api-v0.2.26-jokerdeck-20261129`, edge proxy `edge-nginx`, 11 configured
site upstreams, and the single-file Nginx bind mount at
`/opt/edge/nginx.conf`.

v0.2.27 adds no database migrations. The applied schema stays at the same 315
migration checksums shipped with the v0.2.26 release.

## Server-side sequence

The driver never stops, recreates, or restarts the active app or Nginx before
traffic switches. It tags the active runtime image, builds a candidate that
only replaces `/app/sub2api`, starts it beside production with the identical
environment, mounts, networks, runtime limits, logging and healthcheck, then
verifies it directly. It then checks the legacy hashed frontend assets, writes
`/opt/edge/nginx.conf` in place (preserving the bind-mount inode), runs
`nginx -t`, and performs a graceful `nginx -s reload` so all 11 upstreams move
to the candidate. The previous app stays available for rollback until the old
Nginx workers have drained.

Stage the Linux amd64 binary (`sub2api.gz`), `SHA256SUMS`, `migrations.json`,
`build-info.json` and these release scripts under
`/opt/sub2api/staging/v0.2.27-jokerdeck-20261204/`, then:

```sh
sudo python3 /opt/sub2api/staging/v0.2.27-jokerdeck-20261204/backup.py
sudo python3 /opt/sub2api/staging/v0.2.27-jokerdeck-20261204/rehearse.py
sudo bash /opt/sub2api/staging/v0.2.27-jokerdeck-20261204/deploy.sh
```

`backup.py` captures the active container inspect, environment, Compose state,
Nginx config and a verified full PostgreSQL dump. `rehearse.py` restores that
dump into an isolated, network-less PostgreSQL and proves the migration
checksums match. `deploy.sh` refuses to continue if any production assumption
has drifted.

## Verification gates

- Candidate health and `--version` report `0.2.27`.
- 27 authenticated Jokerdeck API comparisons against the active app; values
  must be identical and public settings may differ only by `version`.
- Frontend routes plus optimized-canvas and infinite-canvas assets load from
  the candidate, and old hashed assets are served through Nginx compatibility
  paths.
- 11 origin checks and representative public-domain checks return 200.
- Unauthenticated relay probes return 401 rather than routing to an upstream.
- After cutover, a 10-minute observation window requires zero Nginx 502/504,
  zero upstream transport errors, an unchanged Nginx start time, and no
  candidate panic/fatal/OOM/restart.
- Nginx is never restarted and the active container is never recreated. A
  failed post-switch check restores the backed-up upstream and keeps the
  candidate running until old workers drain.

Rollback command:

```sh
python3 /opt/sub2api/staging/v0.2.27-jokerdeck-20261204/rollback.py
```

Release evidence: `/opt/sub2api/staging/v0.2.27-jokerdeck-20261204/final-report.json`.

## Upstream v0.2.27 behavior changes

- Gemini 4 Argon/Carbon input, output, and cache-read prices are doubled.
- Content-audit exclusion for configured accounts defers request auditing
  until account selection; resources consumed by a blocked request are not
  rolled back.
- An OpenAI upstream connection reset before first output is retried once on
  the same account, so upstream billing may occur twice.
- Responses-to-Anthropic conversion raises `max_tokens` automatically for
  thinking.
- Codex-generated configuration changes sandbox networking behavior.
- Hidden Codex auto mode can now be billed normally.
- Antigravity `cache_read` token billing composition changes.
