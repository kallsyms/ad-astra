"""Prearmed single-client owned entrance/ammo checks before the measured window."""
import argparse
import fcntl
import json
from pathlib import Path
import sqlite3
import sys
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/infrastructure/cold-s01-boolean083')
sys.path[:0] = [str(ROOT), str(ROOT / 'input')]
import control083
import request083
from rpcs3_inactivity_probe import changes


def main(phase):
    run = ROOT / ('runtime-' + phase)
    out = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/cold-s01-boolean083') / ('runtime-' + phase) / 'evidence/client/reentry1/client'
    result = dict(phase=phase, ordinary_fire_count=0, ammo_fill_invocations=0)

    def guest(arguments):
        return control083.execute(phase, ['env', 'PYTHONPATH=/run/tools:/run/observer', 'python3', *arguments])

    try:
        (out / 'preparation-once083.lock').open('x').close()
        process = json.loads(guest(['-c', 'import json;from rpcs3_assist_probe import process_identity;print(json.dumps(process_identity()))']))
        guest(['/run/observer/read_crota_binding023.py', '--pid', str(process[0]), '--start-ticks', str(process[1]),
               '--output', '/run/evidence/reentry1/client/owned-body083.jsonl'])
        body = json.loads((out / 'owned-body083.jsonl').read_text().splitlines()[0])
        identity = json.loads((out / 'identity-before-world083.json').read_text())['identity']
        assert body['hardware_sha256'] == identity['hardware']['2000000011f35ec8']
        guest(['/run/observer/read_eligibility023.py', '--binding', '/run/evidence/reentry1/client/owned-body083.jsonl',
               '--output', '/run/evidence/reentry1/client/alive-eligibility.json'])
        guest(['/run/observer/sample083.py', '--binding', '/run/evidence/reentry1/client/alive-eligibility.json',
               '--output', '/run/evidence/reentry1/client/alive-source083.json'])
        request083.native_matches(json.loads((out / 'alive-source083.json').read_text()), phase, True, time.time())
        with sqlite3.connect((run / 'server/working.sqlite').resolve().as_uri() + '?mode=ro', uri=True) as db:
            rows = [(i, json.loads(raw)) for i, raw in db.execute('select id,state_json from game_instances')]
        inspection = json.loads((out.parents[2] / 'probe/requests-reentry1/inspect.receipt.json').read_text())
        assert inspection['status'] == 'observed'
        selected = request083.prior.context(inspection['result'])['activity']
        matching = [(i, value) for i, value in rows if i == selected and value['activity'] == 'crotas-end']
        assert len(matching) == 1
        instance, value = matching[0]
        assert value['owner'] == 'generated-destination/generated-destination:titan-light8'
        state = value['state']
        assert state['phase'] == state['scene'] == 'hellmouth-descent' and state['stats']['deaths'] == state['stats']['kills'] == 0
        context = dict(instance=instance, **{k: state[k] for k in ('phase', 'scene', 'sceneEpoch', 'observationEpoch')})
        (out / 'crota-context083.json').write_text(json.dumps(context, indent=2) + '\n')
        clock_code = 'import json;from rpcs3ctl import PineClient;from rpcs3_assist_probe import process_identity;from rpcs3_inactivity_probe import inspect;print(json.dumps(inspect(PineClient(28012),process_identity,input_clocks_only=True)))'
        before_clock = json.loads(guest(['-c', clock_code]))
        control083.ctl(phase, 'pad', 'press', 'triangle', '--duration', '1.3')
        control083.ctl(phase, 'pad', 'stick', 'right', '--x', '0', '--y', '.9', '--duration', '1.3')
        ammo = json.loads(guest(['/run/tools/rpcs3_ammo_assist.py']))
        heavy = next(row for row in ammo['weapons'] if row['slot'] == 2)
        assert ammo['owner'] == body['owner'] and ammo['active_slot'] == 2 and heavy['definition'] == '80a6a0a0'
        if heavy['loaded'] < 2:
            if heavy['reserve'] < 2:
                result['ammo_fill_invocations'] = 1
                guest(['/run/tools/rpcs3_ammo_assist.py', '--fill', '--output', '/run/evidence/reentry1/client/ammo-fill083.jsonl'])
            control083.ctl(phase, 'pad', 'press', 'square', '--duration', '.3')
            time.sleep(4)
        ammo = json.loads(guest(['/run/tools/rpcs3_ammo_assist.py']))
        heavy = next(row for row in ammo['weapons'] if row['slot'] == 2)
        assert ammo['owner'] == body['owner'] and ammo['active_slot'] == 2 and heavy['definition'] == '80a6a0a0' and heavy['loaded'] == 2
        (out / 'ammo-ready.json').write_text(json.dumps(ammo, indent=2) + '\n')
        after_clock = json.loads(guest(['-c', clock_code]))
        clock_change = changes(before_clock, after_clock)
        (out / 'input-clocks083.json').write_text(json.dumps(dict(before=before_clock, after=after_clock, changes=clock_change), indent=2) + '\n')
        assert all(clock_change[name] for name in ('digital_advanced', 'analog_advanced', 'combined_advanced'))
        control083.ctl(phase, 'screenshot', '--full-screen', '/run/evidence/reentry1/client/floor-ready083.png')
        result.update(status='ready', owner=body['owner'], process=process)
    except Exception as error:
        result.update(status='refused', error=str(error))
        raise
    finally:
        (out / 'preparation083.json').write_text(json.dumps(result, indent=2) + '\n')


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('phase', choices=('A', 'B', 'A2'))
    with (ROOT / 'controller083.lock').open('a') as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        main(parser.parse_args().phase)
