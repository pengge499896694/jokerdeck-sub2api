#!/usr/bin/env bash
set -Eeuo pipefail
umask 077
stage=/opt/sub2api/staging/v0.2.30-jokerdeck-20261215-account-maintenance
exec 9>/opt/sub2api/.release.lock
flock -n 9 || { printf 'Another release is running.\n' >&2; exit 1; }
switched=0
rollback_if_needed() {
  rc=$?
  if (( rc != 0 && switched )); then
    python3 "$stage/rollback.py" || printf 'Automatic rollback needs inspection; retain both containers.\n' >&2
  fi
  printf '%s\n' "$rc" > "$stage/deploy.exit"
  exit "$rc"
}
trap rollback_if_needed ERR
python3 "$stage/backup.py"
python3 "$stage/rehearse.py"
python3 "$stage/deploy.py" start
python3 "$stage/deploy.py" verify
python3 "$stage/health_model_verify.py"
python3 "$stage/desktop_login_verify.py"
python3 "$stage/account_maintenance_verify.py"
python3 "$stage/deploy.py" assets
python3 "$stage/deploy.py" switch
switched=1
python3 "$stage/health_model_verify.py" --public
python3 "$stage/desktop_login_verify.py" --public
python3 "$stage/account_maintenance_verify.py" --public
python3 "$stage/deploy.py" observe 600
python3 "$stage/deploy.py" finalize
python3 - "$stage" <<'PY'
import pathlib,runpy,sys,json
s=runpy.run_path(str(pathlib.Path(sys.argv[1])/'deploy.py'))
remaining=set(json.loads((s['STAGE']/'pre-switch-workers.json').read_text()))&s['workers']()
if remaining: print('Old connections still draining; previous app retained running.',flush=True)
else:s['retire']()
PY
python3 "$stage/postflight.py"
trap - ERR
printf '0\n' > "$stage/deploy.exit"
printf 'Account maintenance release completed.\n'
