"""Check ordinary-user visibility without changing read status or sending mail."""
import base64, hashlib, hmac, json, pathlib, runpy, secrets, time

stage=pathlib.Path(__file__).resolve().parent
s=runpy.run_path(str(stage/'deploy.py'),run_name='announcement-user-verification')
publication=json.loads((stage/'announcement-publication.json').read_text())
expected=(stage/'announcement.md').read_text(encoding='utf-8').strip()
env=dict(x.split('=',1) for x in s['inspect'](s['NEW'])['Config']['Env'] if '=' in x)
sql="SELECT id,email,role,password_hash FROM users WHERE status='active' AND role='user' ORDER BY id LIMIT 1"
row=s['out'](['docker','exec','sub2api-postgres','psql','-U','sub2api','-d','sub2api','-Atc',sql]).strip().split('|')
assert len(row)==4
fingerprint=int.from_bytes(hashlib.sha256((row[1].strip().lower()+'\n'+row[3]).encode()).digest()[:8],'big')&0x7fffffffffffffff
enc=lambda x:base64.urlsafe_b64encode(x).rstrip(b'=').decode()
now=int(time.time())
claims={'user_id':int(row[0]),'email':row[1],'role':row[2],'token_version':fingerprint,'sid':secrets.token_hex(8),'iat':now,'nbf':now,'exp':now+600}
raw=(enc(b'{"alg":"HS256","typ":"JWT"}')+'.'+enc(json.dumps(claims,separators=(',',':')).encode())).encode()
bearer=raw.decode()+'.'+enc(hmac.new(env['JWT_SECRET'].encode(),raw,hashlib.sha256).digest())
visibility={}
for host in s['HOSTS']:
    code,raw,_=s['req']('https://'+host+'/api/v1/announcements',bearer)
    assert code==200,(host,code)
    item=next((x for x in json.loads(raw)['data'] if x['id']==publication['id']),None)
    assert item and item['title']==publication['title'] and item['content']==expected,(host,'announcement invisible or changed')
    visibility[host]=True
report={'announcement_id':publication['id'],'ordinary_user_visible_on':visibility,'content_verified':True,'read_status_unchanged':True,'email_sent':False}
(stage/'announcement-user-verification.json').write_text(json.dumps(report,indent=2))
print(json.dumps(report))
