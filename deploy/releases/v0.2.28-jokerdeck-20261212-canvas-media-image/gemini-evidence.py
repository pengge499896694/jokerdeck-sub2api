import pathlib, runpy, json
stage = pathlib.Path('/opt/sub2api/staging/v0.2.28-jokerdeck-20261212-canvas-media-image')
s = runpy.run_path(str(stage/'deploy.py'), run_name='gemini-evidence')
def sql(query):
    return s['out'](['docker','exec','sub2api-postgres','psql','-U','sub2api','-d','sub2api','-Atc',query]).strip()
usage = json.loads(sql("SELECT COALESCE(json_agg(t),'[]'::json) FROM (SELECT model,request_id,image_count,image_size,actual_cost,total_cost,created_at FROM usage_logs WHERE account_id=30 AND created_at>='2026-12-12T01:35:00Z' ORDER BY id DESC LIMIT 5) t"))
key = sql('SELECT key FROM api_keys WHERE id=241')
code,body,headers = s['req'](s['base'](s['NEW'])+'/v1/models?health=true',key)
assert code==200
status = json.loads(body)
report = {'usage':usage,'model_health':[row for row in status['data'] if 'gemini-nano-banana-3' in row['id']], 'status_count':len(status['data']), 'status_query_paid_requests':status['paid_requests']}
(stage/'gemini-result-evidence.json').write_text(json.dumps(report,ensure_ascii=False,indent=2))
print(json.dumps(report,ensure_ascii=False))
