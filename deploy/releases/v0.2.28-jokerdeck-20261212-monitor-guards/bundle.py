import pathlib, shutil, tarfile
stage=pathlib.Path(__file__).resolve().parent
repo=stage.parents[2]
for name in ('final-backend-verification.jsonl','frontend-verification.txt','frontend-build.txt'):
    shutil.copy2(repo/name,stage/name)
with tarfile.open(stage/'release-bundle.tar','w') as bundle:
    for path in stage.iterdir():
        if path.is_file() and (path.suffix in ('.py','.sh','.json','.md','.jsonl','.txt') or path.name in ('sub2api.gz','SHA256SUMS','ARCHIVE_SHA256SUMS')):
            bundle.add(path,arcname=path.name)
print((stage/'release-bundle.tar').stat().st_size)
