import runpy, pathlib, json
s = runpy.run_path(str(pathlib.Path(__file__).with_name('deploy.py')), run_name='verify-existing-candidate')
s['health'](s['OLD'])
s['health'](s['NEW'])
assert s['CONF'].read_bytes() == (s['BACKUP']/'nginx.conf').read_bytes()
assert s['out'](['docker','exec',s['NEW'],'sha256sum','/app/sub2api']).split()[0] == json.loads((s['STAGE']/'build-info.json').read_text())['binary_sha256']
old, new = s['inspect'](s['OLD']), s['inspect'](s['NEW'])
assert old['Config']['Env'] == new['Config']['Env']
assert s['runtime_settings'](old) == s['runtime_settings'](new)
print('Existing candidate binary and environment reverified; traffic remains on the old container.', flush=True)
