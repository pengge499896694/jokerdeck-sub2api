"""Read-only canvas release checks; credentials remain in server memory."""
import json, pathlib, re, runpy

s = runpy.run_path(str(pathlib.Path(__file__).with_name('deploy.py')),run_name='canvas-verification')
query = "SELECT json_build_object('key', k.key, 'group_id', k.group_id) FROM api_keys k JOIN groups g ON g.id=k.group_id WHERE k.deleted_at IS NULL AND k.status='active' AND g.deleted_at IS NULL AND k.group_id IN (SELECT group_id FROM account_groups WHERE account_id=30) ORDER BY CASE WHEN g.name='绘图分组' THEN 0 ELSE 1 END,k.id LIMIT 1"
value = s['out'](['docker','exec','sub2api-postgres','psql','-U','sub2api','-d','sub2api','-Atc',query]).strip()
assert value, 'No existing drawing-group API key for verification'
connection = json.loads(value)
account = json.loads(s['out'](['docker','exec','sub2api-postgres','psql','-U','sub2api','-d','sub2api','-Atc',"SELECT json_build_object('mapping',credentials->'model_mapping','blocked',extra->'health_probe_blocked_models') FROM accounts WHERE id=30"]).strip())
expected = set(account['mapping'])
assert len(expected)==18, 'Drawing account configuration changed'
root = s['base'](s['NEW'])
report = {'account_id':30,'group_id':connection['group_id'],'models':[],'assets':[],'paid_requests':0}
for path in ['/v1/models','/v1/models?include_unavailable=true']:
    code, body, headers = s['req'](root+path, connection['key'])
    assert code==200, (path,code)
    names = [item['id'] for item in json.loads(body)['data']]
    assert len(names)==len(set(names)), 'Duplicate public IDs'
    if 'include_unavailable' in path:
        assert set(names)==expected, (len(names), sorted(expected-set(names)))
        assert len([name for name in names if name.startswith('[超分]')])==3
        report['models']=names
        report['configured_count']=len(names)
    else:
        report['available_count']=len(names)
        assert not set(account.get('blocked') or []) & set(names)
for path in ['/infinite-canvas/','/infinite-canvas/index.html','/infinite-canvas/v1/index.html']:
    code, body, headers = s['req'](root+path)
    assert code==200 and 'html' in headers.get('Content-Type',''), (path,code)
    if True:
        assert '/infinite-canvas/v1/assets/' in body.decode()
        assert "'unsafe-eval'" not in headers.get('Content-Security-Policy','')
    for asset in re.findall(r'(?:src|href)="([^"?#]+\.(?:js|css|svg))',body.decode()):
        code, data, kind = s['req'](root+asset)
        assert code==200 and data and 'html' not in kind.get('Content-Type',''),(asset,code)
        report['assets'].append(asset)
for path in ['/infinite-canvas/v1/config.js','/infinite-canvas/v1/icons/openai.svg','/infinite-canvas/v1/icons/gemini.svg']:
    code, data, headers=s['req'](root+path)
    assert code==200 and data and 'html' not in headers.get('Content-Type',''),(path,code)
    report['assets'].append(path)
assert s['req'](root+'/v1/models?include_unavailable=true')[0]==401
(s['STAGE']/'canvas-verification.json').write_text(json.dumps(report,indent=2,ensure_ascii=False))
print(json.dumps({key:value for key,value in report.items() if key!='models'},ensure_ascii=False),flush=True)

panel_token = s['token']()
code, body, headers = s['req'](root+'/api/v1/canvas/network-config',panel_token)
assert code == 200
network = json.loads(body)
assert network['enabled'] and network['can_access']
assert network['endpoint'] == '/api/v1/canvas/network/fetch'
report['domestic_network'] = network
request = s['urllib'].request.Request(root+network['endpoint']+'?url='+s['urllib'].parse.quote('https://raw.githubusercontent.com/basketikun/infinite-canvas/main/VERSION'),headers={'Cookie':headers['Set-Cookie'].split(';')[0]})
with s['CLIENT'].open(request,timeout=30) as response:
    assert response.status == 200 and response.read().strip() == b'v1.0.0'
report['domestic_asset_proxy_verified'] = True
(s['STAGE']/'canvas-verification.json').write_text(json.dumps(report,indent=2,ensure_ascii=False))
print(json.dumps({'domestic_asset_proxy_verified':True,'canvas_version':'1.0.0'}),flush=True)

code,body,headers=s['req'](root+'/v1/models?health=true',connection['key'])
assert code==200
status=json.loads(body)
assert status['paid_requests']==0 and {item['id'] for item in status['data']}==expected
assert all(set(item)<={'id','status','source','checked_at'} for item in status['data'])
assert s['req'](root+'/v1/models?health=true')[0]==401
report['free_model_status_count']=len(status['data'])
report['status_query_paid_requests']=0
(s['STAGE']/'canvas-verification.json').write_text(json.dumps(report,indent=2,ensure_ascii=False))
print(json.dumps({'free_model_status_count':len(status['data']),'paid_requests':0}),flush=True)
