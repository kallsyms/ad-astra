#!/usr/bin/env python3
"""Pin normal admission without assuming the Team configuration is selected."""
import importlib.util
import json
from pathlib import Path
import subprocess

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/results-team001')
spec = importlib.util.spec_from_file_location('prequalification', ROOT / 'P15-config-prequalification003.py')
prequalification = importlib.util.module_from_spec(spec)
spec.loader.exec_module(prequalification)
helper = prequalification.helper()
helper.JOURNAL.open('x').close()
context = helper.request('bootstrap-inspect', 'inspect', domain='scoreboard', field='')
assert context['catalog'] == 'restoration' and context['current']['Index'] == 56 and context['epoch'] == 0
(prequalification.BASE / 'initial-context.json').write_text(json.dumps(context, indent=2) + '\n')
status = json.loads(prequalification.docker('python3', '/run/tools/rpcs3ctl.py', 'status'))
pid = status['tracked_pid']
code = f'from pathlib import Path;print(Path("/proc/{pid}/stat").read_text().rsplit(")",1)[1].split()[19])'
start = int(prequalification.docker('python3', '-c', code).strip())
(prequalification.BASE / 'subject-ui002.json').write_text(json.dumps({'pid': pid, 'start_ticks': start}, indent=2) + '\n')
subprocess.run(['python3', str(ROOT / 'P15-read-admission002.py')], check=True)
print(json.dumps({'actual_pid': pid, 'actual_start_ticks': start, 'normal_admission_full_records_qualified': True}))
