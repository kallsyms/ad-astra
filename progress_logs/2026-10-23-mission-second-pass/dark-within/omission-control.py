"""Reproduce the approved actor18 omission only in the remote private scratch.

Requires a coordinator build lease. Never point this at the shared Mac tree:
that tree contains accepted successor changes absent from this immutable intake.
"""
from pathlib import Path
import json
import os
import subprocess

SOURCE = Path('/tmp/d1-mission-second-pass-20261023/dark-within/source')
BASELINE = Path('/tmp/d1-strike-second-pass-20261022/integration-final/source')
effects = SOURCE / 'v2/internal/bap/story_effect_commands.go'
test = SOURCE / 'v2/internal/bap/dark_within_av_test.go'
saved_effects, saved_test = effects.read_bytes(), test.read_bytes()
actor18 = '''\t\t\t{Role: 1,
\t\t\t\tRegistry: 0x41d61614,
\t\t\t\tName:     "sq_hive_basement_thrall01__thrall1",
\t\t\t\tFamily:   2,
\t\t\t\tState: ActorSensorState{Unknown04: 0,
\t\t\t\t\tUnknown05: 0,
\t\t\t\t\tEnabled:   true},
\t\t\t\tRestart: true},
'''
assert saved_effects.decode().count(actor18) == 1
environment = dict(os.environ, GOCACHE='/home/nickgregory/.cache/go-build',
                   GOTMPDIR=str(SOURCE.parent / 'go-tmp'), GOMAXPROCS='2')
command = ['go', 'test', '-json', './v2/internal/bap', '-run',
           '^TestDarkWithinAVOriginalPrivateFlowWritesWavesAndRetainsMusicAge$', '-count=1']
try:
    effects.write_text(saved_effects.decode().replace(actor18, '', 1))
    for name, prior_oracle in [('strengthened-actor18-omission', False),
                               ('prior-nine-state-actor18-omission', True)]:
        if prior_oracle:
            test.write_bytes((BASELINE / 'v2/internal/bap/dark_within_av_test.go').read_bytes())
        with (SOURCE.parent / (name + '.jsonl')).open('w') as output:
            with (SOURCE.parent / (name + '.stderr')).open('w') as errors:
                result = subprocess.run(command, cwd=SOURCE, env=environment,
                                        stdout=output, stderr=errors)
        print(name, result.returncode)
finally:
    effects.write_bytes(saved_effects)
    test.write_bytes(saved_test)
assert effects.read_bytes() == saved_effects and test.read_bytes() == saved_test
