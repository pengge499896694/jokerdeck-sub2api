"""Verify the real expiry filter and complete protocol card assets without probing upstreams."""
import datetime
import json
import pathlib
import re
import runpy
import sys

stage = pathlib.Path(__file__).parent
s = runpy.run_path(str(stage / 'deploy.py'))
public = '--public' in sys.argv
roots = ['https://' + host for host in s['HOSTS']] if public else [s['base'](s['NEW'])]
build = json.loads((stage / 'build-info.json').read_text())
report = {'public': public, 'checks': [], 'no_paid_requests': True}

def timestamp(value):
    if not isinstance(value, str):
        return None
    try:
        # Python 3.10 accepts three or six fractional digits; normalize to six.
        value = re.sub(r'\.([0-9]+)(?=Z$|[+-][0-9]{2}:[0-9]{2}$)',
                       lambda match: '.' + match.group(1)[:6].ljust(6, '0'), value)
        parsed = datetime.datetime.fromisoformat(value.replace('Z', '+00:00'))
        return parsed if parsed.tzinfo is not None else None
    except ValueError:
        return None

def expired(probe, now):
    if not isinstance(probe, dict) or probe.get('status') == 'unsupported':
        return False
    received = timestamp(probe.get('received_at'))
    if received is None:
        return probe.get('status') == 'ok'
    if received > now + datetime.timedelta(minutes=5):
        return True
    if isinstance(probe.get('fresh_until'), str):
        deadline = timestamp(probe['fresh_until'])
    else:
        following = timestamp(probe.get('next_probe_at'))
        deadline = received + 2 * (following - received) if probe.get('status') == 'ok' and following and following > received else None
    return deadline is None or deadline <= received or now > deadline

def fetch(root, path, bearer):
    code, body, _ = s['req'](root + path, bearer)
    assert code == 200, (path, code)
    return json.loads(body)['data']

def accounts(root, status, bearer):
    rows = []
    for page in range(1, 101):
        path = '/api/v1/admin/accounts?type=apikey&page_size=100&page=' + str(page)
        if status:
            path += '&status=' + status
        data = fetch(root, path, bearer)
        rows.extend(data['items'])
        if len(rows) >= data['total'] or not data['items']:
            return rows
    raise AssertionError('Account verification exceeded 100 pages')

for root in roots:
    bearer = s['token']()
    settings = fetch(root, '/api/v1/settings/public', None)
    assert settings['version'] == '0.2.30'
    matched = accounts(root, 'billing_expired', bearer)
    now = datetime.datetime.now(datetime.timezone.utc)
    false_positives = [row['id'] for row in matched if row['type'] != 'apikey' or not expired((row.get('extra') or {}).get('upstream_billing_probe'), now)]
    assert not false_positives, ('Expiry filter selected a fresh snapshot', false_positives)
    all_rows = accounts(root, '', bearer)
    matched_ids = {row['id'] for row in matched}
    fresh_count = sum(1 for row in all_rows if isinstance((row.get('extra') or {}).get('upstream_billing_probe'), dict)
                      and (row['extra']['upstream_billing_probe'].get('status') in ['ok', 'failed'])
                      and not expired(row['extra']['upstream_billing_probe'], now)
                      and row['id'] not in matched_ids)
    for asset in build['account_pool_assets']:
        code, body, headers = s['req'](root + asset)
        assert code == 200 and 'html' not in headers.get('Content-Type', ''), (asset, code)
        assert b'pool-group-card' in body and b'pool-group-card-selected' in body, (asset, 'whole-card styles missing')
        if asset.endswith('.css'):
            assert b'color-mix' in body and b'background-color' in body and b'.dark' in body
        report['checks'].append({'root': root, 'asset': asset, 'status': code})
    code, body, headers = s['req'](root + '/admin/account-pool')
    assert code == 200 and b'<html' in body
    report['checks'].append({'root': root, 'matched_expired': len(matched), 'fresh_snapshots_excluded': fresh_count,
                             'false_positives': 0, 'api_key_accounts_checked': len(all_rows), 'version': settings['version']})

filename = 'public-account-maintenance-verification.json' if public else 'account-maintenance-verification.json'
(stage / filename).write_text(json.dumps(report, indent=2), encoding='utf-8')
print(json.dumps(report, ensure_ascii=False), flush=True)
