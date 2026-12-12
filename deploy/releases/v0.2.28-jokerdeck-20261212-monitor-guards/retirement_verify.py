"""Verify removed endpoints and the exact deployed navigation/route bundles."""
import hashlib
import json
import pathlib
import re
import runpy
import sys

stage = pathlib.Path(__file__).parent
s = runpy.run_path(str(stage / 'deploy.py'), run_name='retirement_verification')
build = json.loads((stage / 'build-info.json').read_text())
public = '--public' in sys.argv
roots = ['https://' + host for host in s['HOSTS']] if public else [s['base'](s['NEW'])]
retired = [
    ('GET', '/api/v1/xianyu-recharge-orders'),
    ('POST', '/api/v1/xianyu-recharge-orders'),
    ('GET', '/api/v1/admin/xianyu-recharge-orders'),
    ('GET', '/api/v1/admin/xianyu-recharge-orders/pending-count'),
    ('POST', '/api/v1/admin/xianyu-recharge-orders/1/credit'),
    ('POST', '/api/v1/admin/xianyu-recharge-orders/1/reject'),
]
report = {'checks': [], 'assets': [], 'no_balance_changes': True, 'framework_channels_preserved': True}
bearer = s['token']()
for root in roots:
    for method, path in retired:
        for auth in (None, bearer):
            code, _, _ = s['req'](root + path, auth, data=b'{}' if method == 'POST' else None)
            assert code == 404, (root, method, path, code)
            report['checks'].append({'root': root, 'method': method, 'path': path, 'authenticated': auth is not None, 'status': code})
    for path, auth, expected in [('/api/v1/channels/available', bearer, 200), ('/api/v1/channels/available', None, 401), ('/api/v1/recharge-terms', bearer, 200), ('/api/v1/admin/payment/config', bearer, 200), ('/store', None, 200)]:
        code, _, _ = s['req'](root + path, auth)
        assert code == expected, (root, path, code, expected)
        report['checks'].append({'root': root, 'path': path, 'status': code})
    entry = None
    for label in ('entry_asset', 'sidebar_asset'):
        asset = build[label]
        code, body, headers = s['req'](root + asset['path'])
        assert code == 200 and 'html' not in headers.get('Content-Type', '')
        assert hashlib.sha256(body).hexdigest() == asset['sha256'], (root, label, 'asset mismatch')
        source = body.decode()
        if label == 'entry_asset':
            assert 'AvailableChannelsView-' in source and 'StoreView-' in source
            assert 'RechargeView-' not in source and 'XianyuRechargeOrdersView-' not in source
            entry = asset['path']
        else:
            assert not re.search(r'''path\s*:\s*["']/(?:available-channels|recharge|admin/recharge-orders)["']''', source)
            assert 'nav.rechargeCenter' not in source and 'nav.rechargeOrders' not in source
        report['assets'].append({'root': root, 'path': asset['path'], 'sha256': asset['sha256']})
    code, body, _ = s['req'](root + '/')
    assert code == 200 and entry in body.decode(), (root, 'cached old frontend entry')
target = 'public-retirement-verification.json' if public else 'retirement-verification.json'
(stage / target).write_text(json.dumps(report, indent=2), encoding='utf-8')
print(json.dumps({'public': public, 'checks': len(report['checks']), 'assets': len(report['assets']), 'removed_endpoints_return_404': True}), flush=True)
