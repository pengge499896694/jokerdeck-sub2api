#!/usr/bin/env python3
"""Guarded blue/green release for the existing containerized edge topology."""
import base64,collections,datetime,gzip,hashlib,hmac,json,os,pathlib,re,secrets,subprocess,sys,time,urllib.request,urllib.error,urllib.parse
os.umask(0o077)
ROOT=pathlib.Path('/opt/sub2api'); STAGE=ROOT/'staging/v0.2.28-jokerdeck-20261212-canvas-media-image'; BACKUP=ROOT/'backups/pre-v0.2.28-jokerdeck-20261212-canvas-media-image'
OLD='sub2api-v0.2.28-jokerdeck-20261212-canvas-media'; NEW='sub2api-v0.2.28-jokerdeck-20261212-canvas-media-image'; IMAGE='local/sub2api:v0.2.28-jokerdeck-20261212-canvas-media-image'
RELEASE='v0.2.28-jokerdeck-20261212-canvas-media-image'
CONF=pathlib.Path('/opt/edge/nginx.conf'); HOSTS=('jokerdeck.de5.net','jokerdeck.cc.cd','api.jokere.asia'); ALL_HOSTS=('jokerdeck.cc.cd','jokerdeck.de5.net','jokerdeck.ccwu.cc','jokerdeck.new.tg','jokerdeck.us.ci','jokerdeck.bbroot.com','jokerdeck.kz.ci','jokere.duckdns.org','sub2api.186-244-245-198.sslip.io','api.jokere.asia','jokere.icu'); UPSTREAMS=11
OLD_LINE=f'set $sub2api_upstream http://{OLD}:8080;'.encode(); NEW_LINE=f'set $sub2api_upstream http://{NEW}:8080;'.encode()
CLIENT=urllib.request.build_opener(urllib.request.ProxyHandler({}))
def run(a,**kw):return subprocess.run(a,check=True,**kw)
def out(a,**kw):return subprocess.check_output(a,text=True,**kw)
def inspect(n):return json.loads(out(['docker','inspect',n]))[0]
def runtime_settings(x):
 keys=('Memory','MemorySwap','NanoCpus','CpuShares','CpuPeriod','CpuQuota','CpusetCpus','PidsLimit','ReadonlyRootfs','LogConfig','Ulimits','SecurityOpt','RestartPolicy','CapAdd','CapDrop','Tmpfs','PortBindings','PublishAllPorts')
 return {key:x['HostConfig'].get(key) for key in keys}
def base(n):return 'http://'+inspect(n)['NetworkSettings']['Networks']['public-proxy']['IPAddress']+':8080'
def req(url,token=None,data=None):
 headers={'User-Agent':'Jokerdeck-Upgrade-Check/0.2.28'}
 if token:headers['Authorization']='Bearer '+token
 if data is not None:headers['Content-Type']='application/json'
 try:
  with CLIENT.open(urllib.request.Request(url,headers=headers,data=data),timeout=30) as r:return r.status,r.read(),dict(r.headers)
 except urllib.error.HTTPError as e:return e.code,e.read(),dict(e.headers)
def health(n):
 x=inspect(n);assert x['State']['Running'] and x['RestartCount']==0,(n,'not stable')
 run(['docker','exec','edge-nginx','wget','-q','-T','5','-O','/dev/null',f'http://{n}:8080/health'])
def workers():
 result=set()
 for line in out(['docker','exec','edge-nginx','ps','-o','pid,args']).splitlines():
  if 'nginx: worker process' in line:result.add(int(line.split()[0]))
 return result

def edge_reload(content):
 inode=CONF.stat().st_ino
 with CONF.open('wb') as f:f.write(content);f.flush();os.fsync(f.fileno())
 assert CONF.stat().st_ino==inode,'bind mount inode changed'
 assert subprocess.check_output(['docker','exec','edge-nginx','cat','/etc/nginx/conf.d/default.conf'])==content
 run(['docker','exec','edge-nginx','nginx','-t'])
 run(['docker','exec','edge-nginx','nginx','-s','reload'])
 actual=out(['docker','exec','edge-nginx','nginx','-T'],stderr=subprocess.DEVNULL).encode();assert content in actual

def curl_status(host,path='/health',origin=False,data=None):
 a=['curl','-sS','-A','Jokerdeck-Upgrade-Check/0.2.28','--connect-timeout','3','--max-time','10','-o','/dev/null','-w','%{http_code}']
 if origin:a+=['--resolve',host+':443:127.0.0.1']
 if data is not None:a+=['-H','Content-Type: application/json','--data-binary',data]
 a += [f'https://{host}{path}']
 for attempt in range(3):
  try:return int(out(a))
  except subprocess.CalledProcessError as e:
   # A transient DNS/connection timeout is not an HTTP failure. Retry it;
   # HTTP statuses are returned immediately and remain subject to observation.
   if e.returncode not in (6,28) or attempt==2:raise
   time.sleep(1)

def token():
 row=out(['docker','exec','sub2api-postgres','psql','-U','sub2api','-d','sub2api','-Atc',"SELECT id,email,role,password_hash FROM users WHERE role IN ('admin','super_admin') AND status='active' ORDER BY id LIMIT 1"]).strip().split('|')
 assert len(row)==4
 env=dict(x.split('=',1) for x in inspect(OLD)['Config']['Env'] if '=' in x)
 fingerprint=int.from_bytes(hashlib.sha256((row[1].strip().lower()+'\n'+row[3]).encode()).digest()[:8],'big') & 0x7fffffffffffffff
 b=lambda x:base64.urlsafe_b64encode(x).rstrip(b'=').decode();now=int(time.time())
 p={'user_id':int(row[0]),'email':row[1],'role':row[2],'token_version':fingerprint,'sid':secrets.token_hex(8),'iat':now,'nbf':now,'exp':now+600}
 body=(b(b'{"alg":"HS256","typ":"JWT"}')+'.'+b(json.dumps(p,separators=(',',':')).encode())).encode()
 return body.decode()+'.'+b(hmac.new(env['JWT_SECRET'].encode(),body,hashlib.sha256).digest())

def start():
 rehearsal=json.loads((STAGE/'rehearsal.json').read_text())
 assert rehearsal['full_backup_restored'] and rehearsal['no_schema_changes'] and rehearsal['network']=='none'
 x=json.loads((BACKUP/'active-inspect.json').read_text());live=inspect(OLD);health(OLD)
 assert x['Id']==live['Id'] and x['Config']['Image']==live['Config']['Image'],'active container changed since backup'
 assert x['State']['Running'] and x['State']['Health']['Status']=='healthy' and x['Name'].lstrip('/')==OLD
 state=dict(line.split('=',1) for line in (BACKUP/'.deploy-state').read_text().splitlines() if '=' in line)
 assert state.get('container')==OLD,'deployment state does not identify the healthy rollback target'
 new_files=[]
 current=dict(line.split('|') for line in out(['docker','exec','sub2api-postgres','psql','-U','sub2api','-d','sub2api','-At','-F','|','-c','SELECT filename,checksum FROM schema_migrations']).splitlines())
 previous=json.loads((BACKUP/'migrations.json').read_text());manifest=json.loads((STAGE/'migrations.json').read_text())
 missing=set(previous)-set(current)
 assert not missing,('production DB is missing migrations recorded in the backup',sorted(missing))
 extra=set(current)-set(previous)
 assert extra <= set(new_files),('production DB gained unexpected migrations since backup',sorted(extra))
 assert all(current[k]==manifest[k] for k in previous),'applied migration checksum drift or release manifest mismatch'
 assert (set(manifest)-set(previous))==set(new_files),'release manifest adds unexpected migrations'
 for f in extra:assert current[f]==manifest[f],('pending migration bytes differ from release manifest',f)
 expected=(STAGE/'SHA256SUMS').read_text().split()[0]
 with gzip.open(STAGE/'sub2api.gz','rb') as f:data=f.read()
 assert hashlib.sha256(data).hexdigest()==expected
 (STAGE/'sub2api').write_bytes(data);(STAGE/'sub2api').chmod(0o755)
 assert not out(['docker','ps','-a','--filter',f'name=^/{NEW}$','--format','{{.Names}}']).strip()
 # Reuse the active runtime and resource layer; only the verified app binary changes.
 base_image='local/sub2api:base-v0.2.28-jokerdeck-20261212-canvas-media-image'
 run(['docker','tag',x['Image'],base_image])
 assert out(['docker','image','inspect',base_image,'--format','{{.Id}}']).strip()==x['Image'],'base image digest drift'
 build=json.loads((STAGE/'build-info.json').read_text());assert build['version']=='0.2.28' and build['release']==RELEASE
 (STAGE/'Dockerfile').write_text('FROM '+base_image+'\nUSER root\nCOPY --chown=1000:1000 sub2api /app/sub2api\nLABEL org.opencontainers.image.version="0.2.28" org.opencontainers.image.revision="'+build['commit']+'" org.jokerdeck.release="'+RELEASE+'"\nRUN chmod 0755 /app/sub2api\n')
 run(['docker','build','--pull=false','-t',IMAGE,str(STAGE)])
 a=['docker','create','--name',NEW,'--restart','unless-stopped','--memory','1200m','--memory-swap','2400m','--ulimit','nofile=100000:100000','--health-cmd','wget -q -T 5 -O /dev/null http://localhost:8080/health || exit 1','--health-interval=20s','--health-timeout=10s','--health-start-period=60s','--health-retries=6','--env-file',str(BACKUP/'active.env'),'--network','public-proxy','--label','com.jokerdeck.release='+RELEASE]
 for m in x['Mounts']:
  assert m['Type']=='bind';a+=['-v',m['Source']+':'+m['Destination']+('' if m['RW'] else ':ro')]
 a+=[IMAGE];run(a)
 for network in x['NetworkSettings']['Networks']:
  if network!='public-proxy':run(['docker','network','connect',network,NEW])
 run(['docker','start',NEW])
 for _ in range(90):
  y=inspect(NEW);assert y['State']['Running'] and y['RestartCount']==0
  if y['State'].get('Health',{}).get('Status')=='healthy':break
  time.sleep(2)
 else:raise RuntimeError('candidate not healthy; traffic remains old')
 y=inspect(NEW);assert dict(e.split('=',1) for e in y['Config']['Env'])==dict(e.split('=',1) for e in x['Config']['Env']),'production environment drift'
 assert runtime_settings(y)==runtime_settings(x),'candidate runtime limits/security/logging differ from active app'
 assert y['Config']['Healthcheck']==x['Config']['Healthcheck'],'candidate healthcheck differs from active app'
 assert out(['docker','exec',NEW,'sha256sum','/app/sub2api']).split()[0]==expected
 health(NEW);assert CONF.read_bytes()==(BACKUP/'nginx.conf').read_bytes()
 applied=dict(line.split('|') for line in out(['docker','exec','sub2api-postgres','psql','-U','sub2api','-d','sub2api','-At','-F','|','-c','SELECT filename,checksum FROM schema_migrations']).splitlines())
 assert applied==manifest,'candidate changed production migration state'
 print('No schema changes; all applied migration checksums verified.',flush=True)
 print('Candidate healthy, environment/binary verified; no traffic switched.',flush=True)
 print(out(['docker','exec',NEW,'/app/sub2api','--version']),flush=True)

def resume():
 x=json.loads((BACKUP/'active-inspect.json').read_text());live=inspect(OLD);health(OLD)
 assert x['Id']==live['Id'] and x['Config']['Image']==live['Config']['Image'],'rollback target changed since verified backup'
 assert CONF.read_bytes()==(BACKUP/'nginx.conf').read_bytes(),'Nginx no longer points at the verified rollback target'
 y=inspect(NEW);assert not y['State']['Running'],'candidate is already running; inspect before resuming'
 manifest=json.loads((STAGE/'migrations.json').read_text())
 applied=dict(line.split('|') for line in out(['docker','exec','sub2api-postgres','psql','-U','sub2api','-d','sub2api','-At','-F','|','-c','SELECT filename,checksum FROM schema_migrations']).splitlines())
 assert applied==manifest,'migration state changed during interruption'
 run(['docker','update','--restart=unless-stopped',NEW]);run(['docker','start',NEW])
 for _ in range(90):
  y=inspect(NEW);assert y['State']['Running'] and y['RestartCount']==0
  if y['State'].get('Health',{}).get('Status')=='healthy':break
  time.sleep(2)
 else:raise RuntimeError('resumed candidate did not become healthy; old still serves traffic')
 assert dict(e.split('=',1) for e in y['Config']['Env'])==dict(e.split('=',1) for e in x['Config']['Env']),'resumed environment drift'
 assert runtime_settings(y)==runtime_settings(x),'resumed runtime/security/logging drift'
 assert y['Config']['Healthcheck']==x['Config']['Healthcheck'],'resumed healthcheck drift'
 assert out(['docker','exec',NEW,'sha256sum','/app/sub2api']).split()[0]==(STAGE/'SHA256SUMS').read_text().split()[0]
 health(NEW);assert CONF.read_bytes()==(BACKUP/'nginx.conf').read_bytes()
 print('Existing verified candidate resumed without rebuilding or database changes; old still serves traffic.',flush=True)

def assert_public_settings_compatible(before,after):
 a,b=json.loads(before),json.loads(after);da,db=a.get('data',a),b.get('data',b)
 assert da.pop('version')=='0.2.28' and db.pop('version')=='0.2.28','unexpected release version transition'
 assert a==b,'existing public/custom settings changed'

def verify():
 bearer=token();a=base(OLD);b=base(NEW);report=[]
 paths=['/health','/api/v1/settings/public','/api/v1/user/profile','/api/v1/client/node-policy','/api/v1/client/node-subscription','/api/v1/admin/settings/client-node-policy','/api/v1/admin/settings/client-provider-policy','/api/v1/admin/settings/client-nodes','/api/v1/admin/settings/commerce-links','/api/v1/admin/settings/canvas-network','/api/v1/canvas/network-config','/api/v1/finance/users','/api/v1/finance/users?start_month=2026-08&end_month=2026-10','/api/v1/finance/balances','/api/v1/finance/groups','/api/v1/recharge-terms','/api/v1/xianyu-recharge-orders','/api/v1/feedback/tickets','/api/v1/conversation-logs/access','/api/v1/conversation-logs','/api/v1/canvas','/api/v1/admin/announcements','/api/v1/admin/payment/config','/api/v1/admin/groups','/api/v1/admin/settings/admin-api-keys','/api/v1/admin/accounts?page=1&page_size=10']
 strict={'/api/v1/client/node-policy','/api/v1/client/node-subscription','/api/v1/admin/settings/client-node-policy','/api/v1/admin/settings/client-provider-policy','/api/v1/admin/settings/client-nodes','/api/v1/admin/settings/commerce-links','/api/v1/admin/settings/canvas-network','/api/v1/finance/groups','/api/v1/recharge-terms','/api/v1/canvas'}
 for path in paths:
  ca,ba,_=req(a+path,bearer);cb,bb,_=req(b+path,bearer)
  assert ca==cb==200,(path,ca,cb)
  equal=ba==bb
  if path in strict:assert equal,('custom behavior changed',path)
  if path=='/api/v1/settings/public':
   assert_public_settings_compatible(ba,bb)
  report.append({'path':path,'old':ca,'new':cb,'identical':equal,'old_sha256':hashlib.sha256(ba).hexdigest(),'new_sha256':hashlib.sha256(bb).hexdigest()});print(path,ca,cb,'identical='+str(equal),flush=True)
 for path in ['/','/login','/canvas','/canvas-optimized','/admin/settings?tab=canvasRoute','/infinite-canvas/','/canvas-guide/01-canvas-home.png']:
  c,raw,h=req(b+path);assert c==200,(path,c)
  if path in ['/','/infinite-canvas/']:
   for value in re.findall(r'(?:src|href)="([^"?#]+\.(?:js|css))',raw.decode()):
    p=value if value.startswith('/') else '/infinite-canvas/'+value
    code,content,headers=req(b+p);assert code==200 and 'html' not in headers.get('Content-Type','') and content,(p,code)
 # Ensure the custom lazy UI chunks and canvas assets remain part of the new build.
 code,index,_=req(b+'/');main=re.search(r'src="([^"?#]+\.js)',index.decode()).group(1);source=req(b+main)[1].decode()
 for marker in ['OptimizedCanvasView-','FinanceView-']:assert marker in source,marker
 for path in ['/v1/messages','/v1/chat/completions','/v1/responses']:
  assert req(b+path,data=b'{}')[0]==401,path
 # Endpoints introduced by v0.2.28 (absent on the old binary, so no old/new byte comparison)
 for path in ['/api/v1/groups/health-monitor','/api/v1/usage/group-probes']:
  code,_,_=req(b+path,bearer);assert code==200,(path,code)
 all_sites={host:curl_status(host,origin=True) for host in ALL_HOSTS}
 assert all(value==200 for value in all_sites.values()),all_sites
 (STAGE/'all-sites-baseline.json').write_text(json.dumps(all_sites,indent=2))
 (STAGE/'verification.json').write_text(json.dumps(report,indent=2));print('Authenticated custom API and frontend checks passed; no purchasing/recharge/upstream calls sent.',flush=True)

def feature_verify():
 bearer=token(); b=base(NEW); report=[]
 def check(path, expected=200, auth=bearer):
  code, body, _=req(b+path,auth)
  assert code==expected,(path,code,expected)
  report.append({'path':path,'status':code,'expected':expected})
  return json.loads(body).get('data') if code==200 else None
 passive='/api/v1/admin/accounts/passive-health-monitor'
 for kind in ['events','samples']:
  data=check(passive+'?kind='+kind+'&page=1&page_size=10')
  assert isinstance(data['items'],list) and data['total']>=0
  assert data['page']==1 and data['page_size']==10 and 'enabled' in data['config']
 check(passive,401,None)
 check(passive+'?kind=invalid',400)
 monitor=check('/api/v1/admin/accounts/health-monitor')
 old_code,old_body,_=req(base(OLD)+'/api/v1/admin/accounts/health-monitor',bearer)
 assert old_code==200 and monitor['config']==json.loads(old_body)['data']['config'],'saved monitor settings changed'
 check('/api/v1/groups/health-monitor')
 check('/api/v1/usage/group-probes')
 def user_token(row):
  env=dict(x.split('=',1) for x in inspect(OLD)['Config']['Env'] if '=' in x)
  fingerprint=int.from_bytes(hashlib.sha256((row[1].strip().lower()+'\n'+row[3]).encode()).digest()[:8],'big') & 0x7fffffffffffffff
  enc=lambda x:base64.urlsafe_b64encode(x).rstrip(b'=').decode(); now=int(time.time())
  p={'user_id':int(row[0]),'email':row[1],'role':row[2],'token_version':fingerprint,'sid':secrets.token_hex(8),'iat':now,'nbf':now,'exp':now+600}
  body=(enc(b'{"alg":"HS256","typ":"JWT"}')+'.'+enc(json.dumps(p,separators=(',',':')).encode())).encode()
  return body.decode()+'.'+enc(hmac.new(env['JWT_SECRET'].encode(),body,hashlib.sha256).digest())
 query="SELECT id,email,role,password_hash FROM users WHERE status='active' AND (lower(email)='hry@163.com' OR role='user') ORDER BY CASE WHEN lower(email)='hry@163.com' THEN 0 ELSE 1 END,id LIMIT 20"
 rows=[line.split('|') for line in out(['docker','exec','sub2api-postgres','psql','-U','sub2api','-d','sub2api','-Atc',query]).splitlines()]
 enterprise=next((row for row in rows if row[1].strip().lower()=='hry@163.com'),None)
 ordinary=next((row for row in rows if row[1].strip().lower()!='hry@163.com' and row[2]=='user'),None)
 params='?start_date=2026-12-12&end_date=2026-12-12&timezone=Asia%2FShanghai'
 assert ordinary,'need an existing ordinary user to verify authorization'
 ordinary_token=user_token(ordinary)
 check('/api/v1/usage/account-detail'+params,403,ordinary_token)
 check(passive,403,ordinary_token)
 admin_row=out(['docker','exec','sub2api-postgres','psql','-U','sub2api','-d','sub2api','-Atc',"SELECT id FROM users WHERE role='admin' AND status='active' ORDER BY id LIMIT 1"]).strip()
 admin_data=check('/api/v1/admin/usage/account-detail'+params+'&user_id='+admin_row)
 assert isinstance(admin_data['models'],list) and isinstance(admin_data['api_keys'],list)
 if enterprise:
  auth=user_token(enterprise)
  data=check('/api/v1/usage/account-detail'+params,200,auth)
  assert isinstance(data['models'],list) and isinstance(data['api_keys'],list)
  assert data['summary']['total_account_cost']==0
  assert all(row['user_id']==int(enterprise[0]) and row['account_cost']==0 for row in data['rows'])
  check('/api/v1/usage/account-detail'+params+'&user_id='+ordinary[0],403,auth)
  check('/api/v1/usage/account-detail'+params+'&email=another-user%40example.com',403,auth)
 else:raise AssertionError('enterprise account hry@163.com not found')
 build=json.loads((STAGE/'build-info.json').read_text())
 for path,markers in build['feature_assets'].items():
  code,body,headers=req(b+path)
  assert code==200 and 'html' not in headers.get('Content-Type','')
  assert all(marker in body.decode() for marker in markers),(path,'missing feature marker')
 for path in ['/admin/passive-health-monitor','/account-usage','/admin/account-usage','/health-monitor']:
  code,body,headers=req(b+path)
  assert code==200 and 'html' in headers.get('Content-Type',''),path
 (STAGE/'feature-verification.json').write_text(json.dumps({'checks':report,'feature_assets':list(build['feature_assets']),'no_paid_requests':True,'saved_config_preserved':True},indent=2))
 print('Passive records, enterprise ownership, ordinary-user denials and feature assets verified; no paid probes triggered.',flush=True)

def assets():
 root=pathlib.Path('/var/www/jokerdeck/client-site/upgrade-compat-v0218');a=base(OLD);b=base(NEW);queue=['/','/infinite-canvas/','/infinite-canvas/v1/index.html'];seen=set();saved=[]
 while queue:
  path=queue.pop()
  if path in seen:continue
  seen.add(path);code,body,headers=req(a+path);assert code==200,(path,code)
  kind=headers.get('Content-Type','')
  if path.endswith(('.js','.css')):
   if 'html' in kind:continue
   nc,_,nh=req(b+path)
   if nc!=200 or 'html' in nh.get('Content-Type',''):
    assert path.startswith(('/assets/','/infinite-canvas/assets/','/infinite-canvas/v1/assets/')) and '..' not in path
    target=root/path.lstrip('/');target.parent.mkdir(parents=True,exist_ok=True)
    directory=target.parent
    while directory!=root:
     directory.chmod(0o755);directory=directory.parent
    if target.exists():assert target.read_bytes()==body,('immutable asset mismatch',path)
    else:target.write_bytes(body);target.chmod(0o644)
    saved.append(path)
  if 'html' not in kind and not any(t in kind for t in ('javascript','css')):continue
  for value in re.findall(r'''["']([^"'\s]+\.(?:js|css))["']''',body.decode(errors='replace')):
   if value.startswith(('http:','https:','data:','node:')):continue
   if value.startswith('/'):p=value
   elif value.startswith('assets/'):p=('/infinite-canvas/' if path.startswith('/infinite-canvas/') else '/')+value
   elif value.startswith('.') or '/' not in value:p=urllib.parse.urljoin(path,value)
   else:continue
   if p.startswith(('/assets/','/infinite-canvas/assets/','/infinite-canvas/v1/assets/')) and p not in seen:queue.append(p)
 for path in saved:assert curl_status(HOSTS[0],path,origin=True)==200,path
 (STAGE/'old-assets.json').write_text(json.dumps(sorted(saved),indent=2));print('Assets checked=',len(seen),'old hashes preserved and verified=',len(saved),flush=True)

def switch():
 assert (STAGE/'verification.json').is_file() and (STAGE/'old-assets.json').is_file()
 raw=CONF.read_bytes();assert raw==(BACKUP/'nginx.conf').read_bytes() and raw.count(OLD_LINE)==UPSTREAMS
 assert NEW_LINE not in raw;health(OLD);health(NEW)
 for host in HOSTS:assert curl_status(host)==200 and curl_status(host,origin=True)==200
 pids=workers();assert pids
 (STAGE/'pre-switch-workers.json').write_text(json.dumps(sorted(pids)))
 timestamp=datetime.datetime.now(datetime.timezone.utc).isoformat();(STAGE/'switch-time.txt').write_text(timestamp)
 try:
  edge_reload(raw.replace(OLD_LINE,NEW_LINE))
  for _ in range(10):
   for host in HOSTS:assert curl_status(host)==200 and curl_status(host,origin=True)==200
   time.sleep(1)
  for path in ['/v1/messages','/v1/chat/completions','/v1/responses']:assert curl_status('api.jokere.asia',path,data='{}')==401
  for path in ['/','/infinite-canvas/','/api/v1/settings/public']:assert curl_status(HOSTS[0],path)==200
  assert curl_status(HOSTS[0],'/api/v1/admin/settings/client-nodes')==401
 except BaseException:
  health(OLD);edge_reload(raw)
  (STAGE/'switch-failed.txt').write_text('Rolled back Nginx; BOTH apps retained until workers drain.');raise
 print('All 11 upstreams switched by graceful reload; 60 origin/public health checks and gateway probes passed.',flush=True)

def log_report():
 logs=subprocess.run(['docker','logs','--since',(STAGE/'switch-time.txt').read_text().strip(),'edge-nginx'],capture_output=True,text=True,check=True)
 statuses=collections.Counter();gate=collections.Counter();gateway_upstream_errors=0
 for line in (logs.stdout+'\n'+logs.stderr).splitlines():
  m=re.search(r'"([A-Z]+) ([^ ]+) HTTP/[^\"]+" (\d{3}) ',line)
  if m:
   statuses[m[3]]+=1
   if m[2].startswith(('/v1/','/v1beta/','/api/v1/gateway/')) and 'Jokerdeck-Upgrade-Check/0.2.28' not in line:gate[m[3]]+=1
  if re.search(r'connect\(\) failed|no live upstreams|host not found in upstream|upstream prematurely closed connection|upstream timed out',line):gateway_upstream_errors+=1
 errors=subprocess.run(['docker','logs','--since',(STAGE/'switch-time.txt').read_text().strip(),NEW],capture_output=True,text=True,check=True)
 fatal=[x for x in (errors.stdout+'\n'+errors.stderr).splitlines() if re.search(r'(?i)panic:|fatal|out of memory|runtime error:|signal: (killed|aborted)|deadlock',x)]
 return statuses,gate,gateway_upstream_errors,fatal

def observe(seconds):
 records=[];start=out(['docker','inspect','edge-nginx','--format','{{.State.StartedAt}}']).strip()
 stop=time.monotonic()+seconds;failure=None
 with (STAGE/'monitor.jsonl').open('a') as f:
  while time.monotonic()<stop:
   row={'at':datetime.datetime.now(datetime.timezone.utc).isoformat(),'origin':{},'public':{}}
   try:
    health(NEW)
    for host in HOSTS:
     row['origin'][host]=curl_status(host,origin=True);row['public'][host]=curl_status(host)
     assert row['origin'][host]==row['public'][host]==200,(host,row)
    assert out(['docker','inspect','edge-nginx','--format','{{.State.StartedAt}}']).strip()==start,'Nginx restarted'
    stats,_,upstream_errors,fatal=log_report()
    assert not upstream_errors,'Nginx upstream transport error'
    assert stats['502']==stats['504']==0,'502/504 observed since cutover'
    assert not fatal,'candidate error/fatal log entry'
   except Exception as e:failure=str(e);row['failure']=failure
   f.write(json.dumps(row)+'\n');f.flush();records.append(row)
   if failure:
    health(OLD);edge_reload((BACKUP/'nginx.conf').read_bytes());raise RuntimeError('Automatic upstream rollback: '+failure)
   time.sleep(5)
 statuses,gate,gateway_upstream_errors,fatal=log_report()
 report={'checks':len(records)*len(HOSTS)*2,'seconds':seconds,'nginx_statuses':dict(statuses),'real_gateway_statuses':dict(gate),'nginx_upstream_errors':gateway_upstream_errors,'fatal_log_lines':len(fatal),'candidate_restarts':inspect(NEW)['RestartCount'],'candidate_health':inspect(NEW)['State']['Health']['Status'],'nginx_not_restarted':True}
 (STAGE/'observation.json').write_text(json.dumps(report,indent=2));print(json.dumps(report),flush=True)
 if statuses['502'] or statuses['504'] or gateway_upstream_errors or fatal:
  health(OLD);edge_reload((BACKUP/'nginx.conf').read_bytes());raise RuntimeError('Automatic upstream rollback after log verification failure')

def finalize():
 assert json.loads((STAGE/'observation.json').read_text())['nginx_statuses'].get('502',0)==0;health(NEW)
 assert CONF.read_bytes().count(NEW_LINE)==UPSTREAMS
 x=json.loads((BACKUP/'active-inspect.json').read_text());old_image=x['Config']['Image']
 p=ROOT/'docker-compose.yml';raw=p.read_text();assert raw.count('image: '+old_image)==raw.count('container_name: '+OLD)==1
 changed=raw.replace('image: '+old_image,'image: '+IMAGE).replace('container_name: '+OLD,'container_name: '+NEW)
 p.write_text(changed)
 p=ROOT/'current.env';text=p.read_text()
 if 'IMAGE='+old_image in text:text=text.replace('IMAGE='+old_image,'IMAGE='+IMAGE)
 else:assert text==(BACKUP/'current.env').read_text(),'current.env changed since backup'
 p.write_text(text);p.chmod(0o600)
 state={'deployed_at':datetime.datetime.now(datetime.timezone.utc).isoformat(),'image':IMAGE,'container':NEW,'previous_container':OLD,'backup_dir':str(BACKUP),'rollback_script':str(STAGE/'rollback.py'),'sha256':(STAGE/'SHA256SUMS').read_text().split()[0],'version':'0.2.28','old_container_running':'True'}
 (ROOT/'.deploy-state').write_text(''.join(f'{k}={v}\n' for k,v in state.items()));(ROOT/'.deploy-state').chmod(0o600)
 run(['docker','compose','--env-file',str(ROOT/'current.env'),'-f',str(ROOT/'docker-compose.yml'),'config','--quiet'])
 print('Compose and deployment state synchronized without recreating any production containers.',flush=True)

def retire():
 before=set(json.loads((STAGE/'pre-switch-workers.json').read_text()));remaining=before & workers()
 assert not remaining,('Old Nginx workers still serving long requests; old app MUST stay running',sorted(remaining))
 health(NEW);assert CONF.read_bytes().count(NEW_LINE)==UPSTREAMS
 run(['docker','update','--restart=no',OLD]);run(['docker','stop','-t','120',OLD])
 assert not inspect(OLD)['State']['Running'];health(NEW)
 p=ROOT/'.deploy-state';p.write_text(p.read_text().replace('old_container_running=True','old_container_running=False'));p.chmod(0o600)
 (STAGE/'retired.json').write_text(json.dumps({'old_stopped':True,'nginx_old_workers_drained':True,'old_retained':True,'restart_policy':'no','at':datetime.datetime.now(datetime.timezone.utc).isoformat()}));print('Old workers drained; previous app gracefully stopped and retained for rollback.',flush=True)

def rollback():
 run(['docker','start',OLD]);run(['docker','update','--restart=unless-stopped',OLD])
 for _ in range(90):
  if inspect(OLD)['State'].get('Health',{}).get('Status')=='healthy':break
  time.sleep(2)
 else:raise RuntimeError('Old app not healthy; Nginx left unchanged')
 health(OLD);pids=workers();raw=CONF.read_bytes()
 assert raw.count(OLD_LINE)==UPSTREAMS or raw.count(NEW_LINE)==UPSTREAMS
 edge_reload((BACKUP/'nginx.conf').read_bytes())
 for name in ['docker-compose.yml','.deploy-state','current.env']:
  (ROOT/name).write_bytes((BACKUP/name).read_bytes());(ROOT/name).chmod(0o600)
 for host in HOSTS:assert curl_status(host,origin=True)==200
 for _ in range(120):
  if not (pids & workers()):
   run(['docker','update','--restart=no',NEW]);run(['docker','stop','-t','120',NEW]);print('Rollback complete; new workers drained, candidate stopped. Additive DB schema kept.');return
  time.sleep(5)
 print('Rollback complete; candidate retained RUNNING while its long connections drain. Do not force-stop.')

if __name__=='__main__':
 phase=sys.argv[1]
 if phase=='observe':observe(int(sys.argv[2]) if len(sys.argv)>2 else 600)
 else:{'start':start,'resume':resume,'verify':verify,'feature_verify':feature_verify,'assets':assets,'switch':switch,'finalize':finalize,'retire':retire,'rollback':rollback}[phase]()
