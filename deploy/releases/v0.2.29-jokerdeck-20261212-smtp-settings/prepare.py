"""Prepare the SMTP settings fix using the verified 0.2.29 release workflow."""
import datetime
import hashlib
import json
import pathlib
import re
import subprocess

stage = pathlib.Path(__file__).resolve().parent
repo = stage.parents[2]
baseline = 'v0.2.29-jokerdeck-20261212-monitor-guards'
release = stage.name
previous = stage.with_name(baseline)
scripts = ['backup.py', 'rehearse.py', 'deploy.py', 'rollback.py', 'postflight.py',
           'canvas_verify.py', 'retirement_verify.py', 'pool_guides_verify.py',
           'monitor_verify.py', 'runtime_guards_verify.py', 'package.py', 'bundle.py']
for name in scripts:
    text = (previous / name).read_text(encoding='utf-8')
    text = text.replace(baseline, release)
    text = text.replace('v0.2.28-jokerdeck-20261212-pool-guides', baseline)
    text = text.replace('sub2api-029-monitor-guards-rehearsal-20261212',
                        'sub2api-029-smtp-settings-rehearsal-20261212')
    text = text.replace("assert da.pop('version')=='0.2.28' and db.pop('version')=='0.2.29'",
                        "assert da.pop('version')=='0.2.29' and db.pop('version')=='0.2.29'")
    (stage / name).write_text(text, encoding='utf-8', newline='\n')
script = (previous / 'deploy.sh').read_text(encoding='utf-8').replace(baseline, release)
script = script.replace('python3 "$stage/publish_announcement.py"\n', '')
script = script.replace('python3 "$stage/deploy.py" assets\n',
                        'python3 "$stage/smtp_settings_verify.py"\npython3 "$stage/deploy.py" assets\n')
script = script.replace('switched=1\n', 'switched=1\npython3 "$stage/smtp_settings_verify.py" --public\n')
script = script.replace('0.2.29 monitor guards release completed.', '0.2.29 SMTP settings fix release completed.')
(stage / 'deploy.sh').write_text(script, encoding='utf-8', newline='\n')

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
             built_at=datetime.datetime.now(datetime.timezone.utc).isoformat())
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
    assert all(marker in path.read_text(encoding='utf-8') for marker in markers), prefix
    features['/assets/' + path.name] = markers
settings = next((dist / 'assets').glob('SettingsView-*.js'))
assert 'smtp-password' in settings.read_text(encoding='utf-8')
features['/assets/' + settings.name] = ['smtp-password']
build['feature_assets'] = features
build['tutorial_assets'] = [asset('/' + path.relative_to(dist).as_posix()) for path in sorted((dist / 'tutorials').rglob('*')) if path.is_file()]
migrations = {path.name: hashlib.sha256(path.read_text(encoding='utf-8').strip().encode()).hexdigest() for path in (repo / 'backend/migrations').glob('*.sql')}
assert migrations == json.loads((previous / 'migrations.json').read_text(encoding='utf-8')), 'migration drift'
(stage / 'migrations.json').write_text(json.dumps(migrations, indent=2), encoding='utf-8')
(stage / 'build-info.json').write_text(json.dumps(build, indent=2), encoding='utf-8')
print(json.dumps({'release': release, 'source_commit': commit, 'source_files': len(manifest), 'migrations': len(migrations)}))
