"""Read-only deployment progress; credentials never leave the server."""
import datetime
import json
import pathlib
import runpy

stage = pathlib.Path('/opt/sub2api/staging/v0.2.29-jokerdeck-20261212-email-records')
scripts = runpy.run_path(str(stage / 'deploy.py'), run_name='release-status')
phases = ['rehearsal.json', 'verification.json', 'feature-verification.json', 'email-records-verification.json',
          'switch-time.txt', 'public-email-records-verification.json', 'observation.json', 'retired.json', 'final-report.json']
report = {'at': datetime.datetime.now(datetime.timezone.utc).isoformat(),
          'completed': [name for name in phases if (stage / name).exists()],
          'exit': (stage / 'deploy.exit').read_text().strip() if (stage / 'deploy.exit').exists() else None}
dump = scripts['BACKUP'] / 'database.dump'
report['backup_bytes'] = dump.stat().st_size if dump.exists() else 0
if (stage / 'deploy.pid').exists():
    report['job_running'] = pathlib.Path('/proc/' + (stage / 'deploy.pid').read_text().strip()).exists()
if (stage / 'switch-time.txt').exists():
    stats, gateway, transport, fatal = scripts['log_report']()
    app = scripts['inspect'](scripts['NEW'])
    report.update(cutover_at=(stage / 'switch-time.txt').read_text().strip(),
                  health=app['State'].get('Health', {}).get('Status'), restarts=app['RestartCount'],
                  statuses=dict(stats), transport_errors=transport, fatal_lines=len(fatal),
                  health_samples=len((stage / 'monitor.jsonl').read_text().splitlines()) if (stage / 'monitor.jsonl').exists() else 0)
if report['exit'] not in (None, '0'):
    report['failure_tail']=(stage / 'deployment.log').read_text()[-5000:]
print(json.dumps(report), flush=True)
