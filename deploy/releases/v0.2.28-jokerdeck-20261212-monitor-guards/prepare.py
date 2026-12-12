"""Prepare a reproducible, current-workspace release without changing Git index."""
import datetime, hashlib, json, pathlib, re, subprocess

stage = pathlib.Path(__file__).resolve().parent
repo = stage.parents[2]
previous = stage.with_name('v0.2.28-jokerdeck-20261212-pool-guides')
release = stage.name
old = previous.name
for name in ('deploy.py', 'backup.py', 'rehearse.py', 'rollback.py', 'postflight.py', 'canvas_verify.py', 'retirement_verify.py', 'pool_guides_verify.py'):
    source = (previous / name).read_text(encoding='utf-8')
    source = source.replace('v0.2.28-jokerdeck-20261212-retire-recharge', 'BASELINE_RELEASE_PLACEHOLDER')
    source = source.replace(old, release).replace('BASELINE_RELEASE_PLACEHOLDER', old)
    source = source.replace('sub2api-pool-guides-rehearsal-20261212', 'sub2api-monitor-guards-rehearsal-20261212')
    if name == 'pool_guides_verify.py':
        start = source.index('if public:\n # One authorized send')
        end = source.index("target='public-pool-guides-verification.json'", start)
        source = source[:start] + source[end:]
    (stage / name).write_text(source, encoding='utf-8', newline='\n')
manifest = {}
paths = subprocess.check_output(['git', 'ls-files', '-co', '--exclude-standard'], cwd=repo, text=True).splitlines()
for name in sorted(set(paths)):
    if not name.startswith(('backend/', 'frontend/')) or '/node_modules/' in name or '/dist/' in name or name.endswith(('.tsbuildinfo', '.gz', '.exe')):
        continue
    path = repo / name
    if path.is_file(): manifest[name] = hashlib.sha256(path.read_bytes()).hexdigest()
raw = json.dumps(manifest, sort_keys=True, indent=2).encode()
(stage / 'source-manifest.json').write_bytes(raw)
source_hash = hashlib.sha256(raw).hexdigest()
build = json.loads((previous / 'build-info.json').read_text(encoding='utf-8'))
build.update(release=release, baseline_release=old, baseline_binary_sha256=build['binary_sha256'], source_changes_sha256=source_hash,
    source_manifest_sha256=source_hash, commit=build['source_commit']+'+monitor-guards-'+source_hash[:12], built_at=datetime.datetime.now(datetime.timezone.utc).isoformat())
dist = repo / 'backend/internal/web/dist'
index = (dist / 'index.html').read_text(encoding='utf-8')
entry = re.search(r'src="([^"?#]+\.js)', index).group(1)
def asset(path): return {'path': path, 'sha256': hashlib.sha256((dist / path.lstrip('/')).read_bytes()).hexdigest()}
build['entry_asset'] = asset(entry)
sidebar = next((dist / 'assets').glob('AppLayout.vue_vue_type_script_setup_true_lang-*.js'))
build['sidebar_asset'] = asset('/assets/'+sidebar.name)
build['feature_assets'] = {}
markers = {'PassiveHealthMonitorView': ['health-email-records', 'passive-enabled'], 'GroupHealthView': ['user-passive-records', 'passive-records'], 'HealthMonitorView': ['last_usage'], 'AccountPoolView': ['pool-create', 'pool-concurrency'], 'InfiniteCanvasGuideView': ['03-models.jpg'], 'Sub2apiRelayGuideView': ['relay-client-picker']}
for prefix, expected in markers.items():
    path = next((dist / 'assets').glob(prefix+'-*.js'))
    assert all(marker in path.read_text(encoding='utf-8') for marker in expected), (prefix, expected)
    build['feature_assets']['/assets/'+path.name] = expected
build['tutorial_assets'] = [asset('/'+str(path.relative_to(dist)).replace('\\', '/')) for path in sorted((dist/'tutorials').rglob('*')) if path.is_file()]
for name in ('migrations.json',): (stage/name).write_bytes((previous/name).read_bytes())
actual_migrations = {p.name: hashlib.sha256(p.read_bytes().decode('utf-8').strip().encode()).hexdigest() for p in (repo/'backend/migrations').glob('*.sql')}
assert actual_migrations == json.loads((stage/'migrations.json').read_text(encoding='utf-8')), 'migration drift'
(stage/'build-info.json').write_text(json.dumps(build, indent=2), encoding='utf-8')
print(json.dumps({'release': release, 'commit': build['commit'], 'source_files': len(manifest), 'feature_assets': len(build['feature_assets']), 'migrations': len(actual_migrations)}))
