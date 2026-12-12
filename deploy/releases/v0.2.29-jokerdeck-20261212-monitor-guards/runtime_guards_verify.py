"""Inspect only reservation flags; never output general runtime configuration."""
import json, pathlib, runpy, re

stage=pathlib.Path(__file__).resolve().parent
s=runpy.run_path(str(stage/'deploy.py'),run_name='runtime-guards')
container=s['inspect'](s['NEW'])
env=dict(line.split('=',1) for line in container['Config']['Env'] if '=' in line)
keys={'enabled','fail_closed_on_unpriced','ttl_seconds','default_max_tokens','max_output_tokens','max_input_tokens','max_reservation_usd'}
overrides={}
for key in keys:
    name='BILLING_INFLIGHT_RESERVATION_'+key.upper()
    if name in env: overrides[key]=env[name]
config=s['ROOT']/'data/config.yaml'
file_values={}; inside=False; indent=0
if config.is_file():
    for line in config.read_text().splitlines():
        if re.match(r'^\s*inflight_reservation:\s*(?:#.*)?$',line):
            inside=True; indent=len(line)-len(line.lstrip()); continue
        if inside and line.strip() and not line.lstrip().startswith('#'):
            if len(line)-len(line.lstrip())<=indent: inside=False
            else:
                match=re.match(r'^\s*([a-z_]+):\s*([^#]+)',line)
                if match and match[1] in keys: file_values[match[1]]=match[2].strip()
effective={'enabled':'true','fail_closed_on_unpriced':'true'}
effective.update(file_values); effective.update(overrides)
for key in ('enabled','fail_closed_on_unpriced'):
    assert str(effective[key]).strip('"\'').lower() in ('true','1'), ('reservation guard overridden',key)
report={'enabled':True,'fail_closed_on_unpriced':True,'file_overrides':file_values,'environment_overrides':overrides,'no_sensitive_configuration_output':True}
(stage/'runtime-guards-verification.json').write_text(json.dumps(report,indent=2))
print(json.dumps(report))
