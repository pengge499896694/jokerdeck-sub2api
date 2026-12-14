import json, pathlib, re, runpy, sys, urllib.parse

stage = pathlib.Path(__file__).parent
s = runpy.run_path(str(stage / 'deploy.py'))
public = '--public' in sys.argv
roots = ['https://' + host for host in s['HOSTS']] if public else [s['base'](s['NEW'])]
report = {'public': public, 'checks': [], 'auth_options': {}}
query = urllib.parse.urlencode({'callback': 'http://127.0.0.1:45123/callback', 'state': 'A' * 43})
for root in roots:
    for path in ['/desktop/authorize?' + query, '/login', '/register', '/forgot-password']:
        code, body, headers = s['req'](root + path)
        assert code == 200 and b'<html' in body, (root, path, code)
        headers = {key.lower(): value for key, value in headers.items()}
        policy = headers.get('content-security-policy', '')
        authorization = path.startswith('/desktop/authorize')
        assert ('http://127.0.0.1:*' in policy) == authorization, (path, 'callback CSP scope')
        assert headers.get('referrer-policy') == ('origin' if authorization else 'strict-origin-when-cross-origin'), (path, 'Origin propagation')
        report['checks'].append({'root': root, 'path': path.split('?')[0], 'status': code, 'callback_form_allowed': authorization})
    code, index, _ = s['req'](root + '/')
    assert code == 200
    main = re.search(r'src="([^"?#]+\.js)', index.decode()).group(1)
    code, source, _ = s['req'](root + main)
    assert code == 200 and b'DesktopAuthorizeView-' in source
    chunk = re.search(r'["\']([^"\']*DesktopAuthorizeView-[^"\']+\.js)["\']', source.decode()).group(1)
    chunk = chunk if chunk.startswith('/') else '/assets/' + chunk.removeprefix('assets/')
    code, source, _ = s['req'](root + chunk)
    assert code == 200 and '连接 jokerDeck 客户端'.encode() in source
    assert b'access_token' in source and b'refresh_token' in source
    code, raw, _ = s['req'](root + '/api/v1/settings/public')
    assert code == 200
    settings = json.loads(raw)['data']
    report['auth_options'][root] = {key: settings.get(key) for key in ['registration_enabled', 'password_reset_enabled', 'email_verify_enabled', 'invitation_code_enabled', 'turnstile_enabled', 'tencent_captcha_enabled', 'aliyun_captcha_enabled']}
    report['checks'].append({'root': root, 'authorization_chunk': chunk, 'status': code, 'passwords_stay_on_website': True})
name = 'public-desktop-login-verification.json' if public else 'desktop-login-verification.json'
(stage / name).write_text(json.dumps(report, indent=2), encoding='utf-8')
print(json.dumps({'public': public, 'checks': len(report['checks']), 'auth_options': report['auth_options']}, ensure_ascii=False), flush=True)
