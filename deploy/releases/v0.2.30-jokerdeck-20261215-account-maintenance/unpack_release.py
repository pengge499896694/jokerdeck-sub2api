"""Validate the uploaded archive and every release file before starting deployment."""
import hashlib
import json
import os
import pathlib
import sys
import tarfile

os.umask(0o077)
bundle = pathlib.Path(sys.argv[1]).resolve()
expected = sys.argv[2]
assert bundle.parent == pathlib.Path('/opt/sub2api/staging')
assert hashlib.sha256(bundle.read_bytes()).hexdigest() == expected, 'Uploaded bundle checksum mismatch'
target = bundle.with_name('v0.2.30-jokerdeck-20261215-account-maintenance')
assert not target.exists(), 'Release staging directory already exists; inspect before retrying'
with tarfile.open(bundle) as archive:
    assert all(item.isfile() and '/' not in item.name and '\\' not in item.name for item in archive.getmembers())
    target.mkdir(mode=0o700)
    archive.extractall(target, filter='data')
checksums = json.loads((target / 'bundle-checksums.json').read_text())
for filename, digest in checksums.items():
    assert hashlib.sha256((target / filename).read_bytes()).hexdigest() == digest, filename
print(json.dumps({'release': target.name, 'verified_files': len(checksums), 'bundle_sha256': expected}))
