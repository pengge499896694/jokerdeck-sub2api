"""Remove obsolete app packages only after successful live verification."""
import datetime, json, os, pathlib, runpy, shutil, subprocess, sys
stage=pathlib.Path(__file__).resolve().parent
s=runpy.run_path(str(stage/'deploy.py'),run_name='release-cleanup')
assert (stage/'final-report.json').is_file() and (stage/'public-monitor-verification.json').is_file()
assert (stage/'announcement-publication.json').is_file()
s['health'](s['NEW'])
state=dict(line.split('=',1) for line in (s['ROOT']/'.deploy-state').read_text().splitlines() if '=' in line)
assert state['container']==s['NEW'] and state['previous_container']==s['OLD']
keep_releases={stage.name, 'v0.2.28-jokerdeck-20261212-pool-guides', 'v0.2.28-jokerdeck-20261212-retire-recharge'}
keep_containers={'sub2api-'+release for release in keep_releases}
containers=json.loads(s['out'](['docker','inspect',*s['out'](['docker','ps','-aq']).split()]))
remove_containers=[]
used_images={c['Image'] for c in containers if c['State']['Running'] or c['Name'].lstrip('/') in keep_containers}
for c in containers:
    name=c['Name'].lstrip('/')
    if name.startswith('sub2api-v') and name not in keep_containers:
        assert not c['State']['Running'], ('unexpected running historical app',name)
        remove_containers.append(name)
remove_paths=[]
for root, prefix in ((s['ROOT']/'staging','v'),(s['ROOT']/'backups','pre-v')):
    resolved_root=root.resolve()
    for path in root.iterdir():
        if not path.name.startswith(prefix) or not path.is_dir() or path.is_symlink(): continue
        release=path.name.removeprefix('pre-')
        if release in keep_releases: continue
        resolved=path.resolve()
        assert resolved.parent==resolved_root and resolved!=resolved_root
        remove_paths.append(resolved)
images=[]
for line in s['out'](['docker','image','ls','--no-trunc','--format','{{.Repository}}|{{.Tag}}|{{.ID}}']).splitlines():
    repo,tag,image=line.split('|')
    if repo=='local/sub2api' and image not in used_images: images.append(repo+':'+tag)
before=shutil.disk_usage(s['ROOT'])
plan={'keep_releases':sorted(keep_releases),'remove_containers':remove_containers,'remove_paths':[str(p) for p in remove_paths],'remove_image_tags':images,'before_free_bytes':before.free,'before_used_bytes':before.used,'volumes_untouched':True,'user_data_untouched':True,'browser_compat_assets_untouched':True}
(stage/'cleanup-plan.json').write_text(json.dumps(plan,indent=2))
if '--execute' not in sys.argv:
    print(json.dumps(plan,indent=2)); sys.exit(0)
for name in remove_containers: subprocess.run(['docker','rm',name],check=True,stdout=subprocess.DEVNULL)
for image in images: subprocess.run(['docker','image','rm',image],check=True,stdout=subprocess.DEVNULL)
subprocess.run(['docker','builder','prune','-a','-f'],check=True,stdout=subprocess.DEVNULL)
for path in remove_paths: shutil.rmtree(path)
bundle=stage/'release-bundle.tar'
if bundle.is_file(): bundle.unlink()
after=shutil.disk_usage(s['ROOT'])
s['health'](s['NEW'])
for host in s['HOSTS']: assert s['curl_status'](host)==200
for name in keep_containers: assert s['inspect'](name)['Image'] in used_images
report=dict(plan,after_free_bytes=after.free,after_used_bytes=after.used,reclaimed_bytes=after.free-before.free,at=datetime.datetime.now(datetime.timezone.utc).isoformat())
(stage/'cleanup-report.json').write_text(json.dumps(report,indent=2))
print(json.dumps({'reclaimed_gib':round(report['reclaimed_bytes']/2**30,2),'free_gib':round(after.free/2**30,2),'disk_used_percent':round(100*after.used/after.total,1),'removed_historical_containers':len(remove_containers),'removed_historical_directories':len(remove_paths),'rollback_preserved':True}))
