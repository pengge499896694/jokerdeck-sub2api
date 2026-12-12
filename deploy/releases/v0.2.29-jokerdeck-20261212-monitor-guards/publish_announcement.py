"""Publish the explicitly requested in-site release announcement once."""
import json, pathlib, runpy
stage=pathlib.Path(__file__).resolve().parent
s=runpy.run_path(str(stage/'deploy.py'),run_name='announcement-publication')
assert s['CONF'].read_bytes().count(s['NEW_LINE'])==s['UPSTREAMS']
s['health'](s['NEW'])
root=s['base'](s['NEW']); bearer=s['token']()
title='12 月 12 日更新｜0.2.29、新版画布与请求保护'
content=(stage/'announcement.md').read_text(encoding='utf-8').strip()
code,raw,_=s['req'](root+'/api/v1/admin/announcements?search='+s['urllib'].parse.quote(title),bearer)
assert code==200
data=json.loads(raw)['data']; items=data['items']
existing=next((item for item in items if item['title']==title),None)
if existing:
    assert existing['content']==content and existing['status']=='active'
    announcement=existing
else:
    body={'title':title,'content':content,'status':'active','notify_mode':'silent','targeting':{}}
    code,raw,_=s['req'](root+'/api/v1/admin/announcements',bearer,json.dumps(body,ensure_ascii=False).encode())
    assert code in (200,201),(code,raw[:300])
    announcement=json.loads(raw)['data']
code,raw,_=s['req'](root+'/api/v1/admin/announcements/'+str(announcement['id']),bearer)
assert code==200 and json.loads(raw)['data']['content']==content
report={'id':announcement['id'],'title':title,'status':'active','notify_mode':'silent','content_verified':True,'email_sent':False}
(stage/'announcement-publication.json').write_text(json.dumps(report,ensure_ascii=False,indent=2),encoding='utf-8')
print(json.dumps(report,ensure_ascii=False))
