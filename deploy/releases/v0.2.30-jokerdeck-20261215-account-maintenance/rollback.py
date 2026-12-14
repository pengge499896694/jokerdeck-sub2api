import runpy,pathlib
s=runpy.run_path(str(pathlib.Path(__file__).with_name('deploy.py')))
s['rollback']()
