"""Resume the verified candidate after correcting the Python 3.10 verification parser."""
import hashlib
import json
import pathlib

stage = pathlib.Path(__file__).resolve().parent
source = (stage / 'deploy.sh').read_text(encoding='utf-8')
for line in ['python3 "$stage/backup.py"\n', 'python3 "$stage/rehearse.py"\n', 'python3 "$stage/deploy.py" start\n']:
    assert source.count(line) == 1
    source = source.replace(line, '')
(stage / 'resume-deploy.sh').write_text(source, encoding='utf-8', newline='\n')
checksums = json.loads((stage / 'bundle-checksums.json').read_text())
checksums['account_maintenance_verify.py'] = hashlib.sha256((stage / 'account_maintenance_verify.py').read_bytes()).hexdigest()
(stage / 'bundle-checksums.json').write_text(json.dumps(checksums, indent=2), encoding='utf-8')
print('Prepared pre-cutover resume and updated verification checksum')
