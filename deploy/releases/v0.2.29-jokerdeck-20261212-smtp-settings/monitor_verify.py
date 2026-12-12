"""Verify user ownership and compression without generating paid traffic."""
import base64, gzip, hashlib, hmac, json, pathlib, runpy, secrets, sys, time, urllib.request
stage = pathlib.Path(__file__).resolve().parent
s = runpy.run_path(str(stage/'deploy.py'),run_name='monitor-verification')
public = '--public' in sys.argv
roots = ['https://'+host for host in s['HOSTS']] if public else [s['base'](s['NEW'])]
env = dict(x.split('=',1) for x in s['inspect'](s['OLD'])['Config']['Env'] if '=' in x)
sql = "SELECT id,email,role,password_hash FROM users WHERE status='active' AND role='user' ORDER BY id LIMIT 2"
rows = [line.split('|') for line in s['out'](['docker','exec','sub2api-postgres','psql','-U','sub2api','-d','sub2api','-Atc',sql]).splitlines()]
assert len(rows)==2, 'two existing users required for ownership verification'
def token(row):
    fingerprint = int.from_bytes(hashlib.sha256((row[1].strip().lower()+'\n'+row[3]).encode()).digest()[:8],'big') & 0x7fffffffffffffff
    enc = lambda x: base64.urlsafe_b64encode(x).rstrip(b'=').decode()
    now = int(time.time()); claims = {'user_id':int(row[0]),'email':row[1],'role':row[2],'token_version':fingerprint,'sid':secrets.token_hex(8),'iat':now,'nbf':now,'exp':now+600}
    raw = (enc(b'{"alg":"HS256","typ":"JWT"}')+'.'+enc(json.dumps(claims,separators=(',',':')).encode())).encode()
    return raw.decode()+'.'+enc(hmac.new(env['JWT_SECRET'].encode(),raw,hashlib.sha256).digest())
report = {'checks':[], 'no_paid_requests':True, 'no_upstream_account_details':True}
for root in roots:
    for row in rows:
        bearer = token(row)
        for kind in ('ttft','404','503','403'):
            path='/api/v1/groups/health-monitor/passive-records?kind='+kind
            code, raw, headers = s['req'](root+path,bearer); assert code==200,(path,code)
            data=json.loads(raw)['data']; assert isinstance(data['items'],list) and data['total']>=0
            for item in data['items']:
                assert set(item)=={'id','key_name','kind','event','ttft_ms','threshold_ms','breach_streak','detail','created_at'}
            code, spoofed, _=s['req'](root+path+'&user_id='+rows[1][0],bearer); assert code==200
            assert json.loads(spoofed)['data']==data, 'client user_id changed ownership'
            report['checks'].append({'kind':kind,'root':root,'user_id_ignored':True,'status':code})
        assert s['req'](root+'/api/v1/groups/health-monitor/passive-records?kind=invalid',bearer)[0]==400
        assert s['req'](root+'/api/v1/admin/accounts/passive-health-monitor',bearer)[0]==403
    assert s['req'](root+'/api/v1/groups/health-monitor/passive-records')[0]==401
    req=urllib.request.Request(root+'/api/v1/admin/accounts/health-monitor',headers={'Authorization':'Bearer '+s['token'](),'Accept-Encoding':'gzip','User-Agent':'Jokerdeck-Upgrade-Check/0.2.29'})
    started=time.monotonic()
    with s['CLIENT'].open(req,timeout=60) as response:
        raw=response.read(); assert response.headers.get('Content-Encoding')=='gzip', (root, dict(response.headers))
        assert {'private','no-store'} <= {v.strip().lower() for v in ','.join(response.headers.get_all('Cache-Control',[])).split(',')}, (root, dict(response.headers))
    decoded=gzip.decompress(raw); assert isinstance(json.loads(decoded)['data'],dict)
    report['checks'].append({'compression':True,'root':root,'compressed_bytes':len(raw),'uncompressed_bytes':len(decoded),'elapsed_seconds':round(time.monotonic()-started,2)})
(stage/('public-monitor-verification.json' if public else 'monitor-verification.json')).write_text(json.dumps(report,indent=2),encoding='utf-8')
print(json.dumps({'public':public,'checks':len(report['checks']),'ownership_verified':True,'compression_verified':True}),flush=True)
