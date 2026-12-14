"""Read-only checks of model aggregation, public assets and saved settings."""
import hashlib,json,pathlib,re,runpy,sys

stage=pathlib.Path(__file__).parent
s=runpy.run_path(str(stage/'deploy.py'))
public='--public' in sys.argv
roots=['https://'+host for host in s['HOSTS']] if public else [s['base'](s['NEW'])]
bearer=s['token']()
build=json.loads((stage/'build-info.json').read_text())
report={'public':public,'checks':[],'no_paid_requests':True,'saved_config_preserved':True}

def model_id(value,platform):
    value=value.strip().lower().removeprefix('models/')
    value=re.sub(r'^(claude-[a-z]+-\d+)\.(\d+)(.*)$',r'\1-\2\3',value)
    if platform=='openai' and not value.startswith('claude-'):
        candidate=value.rsplit('/',1)[-1].strip().replace('_','-')
        candidate='-'.join(candidate.split())
        while '--' in candidate:candidate=candidate.replace('--','-')
        if candidate.startswith('gpt5'):candidate='gpt-5'+candidate.removeprefix('gpt5')
        if candidate.startswith('gpt-') or 'codex' in candidate:
            for old,new in [('gpt-5.4mini','gpt-5.4-mini'),('gpt-5.4nano','gpt-5.4-nano'),('gpt-5.3-codexspark','gpt-5.3-codex-spark'),('gpt-5.3codexspark','gpt-5.3-codex-spark'),('gpt-5.3codex','gpt-5.3-codex')]:candidate=candidate.replace(old,new)
            value=re.sub(r'^(gpt-6\.[12])(sol|terra|astra)(?=-|$)',r'\1-\2',candidate)
    return value

def assert_private_fields_absent(value):
    if isinstance(value,dict):
        assert not set(value)&{'accounts','email','notification_error','recipient','cost_usd','error_message','account_id'},'User overview exposed private fields'
        for child in value.values():assert_private_fields_absent(child)
    elif isinstance(value,list):
        for child in value:assert_private_fields_absent(child)

def fetch(root,path,auth=None):
    code,body,headers=s['req'](root+path,auth)
    assert code==200,(path,code)
    return body,headers

for root in roots:
    overview=json.loads(fetch(root,'/api/v1/groups/health-monitor',bearer)[0])['data']
    assert_private_fields_absent(overview)
    rates=[];model_count=0;merged_examples=[]
    for group in overview['groups']:
        assert isinstance(group['platform'],str) and isinstance(group['rate_multiplier'],(int,float))
        rates.append(group['rate_multiplier'])
        keys=[model_id(model['model_id'],group['platform']) for model in group['models']]
        assert len(keys)==len(set(keys)),('Duplicate model aliases in user overview',group['id'])
        assert all(model['status'] in {'available','unavailable','unknown'} for model in group['models'])
        model_count+=len(keys)
        for model in group['models']:
            if model['model_id']=='claude-fable-5-2':merged_examples.append({'group_id':group['id'],'model_id':model['model_id'],'status':model['status']})
    assert rates==sorted(rates,reverse=True),'Group multipliers are not descending'
    monitor=json.loads(fetch(root,'/api/v1/admin/accounts/health-monitor',bearer)[0])['data']
    old_config=json.loads(fetch(s['base'](s['OLD']),'/api/v1/admin/accounts/health-monitor',bearer)[0])['data']['config']
    assert monitor['config']==old_config,'Saved health monitor settings changed'
    aggregation_checks=0
    for group in monitor['state']['groups']:
        platform=group['platform'];sources={};unresolved=False
        for account in group['accounts']:
            if account['state']=='unknown' and account['schedulable'] and not account['models']:unresolved=True
            latest={}
            for model in account['models']:
                key=model_id(model['model_id'],platform);previous=latest.get(key)
                if previous is None or previous.get('skipped',False) and not model.get('skipped',False) or previous.get('skipped',False)==model.get('skipped',False) and (model.get('checked_at','')>previous.get('checked_at','') or model.get('checked_at','')==previous.get('checked_at','') and model['healthy']):latest[key]=model
            for key,model in latest.items():
                status='unknown';eligible=account['state'] not in {'manual_disabled','expired'}
                if eligible and account['schedulable'] and model['healthy'] and not model.get('skipped',False) and model.get('schedulable',True):status='available'
                elif eligible and not model['healthy'] and model['attempts']>0 and not model.get('skipped',False):status='unavailable'
                sources.setdefault(key,[]).append(status)
        keys=[]
        for model in group['models']:
            key=model_id(model['model_id'],platform);keys.append(key);statuses=sources.get(key,[])
            expected='available' if 'available' in statuses else 'unknown' if not statuses or 'unknown' in statuses or unresolved else 'unavailable'
            assert model['status']==expected,('Group aggregation mismatch',group['id'],key,model['status'],expected)
            aggregation_checks+=1
        assert len(keys)==len(set(keys)),('Duplicate aliases in administrator overview',group['id'])
    asset_hashes={}
    for path,markers in build['feature_assets'].items():
        body,headers=fetch(root,path)
        assert 'html' not in headers.get('Content-Type','') and all(marker in body.decode() for marker in markers),(path,'missing UI feature markers')
        asset_hashes[path]=hashlib.sha256(body).hexdigest()
        if public:
            candidate=fetch(s['base'](s['NEW']),path)[0]
            assert body==candidate,(path,'public asset differs from candidate')
    for path in ['/health-monitor','/admin/health-monitor','/login']:
        body,headers=fetch(root,path)
        assert b'<html' in body and 'html' in headers.get('Content-Type',''),path
    report['checks'].append({'root':root,'visible_groups':len(overview['groups']),'unique_models':model_count,'aggregation_checks':aggregation_checks,'rate_descending':True,'private_fields_redacted':True,'merged_fable_examples':merged_examples,'feature_asset_hashes':asset_hashes,'saved_config_preserved':True})

name='public-health-model-verification.json' if public else 'health-model-verification.json'
(stage/name).write_text(json.dumps(report,indent=2),encoding='utf-8')
print(json.dumps({'public':public,'roots':len(roots),'aggregation_checks':sum(row['aggregation_checks'] for row in report['checks']),'no_paid_requests':True,'saved_config_preserved':True}),flush=True)
