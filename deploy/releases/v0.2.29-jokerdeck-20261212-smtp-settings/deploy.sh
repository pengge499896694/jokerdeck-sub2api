#!/usr/bin/env bash
set -Eeuo pipefail
umask 077
stage=/opt/sub2api/staging/v0.2.29-jokerdeck-20261212-smtp-settings
exec 9>/opt/sub2api/.release.lock
flock -n 9 || { printf 'Another release is running.\n' >&2; exit 1; }
python3 "$stage/backup.py"
python3 "$stage/rehearse.py"
switched=0
rollback_if_needed() {
  rc=$?
  if (( rc != 0 && switched )); then
    python3 "$stage/rollback.py" || printf 'Automatic rollback needs inspection; keep both containers.\n' >&2
  fi
  exit "$rc"
}
trap rollback_if_needed ERR
python3 "$stage/deploy.py" start
python3 "$stage/deploy.py" verify
python3 "$stage/deploy.py" feature_verify
python3 "$stage/canvas_verify.py"
python3 "$stage/retirement_verify.py"
python3 "$stage/pool_guides_verify.py"
python3 "$stage/monitor_verify.py"
python3 "$stage/smtp_settings_verify.py"
python3 "$stage/deploy.py" assets
python3 "$stage/deploy.py" switch
switched=1
python3 "$stage/smtp_settings_verify.py" --public
python3 "$stage/retirement_verify.py" --public
python3 "$stage/pool_guides_verify.py" --public
python3 "$stage/monitor_verify.py" --public
python3 "$stage/deploy.py" observe 600
python3 "$stage/deploy.py" finalize
python3 "$stage/deploy.py" retire
python3 "$stage/postflight.py"
trap - ERR
printf '0.2.29 SMTP settings fix release completed.\n'
