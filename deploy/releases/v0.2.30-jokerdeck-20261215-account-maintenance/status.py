"""Read the deployment's progress without exposing application environment variables."""
import datetime
import json
import pathlib
import subprocess

stage = pathlib.Path(__file__).resolve().parent
launch = json.loads((stage / 'launch.json').read_text())
report = {'at': datetime.datetime.now(datetime.timezone.utc).isoformat(),
          'launcher_alive': pathlib.Path('/proc/' + str(launch['pid'])).exists(),
          'phases': {name: (stage / name).exists() for name in ['rehearsal.json', 'verification.json',
                     'account-maintenance-verification.json', 'old-assets.json', 'switch-time.txt',
                     'public-account-maintenance-verification.json', 'observation.json', 'final-report.json']}}
exit_file = stage / 'deploy.exit'
report['exit_code'] = int(exit_file.read_text()) if exit_file.exists() else None
new = 'sub2api-v0.2.30-jokerdeck-20261215-account-maintenance'
result = subprocess.run(['docker', 'inspect', new], capture_output=True, text=True)
if result.returncode == 0:
    container = json.loads(result.stdout)[0]
    report['candidate'] = {'running': container['State']['Running'], 'restarts': container['RestartCount'],
                           'health': container['State'].get('Health', {}).get('Status')}
report['new_upstreams'] = pathlib.Path('/opt/edge/nginx.conf').read_text().count('http://' + new + ':8080;')
monitor = stage / 'monitor.jsonl'
if monitor.exists():
    rows = [json.loads(line) for line in monitor.read_text().splitlines() if line.strip()]
    report['observed_checks'] = sum(len(row.get('origin', {})) + len(row.get('public', {})) for row in rows)
    report['observation_rows'] = len(rows)
    report['observation_failures'] = [row['failure'] for row in rows if 'failure' in row]
    if rows:
        report['observation_elapsed_seconds'] = int((datetime.datetime.now(datetime.timezone.utc) - datetime.datetime.fromisoformat(rows[0]['at'])).total_seconds())
if report['exit_code'] not in (None, 0):
    report['failure_log_tail'] = (stage / 'deployment.log').read_text(errors='replace')[-3000:]
print(json.dumps(report, ensure_ascii=False))
