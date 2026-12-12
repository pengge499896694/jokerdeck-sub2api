#!/usr/bin/env bash
set -Eeuo pipefail
umask 077
stage=/opt/sub2api/staging/v0.2.28-jokerdeck-20261212-canvas-media-image
runner="$stage/deploy.py"
exec 9>/opt/sub2api/.release.lock
flock -n 9
switched=0
rollback_if_needed() {
  rc=$?
  if (( rc != 0 && switched )); then
    python3 "$stage/rollback.py" || true
  fi
  exit "$rc"
}
trap rollback_if_needed ERR
docker start sub2api-v0.2.28-jokerdeck-20261212-canvas-media-image
docker update --restart=unless-stopped sub2api-v0.2.28-jokerdeck-20261212-canvas-media-image
for attempt in $(seq 1 60); do
  state=$(docker inspect --format '{{.State.Health.Status}}' sub2api-v0.2.28-jokerdeck-20261212-canvas-media-image)
  if [[ "$state" == healthy ]]; then break; fi
  sleep 2
done
[[ "$state" == healthy ]]
python3 "$runner" verify
python3 "$runner" feature_verify
python3 "$stage/canvas_verify.py"
python3 "$runner" switch
switched=1
python3 "$runner" observe 600
python3 "$runner" finalize
python3 "$runner" retire
python3 "$stage/postflight.py"
trap - ERR
printf 'Canvas image release completed.\n'
