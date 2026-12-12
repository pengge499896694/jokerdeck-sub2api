"""Merge the official version delta onto the working tree, preserving local edits."""
import hashlib
import json
import pathlib
import subprocess
import sys

stage = pathlib.Path(__file__).resolve().parent
repo = stage.parents[2]
scratch = stage / 'upstream-merge'
scratch.mkdir(exist_ok=True)

def git(*args):
    return subprocess.check_output(['git', *args], cwd=repo)

def blob(ref, name):
    p = subprocess.run(['git', 'show', ref + ':' + name], cwd=repo, capture_output=True)
    return p.stdout if p.returncode == 0 else None

paths = git('diff', '--name-only', 'v0.2.28', 'v0.2.29^{}').decode().splitlines()
report = []
for name in paths:
    target = repo / name
    local = target.read_bytes() if target.is_file() else None
    base = blob('v0.2.28', name)
    incoming = blob('v0.2.29^{}', name)
    folder = scratch / name
    folder.mkdir(parents=True, exist_ok=True)
    saved = folder / 'local'
    if saved.exists():
        local = saved.read_bytes()
    elif local is not None:
        saved.write_bytes(local)
    item = {'path': name, 'local_exists': local is not None,
            'before_sha256': hashlib.sha256(local).hexdigest() if local is not None else None}
    keep_crlf = local is not None and b'\x00' not in local and b'\r\n' in local
    if local is not None and b'\x00' not in local:
        local = local.replace(b'\r\n', b'\n')
    if local == incoming:
        merged, state = local, 'already-current'
    elif local == base:
        merged, state = incoming, 'upstream'
    elif incoming is None or base is None or local is None:
        merged, state = local, 'conflict-presence'
    else:
        (folder / 'normalized-local').write_bytes(local)
        (folder / 'base').write_bytes(base)
        (folder / 'incoming').write_bytes(incoming)
        p = subprocess.run(['git', 'merge-file', '-p', '--diff3', '-L', 'local', '-L', 'v0.2.28', '-L', 'v0.2.29',
                            str(folder / 'normalized-local'), str(folder / 'base'), str(folder / 'incoming')], cwd=repo, capture_output=True)
        assert p.returncode >= 0, p.stderr
        merged, state = p.stdout, 'merged' if p.returncode == 0 else 'conflict'
    item['state'] = state
    if merged is not None:
        (folder / 'merged').write_bytes(merged)
    report.append(item)
    if '--apply' in sys.argv and not state.startswith('conflict') and state != 'already-current':
        if merged is None:
            assert target.resolve().is_relative_to(repo.resolve())
            target.unlink()
        else:
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_bytes(merged.replace(b'\n', b'\r\n') if keep_crlf and b'\x00' not in merged else merged)
(stage / 'upstream-merge-report.json').write_text(json.dumps(report, indent=2), encoding='utf-8')
print(json.dumps({'official_commit': git('rev-parse', 'v0.2.29^{}').decode().strip(),
                  'files': len(report), 'conflicts': [x['path'] for x in report if x['state'].startswith('conflict')],
                  'states': {state: sum(x['state'] == state for x in report) for state in sorted({x['state'] for x in report})}}, indent=2))
