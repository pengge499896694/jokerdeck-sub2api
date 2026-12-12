import gzip, hashlib, json, os, pathlib, subprocess
stage = pathlib.Path(__file__).resolve().parent
repo = stage.parents[2]
build = json.loads((stage/'build-info.json').read_text(encoding='utf-8'))
env = dict(os.environ, GOOS='linux', GOARCH='amd64', CGO_ENABLED='0')
flags = '-s -w -X main.Version=0.2.29 -X main.Commit='+build['commit']+' -X main.Date='+build['built_at']+' -X main.BuildType=release'
subprocess.run(['go','build','-tags','embed','-trimpath','-ldflags',flags,'-o',str(stage/'sub2api'),'./cmd/server'],cwd=repo/'backend',env=env,check=True)
raw = (stage/'sub2api').read_bytes()
assert raw[:4] == b'\x7fELF'
archive = gzip.compress(raw, compresslevel=6, mtime=0)
(stage/'sub2api.gz').write_bytes(archive)
build['binary_sha256'] = hashlib.sha256(raw).hexdigest()
build['archive_sha256'] = hashlib.sha256(archive).hexdigest()
(stage/'SHA256SUMS').write_text(build['binary_sha256']+'  sub2api\n',encoding='utf-8',newline='\n')
(stage/'ARCHIVE_SHA256SUMS').write_text(build['archive_sha256']+'  sub2api.gz\n',encoding='utf-8',newline='\n')
(stage/'build-info.json').write_text(json.dumps(build,indent=2),encoding='utf-8')
print(json.dumps({'binary_bytes':len(raw),'archive_bytes':len(archive),'binary_sha256':build['binary_sha256']}))
