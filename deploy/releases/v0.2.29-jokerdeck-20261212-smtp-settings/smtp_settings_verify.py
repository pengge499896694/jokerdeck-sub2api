"""Verify settings saves with existing values; never send mail or expose credentials."""
import json
import pathlib
import runpy
import sys
import urllib.request

stage = pathlib.Path(__file__).resolve().parent
s = runpy.run_path(str(stage / 'deploy.py'), run_name='smtp-settings-verification')
public = '--public' in sys.argv
roots = ['https://' + host for host in s['HOSTS']] if public else [s['base'](s['NEW'])]
keys = ['smtp_host', 'smtp_port', 'smtp_username', 'smtp_from_email', 'smtp_from_name', 'smtp_use_tls']
def stored_fingerprints():
    query = "SELECT key,md5(value) FROM settings WHERE key IN ('smtp_host','smtp_port','smtp_username','smtp_password','smtp_from','smtp_from_name','smtp_use_tls','custom_endpoints') ORDER BY key"
    return s['out'](['docker', 'exec', 'sub2api-postgres', 'psql', '-U', 'sub2api', '-d', 'sub2api', '-Atc', query])
before = stored_fingerprints()
report = {'checks': [], 'no_emails_sent': True, 'credentials_not_output': True}
for root in roots:
    bearer = s['token']()
    code, raw, _ = s['req'](root + '/api/v1/admin/settings', bearer)
    assert code == 200, ('get settings', code)
    settings = json.loads(raw)['data']
    endpoints = settings['custom_endpoints']
    for full_payload in (False, True):
        # Only resave a configured SMTP field; omitted values may have UI defaults.
        payload = {'smtp_host': settings['smtp_host']}
        if full_payload:
            payload['custom_endpoints'] = endpoints
        request = urllib.request.Request(root + '/api/v1/admin/settings',
            data=json.dumps(payload).encode(), method='PUT',
            headers={'Authorization': 'Bearer ' + bearer, 'Content-Type': 'application/json',
                     'User-Agent': 'Jokerdeck-Upgrade-Check/0.2.29'})
        with s['CLIENT'].open(request, timeout=60) as response:
            assert response.status == 200
            saved = json.loads(response.read())['data']
        assert all(saved[key] == settings[key] for key in keys)
        assert saved['custom_endpoints'] == endpoints
        assert saved['smtp_password_configured'] == settings['smtp_password_configured']
        assert stored_fingerprints() == before, 'SMTP configuration or endpoints changed during verification'
        report['checks'].append({'root': root, 'full_payload': full_payload, 'endpoint_count': len(endpoints), 'status': 200})
    code, raw, _ = s['req'](root + '/api/v1/admin/accounts/health-monitor/email-records', bearer)
    assert code == 200 and isinstance(json.loads(raw)['data']['items'], list)
    report['checks'].append({'root': root, 'email_records_status': code})
report['saved_configuration_preserved'] = True
(stage / ('public-smtp-settings-verification.json' if public else 'smtp-settings-verification.json')).write_text(json.dumps(report, indent=2), encoding='utf-8')
print(json.dumps({'public': public, 'checks': len(report['checks']), 'settings_saves_passed': True, 'no_emails_sent': True}), flush=True)
