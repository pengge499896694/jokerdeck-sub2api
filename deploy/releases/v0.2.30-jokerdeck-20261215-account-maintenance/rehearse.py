import subprocess,time,pathlib,json,hashlib,os
os.umask(0o077)
s=pathlib.Path('/opt/sub2api/staging/v0.2.30-jokerdeck-20261215-account-maintenance');b=pathlib.Path('/opt/sub2api/backups/pre-v0.2.30-jokerdeck-20261215-account-maintenance');name='sub2api-030-account-maintenance-rehearsal-20261215'
def run(a,**kw):return subprocess.run(a,check=True,**kw)
def out(a):return subprocess.check_output(a,text=True)
assert not out(['docker','ps','-a','--filter',f'name=^/{name}$','--format','{{.Names}}']).strip()
run(['docker','run','-d','--name',name,'--network','none','--memory','512m','--cpus','0.75','--security-opt','no-new-privileges:true','-e','POSTGRES_USER=sub2api','-e','POSTGRES_DB=sub2api','-e','POSTGRES_HOST_AUTH_METHOD=trust','postgres:18-alpine','postgres','-c','shared_buffers=32MB','-c','max_connections=30'])
try:
 for _ in range(80):
  if subprocess.run(['docker','exec',name,'pg_isready','-U','sub2api','-d','sub2api'],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL).returncode==0:break
  time.sleep(1)
 else:raise RuntimeError('isolated database unavailable')
 for _ in range(30):
  with (b/'database.dump').open('rb') as f:
   result=subprocess.run(['docker','exec','-i',name,'pg_restore','-U','sub2api','-d','sub2api','--exit-on-error','--no-owner','--no-privileges'],stdin=f)
  if result.returncode==0: break
  time.sleep(2)
 else: raise RuntimeError('isolated database restore failed after retries')
 def psql(sql):run(['docker','exec','-i',name,'psql','-U','sub2api','-d','sub2api','-v','ON_ERROR_STOP=1'],input=sql.encode())
 rows=out(['docker','exec',name,'psql','-U','sub2api','-d','sub2api','-At','-F','|','-c',"SELECT filename,checksum FROM schema_migrations ORDER BY filename;"])
 restored=dict(line.split('|') for line in rows.splitlines())
 expected=json.loads((b/'migrations.json').read_text())
 assert restored==expected and len(restored)==len(expected), 'isolated restore migration checksums differ'
 dump_hash=__import__('hashlib').sha256((b/'database.dump').read_bytes()).hexdigest()
 (s/'rehearsal.json').write_text(json.dumps({'full_backup_restored':True,'migration_count':len(restored),'no_schema_changes':True,'network':'none','database_dump_sha256':dump_hash}))
 print('Full backup restored successfully in isolated PostgreSQL; migration checksums match the pre-upgrade production state.')
finally:run(['docker','rm','-f','-v',name])
