# Jokerdeck Storefront UI Release

This frontend-only release disables the user/admin recharge-center routes and
adds the QQ contact notice to Store Sales. Relay handlers, payment APIs,
database schema and runtime resources are unchanged. It targets the verified
production topology: current app `sub2api-v0.2.25-storefront-20261126`, edge proxy
`edge-nginx`, 11 configured site upstreams, and the single-file Nginx bind mount
at `/opt/edge/nginx.conf`.

The server-side driver never stops the active app before switching. It builds a
candidate from the existing runtime image, verifies the current database
migration checksums without applying migrations, tests the candidate directly,
then validates and gracefully reloads Nginx. The previous healthy app remains
available for rollback through the observation window.

Stage the Linux amd64 binary, `SHA256SUMS`, `migrations.json`, `build-info.json`
and these release scripts under `/opt/sub2api/staging/v0.2.26-jokerdeck-20261129/`.
Then create a fresh protected backup and rehearse the full database restore in
an isolated container with no network:

```sh
sudo python3 /opt/sub2api/staging/v0.2.26-jokerdeck-20261129/backup.py
sudo python3 /opt/sub2api/staging/v0.2.26-jokerdeck-20261129/rehearse.py
sudo bash /opt/sub2api/staging/v0.2.26-jokerdeck-20261129/deploy.sh
```

The sequence is candidate build and health/API/static-asset verification,
legacy hashed-asset preservation, Nginx config test and graceful reload, ten
minutes of health/log observation, final verification, Compose state sync, and
old-worker drain. It never restarts Nginx or recreates the active container. A
post-switch failure invokes the rollback script, which restores the backed-up
upstream and keeps the candidate running until old Nginx workers drain.

Run only if the fresh backup confirms the active container, image, Nginx
configuration, migration checksums, networks and host list still match. The
driver refuses to proceed when any of these assumptions has changed.
