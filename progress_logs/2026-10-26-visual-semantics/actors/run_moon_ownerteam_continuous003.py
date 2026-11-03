#!/usr/bin/env python3
"""One disposable, owned Moon window using the already reviewed helpers."""
import argparse
from datetime import datetime
import json
import math
from pathlib import Path
import re
import subprocess
import time
from PIL import Image

ROOT = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001')
CLIENT = 'd1-visual-semantics-actors-20261026-client'
SERVER = 'd1-visual-semantics-actors-20261026-server'
BINARY = '74af5dc6b325979b5bfed14585de67bef08069f296fdf763a09fd2896e85c3b0'
GUEST = '/run/evidence/probe/ownerteam-ordinary003'
CONTROL = '/run/tools/rpcs3ctl.py'
DOCKER = ['docker', 'exec', '-e', 'DISPLAY=:99', '-e', 'XDG_CONFIG_HOME=/run/client',
          '-e', 'RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log',
          '-e', 'PYTHONPATH=/run/evidence/tools:/run/tools', CLIENT]





def execute(args, invoke=subprocess.run, now=time.time, sleep=time.sleep):
    args.output.mkdir(exist_ok=False)
    journal = []
    phase = 'preflight'

    def call(label, command, tolerate_absent=False, timeout=45):
        nonlocal phase
        phase = label
        start = now()
        result = invoke(command, capture_output=True, text=True, timeout=timeout)
        (args.output / (label + '.stdout')).write_text(result.stdout)
        (args.output / (label + '.stderr')).write_text(result.stderr)
        journal.append(dict(phase=label, command=command, start=start, end=now(),
                            returncode=result.returncode))
        (args.output / 'commands.json').write_text(json.dumps(journal, indent=2) + '\n')
        if result.returncode and not (tolerate_absent and 'interaction has no entity' in result.stderr):
            raise RuntimeError(label + ' refused; no dependent input follows')
        return result

    guard = DOCKER + ['python3', '-c',
        'import json; import read_moon_capture as r; c=r.PineClient(28012); '
        f'assert r.process_identity()==({args.pid},{args.start_ticks}); r.verify_peer(28012,{args.pid}); '
        'assert c.query_string("uuid")==r.UUID; '
        'assert c.read("read32",c.read("read32",0x01abc8ac)+0x90)==8; '
        'p,g=r.player_snapshot(c); print(json.dumps(dict(player=p,guardian=g)))']
    target = DOCKER + ['python3', '/run/tools/rpcs3_interaction_target.py',
        '--key', '25211add', '--index', '41', '--expected-config', '0x80d5e3bc', '--pid', str(args.pid)]
    try:
        if call('execution-user', DOCKER + ['id', '-u']).stdout.strip() != '0':
            raise RuntimeError('unexpected execution user')
        original_player = json.loads(call('spawn-owner', guard).stdout)
        # Resolve/import the existing guarded physics path outside Deploy time.
        physics = json.loads(call('spawn-physics-discovery', DOCKER + ['python3', CONTROL,
            'memory', 'actor', '--physics-component', 'auto']).stdout)
        if physics['physics']['owner'] != original_player['guardian']:
            raise RuntimeError('pre-deploy physics discovery changed the owned player')
        # Qualify the already-loaded A/B sources before consuming the ordinary
        # deployment/travel window. Pose is setup provenance, not frozen here.
        early_context = """import json,time
from pathlib import Path
import read_moon_capture as r
import moon_capture_filter_context as refs
import read_crota_volume_source as resources
from rpcs3_sensor_catalog import catalog
c=r.PineClient(28012);expected=(%d,%d)
assert r.process_identity()==expected;r.verify_peer(28012,expected[0]);assert c.query_string('uuid')==r.UUID
p,g=r.player_snapshot(c)
assert c.read('read32',c.read('read32',0x01abc8ac)+0x90)==8
out=Path(%r)
def retain(stage,**values):
 with out.with_suffix('.jsonl').open('a') as stream:stream.write(json.dumps(dict(stage=stage,time=time.time(),**values))+chr(10))
sensors=catalog(c)
context=refs.qualify_with_journal(c,sensors['sensors'],resources.resource,retain)
after,owner=r.player_snapshot(c,g)
retain('context-qualified',process=expected,guardian=g,player=p,player_after=after,context=context)
assert owner==g and r.process_identity()==expected
assert c.read('read32',c.read('read32',0x01abc8ac)+0x90)==8
with out.open('x') as stream:json.dump(context,stream,indent=2)
""" % (args.pid,args.start_ticks,GUEST+'/early-filter-context.json')
        call('early-filter-context', DOCKER + ['python3', '-c', early_context])
        # Disclosed player-only fixture before the event approach. No refresh
        # runs during the Filter measurement, and unknown limits refuse.
        call('player-vitality-inspect', DOCKER + ['python3', '/run/tools/rpcs3_vitality_assist.py',
            '--output', GUEST + '/native/vitality-inspect.json'])
        call('player-vitality-scale', DOCKER + ['python3', '/run/tools/rpcs3_vitality_assist.py',
            '--scale', '100', '--output', GUEST + '/native/vitality-scale.json'])
        deadline = now() + 120
        deploy = None
        pattern = re.compile(r'time=(\S+).*msg="public event deploy" instance=' +
                             re.escape(args.instance) + r' site=moon_world/1/25211add/pf_event_countdown_dropship\[0\] occurrence=(\d+)')
        poll = 0
        while now() < deadline:
            logs = call('deploy-poll-%03d' % poll,
                        ['docker', 'logs', '--since', '3m', '--tail', '120', SERVER])
            matches = pattern.findall(logs.stdout + logs.stderr)
            if matches:
                if len(matches) != 1 or int(matches[0][1]) <= 0:
                    raise RuntimeError('ambiguous ordinary deployment')
                deploy = datetime.fromisoformat(matches[0][0].replace('Z', '+00:00')).timestamp()
                break
            poll += 1
            sleep(1)
        if deploy is None or now() > deploy + 38:
            raise RuntimeError('deployment missing or already too late for this sequence')
        # The source-bound entity must also exist at the measured ground pose.
        # Wait at the admitted spawn, outside the landing region, during descent.
        sleep(max(0, deploy + 33 - now()))
        call('ground-owner', guard)
        first = None
        for index in range(5):
            if now() > deploy + 38:
                break
            result = call('ground-target-%02d' % index, target, tolerate_absent=True)
            if not result.returncode:
                first = json.loads(result.stdout)
                break
            sleep(1)
        if first is None:
            raise RuntimeError('no exact grounded entity within the bounded window')
        sleep(1)
        second = json.loads(call('ground-target-confirm', target).stdout)
        for value in (first, second):
            if not value['sensed_has_live_entity'] or any(abs(a-b) > 0.0001 for a, b in
                    zip(value['position'], [-297.29290771484375, -359.6213073730469, -0.5])):
                raise RuntimeError('source entity is not at the measured ground position')
        for key in ('entity_handle', 'entity_address', 'sensed_generation', 'position'):
            if first[key] != second[key]:
                raise RuntimeError('grounded entity changed; do not follow replacement')
        if now() > deploy + 40:
            raise RuntimeError('grounding left insufficient ordinary deployment time')
        # Actual004 qualified floor/contact pose, not a marker coordinate.
        # Use the existing actor writer once; all its physics/owner/writeback
        # guards remain enabled. No full route, repeated discovery or OCR dwell.
        before_hop = json.loads(call('known-floor-hop-owner', guard).stdout)
        if before_hop['guardian'] != original_player['guardian']:
            raise RuntimeError('owned player changed before known floor hop')
        player = before_hop['player']
        call('known-floor-direct-hop', DOCKER + ['python3', CONTROL, 'memory', 'actor',
            '--address', hex(player['address']), '--physics-component', 'auto',
            '--expect', *[str(x) for x in player['position']],
            '--expect-angles', *[str(x) for x in player['angles']],
            '--position', '-296.5524597167969', '-351.0046691894531', '-0.8623203635215759',
            '--angles', '4.630000114440918', '0',
            '--output', GUEST + '/native/known-floor-hop.json'])
        # Actual002 settled positive-contact floor point, inside the same
        # qualified corridor. Ordinary movement remains bounded and measured.
        ordinary_start = json.loads(call('ordinary-pulse-start', guard).stdout)
        try:
            call('bounded-stick-pulse-interior-00', DOCKER + ['python3', CONTROL,
                'pad', 'stick', 'left', '--x=0', '--y=-0.65', '--duration', '0.18'])
        finally:
            call('after-interior-pulse-neutral', DOCKER + ['python3', CONTROL, 'pad', 'set',
                '--lx', '128', '--ly', '128', '--rx', '128', '--ry', '128', '--ttl-ms', '1500'])
        sleep(.12)
        after_hop = json.loads(call('ordinary-interior-arrival', guard).stdout)
        if after_hop['guardian'] != original_player['guardian']:
            raise RuntimeError('owned player changed after known floor movement')
        (args.output / 'navigation.json').write_text(json.dumps(dict(
            kind='one guarded known-floor hop plus short ordinary movement',
            source='ownerteam-ordinary002 held001/qualification.json, actual0.866m corridor traversal/contact1 and positive original prompt',
            before=before_hop, after=after_hop, ordinary_start=ordinary_start,
            ordinary_displacement_m=math.dist(ordinary_start['player']['position'], after_hop['player']['position']),
            limit='Assisted travel only. Fresh actual contact/prompt/defense gates still decide eligibility.'
        ), indent=2) + '\n')
        call('held-qualification', DOCKER + ['python3', '/run/evidence/tools/qualify_moon_capture_filter.py',
                                           '--character', hex(args.character), '--output-dir', GUEST + '/held001'])
        prompt = args.output / 'prompt-before-Ghost-original.png'
        guest_prompt = '/run/evidence/' + str(prompt.relative_to(ROOT))
        call('prompt-original', DOCKER + ['python3', CONTROL, 'screenshot', guest_prompt, '--full-screen'])
        derived = args.output / 'prompt-OCR-derived.png'
        Image.open(prompt).crop((595, 527, 780, 567)).resize((740, 160)).save(derived)
        text = call('prompt-OCR', ['tesseract', str(derived), 'stdout', '--psm', '7'], timeout=5).stdout
        # This font's D is read as B or P in human-reviewed positive originals.
        # The complete remaining label and its fixed region are still required.
        if not re.search(r'\b[bdp]eploy\s+ghost\b', text, re.IGNORECASE):
            raise RuntimeError('visible Deploy Ghost prompt was not recognized; no Square follows')
        remaining = deploy + 60 - now()
        (args.output / 'pre-Ghost-time-budget.json').write_text(json.dumps(dict(
            deployed_at=deploy, observed_at=now(), original_deadline=deploy + 60,
            remaining_seconds=remaining, minimum_remaining=15,
            limit='Original ordinary Deploy deadline only; no extension or injected acknowledgement.'
        ), indent=2) + '\n')
        if remaining < 15:
            raise RuntimeError('fewer than15s remain for ordinary Ghost; no Square or field request')
        call('ordinary-Ghost', DOCKER + ['python3', CONTROL, 'pad', 'press', 'square', '--duration', '2'])
        call('ordinary-defense-qualification', DOCKER + ['python3', '/run/evidence/tools/qualify_moon_ordinary_defense001.py',
            '--qualification', GUEST + '/held001/qualification.json',
            '--binding', GUEST + '/held001/binding.json',
            '--held-baseline', GUEST + '/held001/held-native.json',
            '--recording', GUEST + '/recording001.json', '--filter-context', GUEST + '/held001/filter-context.json',
            '--character', hex(args.character), '--session', args.session,
            '--binary-sha', BINARY, '--output', GUEST + '/baseline001'], timeout=55)
        (args.output / 'completed.json').write_text(json.dumps(dict(deploy=deploy,
            finished=now(), limit='Await original video, wire and native review.'), indent=2) + '\n')
    except BaseException as error:
        (args.output / 'failure.json').write_text(json.dumps(dict(phase=phase, time=now(),
            error=repr(error), limit='No automatic retry or uncertain restoration.'), indent=2) + '\n')
        raise


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--character', type=lambda value: int(value, 0), required=True)
    parser.add_argument('--pid', type=int, required=True)
    parser.add_argument('--start-ticks', type=int, required=True)
    parser.add_argument('--instance', required=True)
    parser.add_argument('--session', required=True)
    parser.add_argument('--output', type=Path, required=True)
    execute(parser.parse_args())
