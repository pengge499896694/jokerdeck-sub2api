"""Run the guarded deployment independently of the SSH connection."""
import datetime
import json
import pathlib
import subprocess
import sys

stage = pathlib.Path(__file__).resolve().parent
assert stage == pathlib.Path('/opt/sub2api/staging/v0.2.30-jokerdeck-20261215-account-maintenance')
resuming = '--resume' in sys.argv
if resuming:
    previous = json.loads((stage / 'launch.json').read_text())
    assert not pathlib.Path('/proc/' + str(previous['pid'])).exists(), 'Previous deployment is still running'
    assert (stage / 'deploy.exit').read_text().strip() == '1'
    assert not (stage / 'switch-time.txt').exists(), 'Resume must be before traffic switched'
    (stage / 'initial-launch.json').write_text(json.dumps(previous))
    (stage / 'initial-deploy.exit').write_text((stage / 'deploy.exit').read_text())
    (stage / 'deploy.exit').unlink()
else:
    assert not (stage / 'launch.json').exists(), 'Deployment already launched; inspect its state'
script = stage / ('resume-deploy.sh' if resuming else 'deploy.sh')
subprocess.run(['bash', '-n', str(script)], check=True)
subprocess.run(['python3', '-m', 'compileall', '-q', str(stage)], check=True)
with (stage / 'deployment.log').open('ab' if resuming else 'wb') as log:
    process = subprocess.Popen(['bash', str(script)], stdin=subprocess.DEVNULL,
                               stdout=log, stderr=subprocess.STDOUT, start_new_session=True)
report = {'pid': process.pid, 'started_at': datetime.datetime.now(datetime.timezone.utc).isoformat(), 'resuming': resuming}
(stage / 'launch.json').write_text(json.dumps(report))
print(json.dumps(report))
