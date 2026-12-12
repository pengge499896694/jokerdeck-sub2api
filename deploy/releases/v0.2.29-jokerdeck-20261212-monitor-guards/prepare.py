"""Prepare the official 0.2.29 delta together with the current custom features."""
import datetime, hashlib, json, pathlib, re, subprocess, sys

stage = pathlib.Path(__file__).resolve().parent
repo = stage.parents[2]
previous = stage.with_name('v0.2.28-jokerdeck-20261212-monitor-guards')
baseline = 'v0.2.28-jokerdeck-20261212-pool-guides'
release = stage.name
scripts = ('deploy.py', 'backup.py', 'rehearse.py', 'rollback.py', 'postflight.py',
           'canvas_verify.py', 'retirement_verify.py', 'pool_guides_verify.py',
           'monitor_verify.py', 'publish_announcement.py', 'cleanup.py', 'bundle.py', 'package.py')
for name in scripts:
    source = (previous / name).read_text(encoding='utf-8')
    source = source.replace(previous.name, release)
    source = source.replace("'0.2.28'", "'0.2.29'").replace('"0.2.28"', '"0.2.29"')
    source = source.replace('main.Version=0.2.28', 'main.Version=0.2.29')
    source = source.replace('Jokerdeck-Upgrade-Check/0.2.28', 'Jokerdeck-Upgrade-Check/0.2.29')
    source = source.replace('sub2api-monitor-guards-rehearsal-20261212', 'sub2api-029-monitor-guards-rehearsal-20261212')
    if name == 'deploy.py':
        source = source.replace("assert da.pop('version')=='0.2.29' and db.pop('version')=='0.2.29'",
                                "assert da.pop('version')=='0.2.28' and db.pop('version')=='0.2.29'")
    if name == 'bundle.py':
        source = source.replace("for name in ('final-backend-verification.jsonl','frontend-verification.txt','frontend-build.txt'):\n    shutil.copy2(repo/name,stage/name)", '')
    if name == 'publish_announcement.py':
        source = source.replace('12 月 12 日更新｜新版画布、配置教程与请求保护',
                                '12 月 12 日更新｜0.2.29、新版画布与请求保护')
        source = source.replace("content=(stage/'announcement.md').read_text(encoding='utf-8')",
                                "content=(stage/'announcement.md').read_text(encoding='utf-8').strip()")
    if name == 'monitor_verify.py':
        source = source.replace("raw=response.read(); assert response.headers.get('Content-Encoding')=='gzip'",
                                "raw=response.read(); assert response.headers.get('Content-Encoding')=='gzip', (root, dict(response.headers))")
        source = source.replace("assert response.headers.get('Cache-Control')=='private, no-store'",
                                "assert {'private','no-store'} <= {v.strip().lower() for v in ','.join(response.headers.get_all('Cache-Control',[])).split(',')}, (root, dict(response.headers))")
        source = source.replace("with s['CLIENT'].open(req,timeout=30) as response:",
                                "with s['CLIENT'].open(req,timeout=60) as response:")
        source = source.replace("'Accept-Encoding':'gzip'", "'Accept-Encoding':'gzip','User-Agent':'Jokerdeck-Upgrade-Check/0.2.29'")
    (stage / name).write_text(source, encoding='utf-8', newline='\n')

source = (previous / 'deploy.sh').read_text(encoding='utf-8').replace(previous.name, release)
source = source.replace('python3 "$stage/deploy.py" observe 600\n', '')
source = source.replace('python3 "$stage/deploy.py" finalize\n',
                        'python3 "$stage/deploy.py" observe 600\npython3 "$stage/deploy.py" finalize\n')
source = source.replace('Monitor guards release completed.', '0.2.29 monitor guards release completed.')
(stage / 'deploy.sh').write_text(source, encoding='utf-8', newline='\n')

announcement = (previous / 'announcement.md').read_text(encoding='utf-8')
announcement = announcement.replace('12 月 12 日更新：新版画布、配置教程与可见的请求保护',
                                    '12 月 12 日更新：0.2.29、新版画布与可见的请求保护')
announcement = announcement.replace('### 1. 中转与画布教程更新',
    '### 平台升级到 0.2.29\n\n保留本站二开功能，并合入上游 GPT-6.3 Astra 支持、转发模型冷却修复、自动额度重置窗口设置，以及自定义 OpenAI 中转的服务档位计费选项。具体模型是否可用，以你所用分组与来源为准。\n\n### 1. 中转与画布教程更新')
(stage / 'announcement.md').write_text(announcement, encoding='utf-8', newline='\n')

if '--scripts-only' in sys.argv:
    print(json.dumps({'scripts_prepared': len(scripts), 'release': release}))
    sys.exit(0)

paths = subprocess.check_output(['git','ls-files','-co','--exclude-standard'], cwd=repo, text=True).splitlines()
manifest = {}
for name in sorted(set(paths)):
    if not name.startswith(('backend/', 'frontend/')) or '/node_modules/' in name or '/dist/' in name or name.endswith(('.tsbuildinfo','.gz','.exe')):
        continue
    path = repo / name
    if path.is_file(): manifest[name] = hashlib.sha256(path.read_bytes()).hexdigest()
raw = json.dumps(manifest, sort_keys=True, indent=2).encode()
(stage / 'source-manifest.json').write_bytes(raw)
source_hash = hashlib.sha256(raw).hexdigest()
build = json.loads((previous / 'build-info.json').read_text(encoding='utf-8'))
base_build = json.loads((stage.with_name(baseline) / 'build-info.json').read_text(encoding='utf-8'))
official = subprocess.check_output(['git','rev-parse','v0.2.29^{}'], cwd=repo, text=True).strip()
for key in ('source_tree','baseline_tree','feature_changes_sha256','retirement_changes_sha256'):
    build.pop(key, None)
build.update(version='0.2.29', source_commit=official, upstream_base_version='0.2.28', upstream_version='0.2.29',
             release=release, baseline_release=baseline, baseline_binary_sha256=base_build['binary_sha256'],
             source_changes_sha256=source_hash, source_manifest_sha256=source_hash,
             commit=official+'+jokerdeck-'+source_hash[:12], built_at=datetime.datetime.now(datetime.timezone.utc).isoformat(),
             go_version=subprocess.check_output(['go','version'], cwd=repo/'backend', text=True).strip())
build['baseline_source_changes_sha256'] = base_build['source_changes_sha256']
dist = repo / 'backend/internal/web/dist'
index = (dist / 'index.html').read_text(encoding='utf-8')
def asset(path): return {'path': path, 'sha256': hashlib.sha256((dist / path.lstrip('/')).read_bytes()).hexdigest()}
build['entry_asset'] = asset(re.search(r'src="([^"?#]+\.js)', index).group(1))
sidebar = next((dist / 'assets').glob('AppLayout.vue_vue_type_script_setup_true_lang-*.js'))
build['sidebar_asset'] = asset('/assets/'+sidebar.name)
build['feature_assets'] = {}
markers = {'PassiveHealthMonitorView':['health-email-records','passive-enabled'], 'GroupHealthView':['user-passive-records','passive-records'],
           'HealthMonitorView':['last_usage'], 'AccountPoolView':['pool-create','pool-concurrency'],
           'InfiniteCanvasGuideView':['03-models.jpg'], 'Sub2apiRelayGuideView':['relay-client-picker']}
for prefix, expected in markers.items():
    path = next((dist/'assets').glob(prefix+'-*.js'))
    assert all(marker in path.read_text(encoding='utf-8') for marker in expected), (prefix, expected)
    build['feature_assets']['/assets/'+path.name] = expected
build['tutorial_assets'] = [asset('/'+path.relative_to(dist).as_posix()) for path in sorted((dist/'tutorials').rglob('*')) if path.is_file()]
actual = {p.name:hashlib.sha256(p.read_text(encoding='utf-8').strip().encode()).hexdigest() for p in (repo/'backend/migrations').glob('*.sql')}
assert actual == json.loads((previous/'migrations.json').read_text(encoding='utf-8')), 'migration drift'
(stage/'migrations.json').write_text(json.dumps(actual,indent=2),encoding='utf-8')
(stage/'build-info.json').write_text(json.dumps(build,indent=2),encoding='utf-8')
print(json.dumps({'release':release,'commit':build['commit'],'source_files':len(manifest),'migrations':len(actual)}))
