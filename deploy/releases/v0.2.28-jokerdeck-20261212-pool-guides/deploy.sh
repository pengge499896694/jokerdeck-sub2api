#!/usr/bin/env bash
set -Eeuo pipefail
umask 077

stage=/opt/sub2api/staging/v0.2.28-jokerdeck-20261212-pool-guides
backup=/opt/sub2api/backups/pre-v0.2.28-jokerdeck-20261212-pool-guides
runner="$stage/deploy.py"

die() {
  printf 'Deployment stopped: %s\n' "$*" >&2
  exit 1
}

[[ -f "$runner" && -f "$stage/rollback.py" && -f "$stage/postflight.py" ]] || die 'release scripts are not staged'
[[ -f "$stage/sub2api.gz" && -f "$stage/SHA256SUMS" && -f "$stage/migrations.json" && -f "$stage/build-info.json" ]] || die 'build bundle is incomplete'

exec 9>/opt/sub2api/.release.lock
flock -n 9 || die "another deployment is running"
python3 "$stage/backup.py"
python3 "$stage/rehearse.py"
[[ -f "$backup/active-inspect.json" && -f "$backup/nginx.conf" && -f "$backup/nginx-inspect.json" && -f "$backup/migrations.json" && -f "$backup/database.dump" ]] || die 'pre-deploy backup is missing'
[[ -f "$stage/rehearsal.json" ]] || die 'isolated full-database restore rehearsal is missing'
switched=0
rollback_if_needed() {
  rc=$?
  if (( rc != 0 )); then
    if (( switched )); then
      printf 'A post-switch step failed; running guarded rollback.\n' >&2
      python3 "$stage/rollback.py" || printf 'Automatic rollback did not complete; keep both app containers running and inspect Nginx.\n' >&2
    else
      printf 'Failure occurred before traffic switch; production upstream was not changed.\n' >&2
    fi
  fi
  exit "$rc"
}
trap rollback_if_needed ERR

python3 "$stage/pool_guides_verify.py" --disable-automatic
python3 "$runner" start
python3 "$runner" verify
python3 "$runner" feature_verify
python3 "$stage/canvas_verify.py"
python3 "$stage/retirement_verify.py"
python3 "$runner" assets
python3 "$stage/pool_guides_verify.py"
python3 "$runner" switch
switched=1
python3 "$runner" observe 600
python3 "$stage/retirement_verify.py" --public
python3 "$stage/pool_guides_verify.py" --public
python3 "$runner" finalize
python3 "$runner" retire
python3 "$stage/postflight.py"

trap - ERR
printf 'Tutorial and account pool release completed. Evidence: %s/final-report.json\n' "$stage"
