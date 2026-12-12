"""Start the guarded release as a detached server-side job and persist its exit code."""
import json
import os
import pathlib
import subprocess
import sys

os.umask(0o077)
stage = pathlib.Path(__file__).resolve().parent
if '--worker' in sys.argv:
    result = subprocess.run(['bash', str(stage / 'deploy.sh')], cwd=stage)
    (stage / 'deploy.exit').write_text(str(result.returncode), encoding='utf-8')
    sys.exit(result.returncode)
assert not (stage / 'deploy.pid').exists(), 'Deployment already launched; inspect before retry'
with (stage / 'deployment.log').open('wb') as log:
    child = subprocess.Popen([sys.executable, str(stage / 'launch.py'), '--worker'], cwd=stage,
                             stdin=subprocess.DEVNULL, stdout=log, stderr=subprocess.STDOUT, start_new_session=True)
(stage / 'deploy.pid').write_text(str(child.pid), encoding='utf-8')
print(json.dumps({'pid': child.pid, 'stage': str(stage), 'launched': True}), flush=True)
