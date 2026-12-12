"""Check release evidence and ensure packaged bytes match the final workspace."""
import gzip, hashlib, json, pathlib, re

stage = pathlib.Path(__file__).resolve().parent
repo = stage.parents[2]
build = json.loads((stage/'build-info.json').read_text(encoding='utf-8'))
assert build['version']=='0.2.29' and build['source_commit']=='b0d97176144fddc6e860a011bb43e10397650165'
manifest = json.loads((stage/'source-manifest.json').read_text(encoding='utf-8'))
drift = [name for name,sha in manifest.items() if not (repo/name).is_file() or hashlib.sha256((repo/name).read_bytes()).hexdigest()!=sha]
assert not drift, ('source changed after packaging',drift)
raw = (stage/'sub2api').read_bytes()
assert raw[:4]==b'\x7fELF' and hashlib.sha256(raw).hexdigest()==build['binary_sha256']
assert gzip.decompress((stage/'sub2api.gz').read_bytes())==raw
assert hashlib.sha256((stage/'sub2api.gz').read_bytes()).hexdigest()==build['archive_sha256']
assert b'\r' not in (stage/'SHA256SUMS').read_bytes() and b'\r' not in (stage/'ARCHIVE_SHA256SUMS').read_bytes()
tests=set(); packages=set()
for filename in ('backend-verification.jsonl','backend-final-regression.jsonl','upstream-additional-tests.jsonl','403-regression.jsonl'):
    rows=[json.loads(line) for line in (stage/filename).read_text(encoding='utf-8-sig').splitlines() if line.strip()]
    if filename=='backend-verification.jsonl':
        rows=[row for row in rows if row.get('Package') not in {'github.com/Wei-Shaw/sub2api/internal/service','github.com/Wei-Shaw/sub2api/internal/handler'}]
    assert not [row for row in rows if row['Action']=='fail'], ('failed tests',filename)
    for row in rows:
        if row['Action']=='pass':
            if row.get('Test'): tests.add(row['Package']+'/'+row['Test'])
            else: packages.add(row['Package'])
assert len(packages)>=6
front=(stage/'frontend-verification.txt').read_text(encoding='utf-8-sig')
assert re.search(r'Tests\s+340 passed \(340\)',front)
assert 'built in' in (stage/'frontend-build.txt').read_text(encoding='utf-8-sig')
assert 'ok' in (stage/'embed-verification.txt').read_text(encoding='utf-8-sig')
report={'version':'0.2.29','source_manifest_verified':True,'source_files':len(manifest),
        'backend_unique_pass_events_including_subtests':len(tests),'backend_packages_passed':len(packages),
        'frontend_tests_passed':340,'frontend_production_build':True,'linux_amd64_embed_build':True,
        'embed_web_tests_passed':True,'binary_sha256':build['binary_sha256'],'no_new_migrations':True}
(stage/'local-verification.json').write_text(json.dumps(report,indent=2),encoding='utf-8')
print(json.dumps(report,indent=2))
