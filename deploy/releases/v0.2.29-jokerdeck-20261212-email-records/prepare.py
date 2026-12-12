"""Prepare the email record deletion release using the verified blue/green workflow."""
import datetime
import hashlib
import json
import pathlib
import re
import subprocess

stage = pathlib.Path(__file__).resolve().parent
repo = stage.parents[2]
baseline = 'v0.2.29-jokerdeck-20261212-smtp-settings'
prior = 'v0.2.29-jokerdeck-20261212-monitor-guards'
release = stage.name
previous = stage.with_name(baseline)
scripts = ['backup.py', 'rehearse.py', 'deploy.py', 'rollback.py', 'postflight.py', 'package.py', 'bundle.py']
for name in scripts:
    text = (previous / name).read_text(encoding='utf-8').replace(baseline, release).replace(prior, baseline)
    text = text.replace('sub2api-029-smtp-settings-rehearsal-20261212', 'sub2api-029-email-records-rehearsal-20261212')
    if name == 'postflight.py':
        text = '\n'.join(line for line in text.splitlines() if not any(key in line for key in [
            "'pool_guides_verification':", "'public_pool_guides_verification':", "'retirement_verification':", "'public_retirement_verification':"])) + '\n'
        text = text.replace(" 'paid_synthetic_gateway_requests':0,", " 'paid_synthetic_gateway_requests':0,\n 'email_records_verification':json.loads((stage/'email-records-verification.json').read_text()),\n 'public_email_records_verification':json.loads((stage/'public-email-records-verification.json').read_text()),")
    (stage / name).write_text(text, encoding='utf-8', newline='\n')

paths = subprocess.check_output(['git', 'ls-files', '-co', '--exclude-standard'], cwd=repo, text=True).splitlines()
manifest = {}
for name in sorted(set(paths)):
    if not name.startswith(('backend/', 'frontend/')) or '/node_modules/' in name or '/dist/' in name or name.endswith(('.tsbuildinfo', '.gz', '.exe')):
        continue
    path = repo / name
    if path.is_file():
        manifest[name] = hashlib.sha256(path.read_bytes()).hexdigest()
raw = json.dumps(manifest, sort_keys=True, indent=2).encode()
(stage / 'source-manifest.json').write_bytes(raw)
source_hash = hashlib.sha256(raw).hexdigest()
build = json.loads((previous / 'build-info.json').read_text(encoding='utf-8'))
commit = subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=repo, text=True).strip()
build.update(release=release, baseline_release=baseline, source_commit=commit, commit=commit,
             baseline_binary_sha256=build['binary_sha256'], baseline_source_changes_sha256=build['source_changes_sha256'],
             source_changes_sha256=source_hash, source_manifest_sha256=source_hash,
             built_at=datetime.datetime.now(datetime.timezone.utc).isoformat(), source_dirty=False)
dist = repo / 'backend/internal/web/dist'
index = (dist / 'index.html').read_text(encoding='utf-8')
def asset(path):
    return {'path': path, 'sha256': hashlib.sha256((dist / path.lstrip('/')).read_bytes()).hexdigest()}
build['entry_asset'] = asset(re.search(r'src="([^"?#]+\.js)', index).group(1))
sidebar = next((dist / 'assets').glob('AppLayout.vue_vue_type_script_setup_true_lang-*.js'))
build['sidebar_asset'] = asset('/assets/' + sidebar.name)
features = {}
for old_path, markers in build['feature_assets'].items():
    prefix = pathlib.Path(old_path).name.split('-', 1)[0]
    path = next((dist / 'assets').glob(prefix + '-*.js'))
    if prefix == 'PassiveHealthMonitorView':
        markers = markers + ['email-records-batch-delete', 'email-records-select-all']
    assert all(marker in path.read_text(encoding='utf-8') for marker in markers), prefix
    features['/assets/' + path.name] = markers
endpoint = '/health-monitor/email-records/batch-delete'
api_asset = next(path for path in (dist / 'assets').glob('*.js') if endpoint in path.read_text(encoding='utf-8'))
features.setdefault('/assets/' + api_asset.name, []).append(endpoint)
build['feature_assets'] = features
build['tutorial_assets'] = [asset('/' + path.relative_to(dist).as_posix()) for path in sorted((dist / 'tutorials').rglob('*')) if path.is_file()]
migrations = {path.name: hashlib.sha256(path.read_text(encoding='utf-8').strip().encode()).hexdigest() for path in (repo / 'backend/migrations').glob('*.sql')}
assert migrations == json.loads((previous / 'migrations.json').read_text(encoding='utf-8')), 'migration drift'
(stage / 'migrations.json').write_text(json.dumps(migrations, indent=2), encoding='utf-8')
(stage / 'build-info.json').write_text(json.dumps(build, indent=2), encoding='utf-8')
print(json.dumps({'release': release, 'source_commit': commit, 'source_files': len(manifest), 'migrations': len(migrations)}))
