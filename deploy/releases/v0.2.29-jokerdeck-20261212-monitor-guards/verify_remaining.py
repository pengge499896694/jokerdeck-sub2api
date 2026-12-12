"""Run upstream tests outside the first regression selection and audit preservation."""
import hashlib, json, os, pathlib, re, subprocess

stage = pathlib.Path(__file__).resolve().parent
repo = stage.parents[2]
selection = re.compile('GPT63|GPT6_3|ServiceTierBilling|QuotaAutoReset|AutoReset|Cooldown|Inflight|Reservation|Passive|Pool|ModelAvailability|ModelNotFound|Unavailable|503|Forbidden|HealthMonitor|Breach|BillingCache|LongContext|ReasoningEffort|UpstreamBillingProbe')
changed = subprocess.check_output(['git','diff','--name-only','v0.2.28','v0.2.29^{}'],cwd=repo,text=True).splitlines()
remaining = {}
for name in changed:
    if name.endswith('_test.go'):
        path = repo / name
        for test in re.findall(r'^func (Test\w+)\(',path.read_text(encoding='utf-8'),re.M):
            if not selection.search(test):
                package = './'+path.parent.relative_to(repo/'backend').as_posix()
                remaining.setdefault(package,[]).append(test)
before = json.loads((stage.with_name('v0.2.28-jokerdeck-20261212-monitor-guards')/'source-manifest.json').read_text(encoding='utf-8'))
regression_adjustments = {'backend/internal/service/openai_oauth_passthrough_test.go',
                          'backend/internal/handler/openai_gateway_handler_test.go'}
drift = []
for name, checksum in before.items():
    if name in changed or name in regression_adjustments: continue
    path = repo / name
    if not path.is_file() or hashlib.sha256(path.read_bytes()).hexdigest() != checksum:
        drift.append(name)
assert not drift, ('custom source changed outside the official delta',drift)
report = {'official_files':len(changed),'unrelated_source_preserved':True,'additional_upstream_tests':remaining}
(stage/'upgrade-verification.json').write_text(json.dumps(report,indent=2),encoding='utf-8')
print(json.dumps({'unrelated_source_preserved':True,'additional_test_functions':sum(len(t) for t in remaining.values()),'packages':len(remaining)}),flush=True)
if remaining:
    names = sorted({name for tests in remaining.values() for name in tests})
    env = dict(os.environ,GOPROXY='https://goproxy.cn,direct')
    with (stage/'upstream-additional-tests.jsonl').open('wb') as out, (stage/'upstream-additional-tests-stderr.txt').open('wb') as err:
        subprocess.run(['go','test',*sorted(remaining),'-run','^('+'|'.join(names)+')$','-count=1','-json'],cwd=repo/'backend',env=env,stdout=out,stderr=err,check=True)
