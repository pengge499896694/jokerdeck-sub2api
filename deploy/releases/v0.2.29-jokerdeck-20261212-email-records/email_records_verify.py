"""Verify deletion API validation and assets without deleting historical records or sending mail."""
import json
import pathlib
import runpy
import secrets
import sys

stage = pathlib.Path(__file__).resolve().parent
s = runpy.run_path(str(stage / 'deploy.py'), run_name='email-records-verification')
public = '--public' in sys.argv
roots = ['https://' + host for host in s['HOSTS']] if public else [s['base'](s['NEW'])]
report = {'checks': [], 'no_emails_sent': True, 'historical_records_preserved': True}
for root in roots:
    bearer = s['token']()
    path = root + '/api/v1/admin/accounts/health-monitor/email-records'
    code, raw, _ = s['req'](path, bearer)
    assert code == 200
    records = json.loads(raw)['data']['items']
    recorded = {item['id']: item for item in records}
    missing_id = secrets.token_hex(16)
    assert missing_id not in recorded
    for payload, expected in [({'ids': []}, 400), ({'ids': ['smtp_host']}, 400), ({'ids': [missing_id]}, 200)]:
        code, body, _ = s['req'](path + '/batch-delete', bearer, json.dumps(payload).encode())
        assert code == expected, (root, payload, code)
        if expected == 200:
            assert json.loads(body)['data']['deleted'] == 0
        report['checks'].append({'root': root, 'operation': 'batch-delete', 'expected': expected, 'status': code})
    code, _, _ = s['req'](path + '/batch-delete', data=json.dumps({'ids': [missing_id]}).encode())
    assert code == 401, (root, 'unauthenticated deletion', code)
    code, after, _ = s['req'](path, bearer)
    assert code == 200
    remaining = {item['id']: item for item in json.loads(after)['data']['items']}
    assert all(remaining.get(key) == item for key, item in recorded.items()), 'historical records changed'
    build = json.loads((stage / 'build-info.json').read_text())
    for asset, markers in build['feature_assets'].items():
        if pathlib.Path(asset).name.startswith('PassiveHealthMonitorView-') or '/health-monitor/email-records/batch-delete' in markers:
            code, body, headers = s['req'](root + asset)
            assert code == 200 and 'html' not in headers.get('Content-Type', '')
            assert all(marker in body.decode() for marker in markers)
            report['checks'].append({'root': root, 'operation': 'email-records-ui', 'status': code})
(stage / ('public-email-records-verification.json' if public else 'email-records-verification.json')).write_text(json.dumps(report, indent=2), encoding='utf-8')
print(json.dumps({'public': public, 'checks': len(report['checks']), 'historical_records_preserved': True, 'no_emails_sent': True}), flush=True)
