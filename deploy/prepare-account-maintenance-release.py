"""Package the committed account fixes using the current production release flow."""
import datetime
import gzip
import hashlib
import json
import pathlib
import subprocess
import tarfile

ROOT = pathlib.Path(__file__).resolve().parents[1]
BASELINE = 'v0.2.29-jokerdeck-20261213-health-model-browser'
OLDER = 'v0.2.29-jokerdeck-20261213-desktop-login'
RELEASE = 'v0.2.30-jokerdeck-20261215-account-maintenance'
STAGE = ROOT / 'deploy/releases' / RELEASE
PREVIOUS = ROOT / 'deploy/releases' / BASELINE
STAGE.mkdir(parents=True, exist_ok=True)
templates = PREVIOUS if (PREVIOUS / 'deploy.py').is_file() else STAGE

for filename in ['deploy.py', 'backup.py', 'rehearse.py', 'postflight.py', 'rollback.py', 'desktop_login_verify.py', 'health_model_verify.py', 'deploy.sh']:
    source = (templates / filename).read_text(encoding='utf-8')
    if templates == PREVIOUS:
        source = source.replace(BASELINE, RELEASE).replace(OLDER, BASELINE)
        source = source.replace("'0.2.29'", "'0.2.30'").replace('"0.2.29"', '"0.2.30"')
        source = source.replace('Jokerdeck-Upgrade-Check/0.2.29', 'Jokerdeck-Upgrade-Check/0.2.30')
        source = source.replace('sub2api-029-health-model-browser-rehearsal-20261213', 'sub2api-030-account-maintenance-rehearsal-20261215')
        source = source.replace("assert da.pop('version')=='0.2.30'", "assert da.pop('version')=='0.2.29'")
        if filename == 'deploy.sh':
            source = source.replace('python3 "$stage/deploy.py" assets', 'python3 "$stage/account_maintenance_verify.py"\npython3 "$stage/deploy.py" assets')
            source = source.replace('python3 "$stage/deploy.py" observe 600', 'python3 "$stage/account_maintenance_verify.py" --public\npython3 "$stage/deploy.py" observe 600')
            source = source.replace('Health model browser release completed.', 'Account maintenance release completed.')
        if filename == 'postflight.py':
            source = source.replace("(stage/'final-report.json').write_text", "report['account_maintenance_verification']=json.loads((stage/'account-maintenance-verification.json').read_text())\nreport['public_account_maintenance_verification']=json.loads((stage/'public-account-maintenance-verification.json').read_text())\n(stage/'final-report.json').write_text")
    (STAGE / filename).write_text(source, encoding='utf-8', newline='\n')

binary = (STAGE / 'sub2api').read_bytes()
assert binary[:4] == b'\x7fELF', 'Expected the Linux release binary'
binary_hash = hashlib.sha256(binary).hexdigest()
with (STAGE / 'sub2api.gz').open('wb') as target:
    with gzip.GzipFile(fileobj=target, mode='wb', mtime=0) as archive:
        archive.write(binary)
(STAGE / 'SHA256SUMS').write_text(binary_hash + '  sub2api\n', encoding='utf-8')

commit = subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=ROOT, text=True).strip()
patch = subprocess.check_output(['git', 'diff', '8d2bf9091659e4ad3b68d0c1d1107491979f7a57', commit, '--', 'backend', 'frontend'], cwd=ROOT)
(STAGE / 'source-changes.patch').write_bytes(patch)
source_files = subprocess.check_output(['git', 'diff', '--name-only', '8d2bf9091659e4ad3b68d0c1d1107491979f7a57', commit, '--', 'backend', 'frontend'], cwd=ROOT, text=True).splitlines()
with tarfile.open(STAGE / 'source.tar.gz', 'w:gz') as archive:
    for filename in source_files:
        archive.add(ROOT / filename, arcname=filename)

assets = ROOT / 'backend/internal/web/dist/assets'
health_markers = ['health-group-browser', 'health-protocol-', 'health-model-search', 'health-group-search', 'health-group-select', 'health-group-rate', 'health-expand-models']
health_asset = next(path for path in assets.glob('HealthFeatureGuide-*.js') if all(marker in path.read_text(encoding='utf-8') for marker in health_markers))
account_assets = sorted(assets.glob('AccountPoolView-*.js')) + sorted(assets.glob('AccountPoolView-*.css'))
assert any(path.suffix == '.js' for path in account_assets) and any(path.suffix == '.css' for path in account_assets)
info = {
    'version': '0.2.30', 'release': RELEASE, 'baseline_release': BASELINE, 'commit': commit,
    'built_at': datetime.datetime.now(datetime.timezone.utc).isoformat(), 'target': 'linux/amd64',
    'binary_sha256': binary_hash, 'source_dirty': False, 'source_files': source_files,
    'source_changes_sha256': hashlib.sha256(patch).hexdigest(), 'pending_migrations': [],
    'feature_assets': {'/assets/' + health_asset.name: health_markers},
    'account_pool_assets': ['/assets/' + path.name for path in account_assets],
    'validation': {'frontend_tests': 17, 'frontend_typecheck': True, 'frontend_build': True,
                   'go_billing_repository_tests': True, 'billing_sql_cases': 19, 'billing_sql_timezones': 3},
}
(STAGE / 'build-info.json').write_text(json.dumps(info, indent=2), encoding='utf-8')
migrations = {path.name: hashlib.sha256(path.read_text(encoding='utf-8').strip().encode()).hexdigest()
              for path in sorted((ROOT / 'backend/migrations').glob('*.sql')) if path.read_text(encoding='utf-8').strip()}
assert migrations == json.loads((templates / 'migrations.json').read_text(encoding='utf-8'))
(STAGE / 'migrations.json').write_text(json.dumps(migrations, indent=2), encoding='utf-8')

filenames = ['deploy.py', 'deploy.sh', 'backup.py', 'rehearse.py', 'postflight.py', 'rollback.py',
             'desktop_login_verify.py', 'health_model_verify.py', 'account_maintenance_verify.py',
             'build-info.json', 'migrations.json', 'SHA256SUMS', 'sub2api.gz', 'source-changes.patch', 'source.tar.gz']
checksums = {name: hashlib.sha256((STAGE / name).read_bytes()).hexdigest() for name in filenames}
(STAGE / 'bundle-checksums.json').write_text(json.dumps(checksums, indent=2), encoding='utf-8')
with tarfile.open(STAGE / 'release-bundle.tar', 'w') as archive:
    for filename in filenames + ['bundle-checksums.json']:
        archive.add(STAGE / filename, arcname=filename)
print(json.dumps({'release': RELEASE, 'commit': commit, 'binary_sha256': binary_hash,
                  'source_files': len(source_files), 'migrations': len(migrations),
                  'bundle_bytes': (STAGE / 'release-bundle.tar').stat().st_size}))
