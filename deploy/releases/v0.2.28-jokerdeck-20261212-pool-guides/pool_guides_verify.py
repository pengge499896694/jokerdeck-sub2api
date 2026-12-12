import datetime,hashlib,json,pathlib,runpy,sys,urllib.request,urllib.error
stage=pathlib.Path(__file__).parent
s=runpy.run_path(str(stage/'deploy.py'),run_name='pool_guides_verification')
build=json.loads((stage/'build-info.json').read_text())
bearer=s['token']()
def data(root,path,body=None,expected=200,auth=bearer):
 code,raw,_=s['req'](root+path,auth,data=json.dumps(body).encode() if body is not None else None)
 assert code==expected,(path,code,expected,raw[:400].decode(errors='replace'))
 return json.loads(raw).get('data') if code==200 else None
if '--disable-automatic' in sys.argv:
 root=s['base'](s['OLD']);current=data(root,'/api/v1/admin/accounts/health-monitor')
 if current['config']['enabled']:
  request=urllib.request.Request(root+'/api/v1/admin/accounts/health-monitor',data=b'{"enabled":false}',method='PUT',headers={'Content-Type':'application/json','Authorization':'Bearer '+bearer})
  with s['CLIENT'].open(request,timeout=30) as response:assert response.status==200
 after=data(root,'/api/v1/admin/accounts/health-monitor')
 expected=dict(current['config'],enabled=False);assert after['config']==expected
 (stage/'automatic-disabled.json').write_text(json.dumps({'enabled':False,'other_settings_preserved':True,'changed':current['config']['enabled']}))
 print('Automatic group inspection disabled; all other settings preserved.',flush=True)
 sys.exit(0)
public='--public' in sys.argv
roots=['https://'+host for host in s['HOSTS']] if public else [s['base'](s['NEW'])]
report={'checks':[],'assets':[],'automatic_enabled':False,'no_account_mutations':True,'no_paid_upstream_probes':True}
for root in roots:
 monitor=data(root,'/api/v1/admin/accounts/health-monitor');assert monitor['config']['enabled'] is False
 records=data(root,'/api/v1/admin/accounts/health-monitor/email-records');assert isinstance(records['items'],list) and len(records['items'])<=100
 expired=data(root,'/api/v1/admin/accounts?page=1&page_size=3&lite=1&status=billing_expired');assert expired['total']>=0 and all(item['type']=='apikey' for item in expired['items'])
 ungrouped=data(root,'/api/v1/admin/accounts?page=1&page_size=3&lite=1&group=ungrouped');assert ungrouped['total']>=0 and all(not item.get('group_ids') for item in ungrouped['items'])
 groups=data(root,'/api/v1/admin/groups?page=1&page_size=50')['items']
 group=next(item for item in groups if item['status']=='active' and item['platform']!='composite')
 coverage=data(root,'/api/v1/admin/accounts/pool/group-coverage',{'group_id':group['id'],'models':[]})
 assert coverage['available_accounts']<=coverage['total_accounts'] and coverage['available_models']<=coverage['total_models']
 assert coverage['group_id']==group['id'] and isinstance(coverage['models'],list)
 for path,body in [('/api/v1/admin/accounts/pool/group-coverage',{'group_id':-1}),('/api/v1/admin/accounts/1/models/apply-upstream',{'mode':'invalid'})]:data(root,path,body,400)
 data(root,'/api/v1/admin/accounts/health-monitor/email-records',expected=401,auth=None)
 for path in ['/admin/account-pool','/relay-guide','/canvas-guide']:
  code,raw,headers=s['req'](root+path);assert code==200 and 'html' in headers.get('Content-Type','')
 for asset in build['tutorial_assets']:
  code,raw,headers=s['req'](root+asset['path']);assert code==200 and 'html' not in headers.get('Content-Type','') and hashlib.sha256(raw).hexdigest()==asset['sha256'],asset['path']
  report['assets'].append({'root':root,'path':asset['path']})
 for path,markers in build['feature_assets'].items():
  code,raw,headers=s['req'](root+path);assert code==200 and 'html' not in headers.get('Content-Type','')
  assert all(marker in raw.decode() for marker in markers),path
  if 'HealthMonitorView-' in path:assert 'cumulativeUsage' not in raw.decode() and 'monitor-run-free' not in raw.decode()
 report['checks'].append({'root':root,'expired_count':expired['total'],'ungrouped_count':ungrouped['total'],'group_coverage_checked':True,'email_records_checked':True})
if public:
 # One authorized send to the existing saved alert recipient verifies durable
 # success/failure records. SMTP 535 is an expected unresolved configuration
 # failure, accepted by the user; it must be accurately recorded and displayed.
 root=roots[0];monitor=data(root,'/api/v1/admin/accounts/health-monitor');subject='Sub2API release validation '+build['release']
 code,raw,_=s['req'](root+'/api/v1/admin/accounts/health-monitor/test-email',bearer,data=json.dumps({'recipient':monitor['config']['recipient'],'subject':subject,'body':'Administrator-authorized alert delivery validation. No reply required.'}).encode())
 assert code in (200,400),(code,raw[:200])
 records=data(root,'/api/v1/admin/accounts/health-monitor/email-records')['items'];record=next(item for item in records if item['subject']==subject)
 assert record['status']==('success' if code==200 else 'failed')
 if code!=200:assert record.get('error')
 report['email_validation']={'http_status':code,'delivery_status':record['status'],'smtp_535': '535' in record.get('error',''),'actual_error_recorded':True}
target='public-pool-guides-verification.json' if public else 'pool-guides-verification.json'
(stage/target).write_text(json.dumps(report,indent=2),encoding='utf-8')
print(json.dumps({'public':public,'roots':len(roots),'tutorial_assets_checked':len(report['assets']),'automatic_disabled':True,'email_validation':report.get('email_validation')}),flush=True)
