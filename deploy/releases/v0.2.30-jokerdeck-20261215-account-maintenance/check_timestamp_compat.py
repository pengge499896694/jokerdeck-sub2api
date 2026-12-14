"""Check every RFC3339Nano fractional length on the deployment host's Python."""
import ast
import datetime
import pathlib
import re

module = ast.parse(pathlib.Path(__file__).with_name('account_maintenance_verify.py').read_text())
function = next(node for node in module.body if isinstance(node, ast.FunctionDef) and node.name == 'timestamp')
namespace = {'datetime': datetime, 're': re}
exec(compile(ast.Module(body=[function], type_ignores=[]), 'timestamp-check', 'exec'), namespace)
for digits in range(10):
    fraction = '.' + '123456789'[:digits] if digits else ''
    for zone in ['Z', '+08:00']:
        value = '2026-12-15T04:00:00' + fraction + zone
        assert namespace['timestamp'](value) is not None, value
print('20 RFC3339Nano timestamp variants parsed correctly')
