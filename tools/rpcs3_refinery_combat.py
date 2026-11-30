#!/usr/bin/env python3
"""Bounded measured Refinery sweep; no NPC or mission-state writes.

Run from the workstation with a current local decrypted trace and remote DB:
  python3 tools/rpcs3_refinery_combat.py --execute --host a3950x \
    --container CONTAINER --control /run/RUN/tools/rpcs3ctl.py \
    --db /run/RUN/server.sqlite --trace .d1/RUN/live.jsonl \
    --instance devils-lair-INSTANCE --pid PID --player-owner OWNER \
    --output-dir .d1/RUN/combat --duration 600

Composes rpcs3_mission_route.py, preserving its measured landing, camera,
physics and real-pad checks. Bounded health/super assistance must be enabled
separately by the owner. No refill or kill injection is implemented here.
Read-only same-owner observation races retry at most four times (50ms waits);
other errors stop with remote stderr preserved. Controller work never retries.
After one complete sweep without credited kills/stage progress, stop for visual
rifle/aim fallback. Squad hints may contain corpses; they never become landings
or an alive predicate. Success means reach_blast, never mission completion.
"""
import argparse
import copy
import gzip
import json
import math
from pathlib import Path
import signal
import subprocess
import sys
import time

SELECTOR = '08d0e0f7df0f1087ba8ba80f'
UUID = 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
STAGES = {'1a':1, '1b':1, '1c':1, '2a':2, '2b':2,
          '3a':3, '3b':3, '3c':3, '3d':3, '3e':3}
# Current script gate names, resolved to sensor keys through the local catalog.
# 3e deliberately gates only fallen03c; old support corpses are not its gate.
GATE_NAMES = {
    '1a': ('fallen01a', 'fallen01b'), '1b': ('fallen01c',),
    '1c': ('fallen01d', 'fallen01e'), '2a': ('fallen02b', 'fallen02c'),
    '2b': ('fallen02d', 'fallen02e'),
    '3a': ('hive01', 'hive02', 'fallen03a', 'fallen03b'),
    '3b': ('hive03', 'hive04'), '3c': ('fallen01d', 'fallen01e'),
    '3d': ('fallen02d', 'fallen02e'), '3e': ('fallen03c',),
}
SQUAD_KEY = '4c63792c'

# Executed only as a read-only inspection in the explicitly selected container.
READ_STATE = r'''
import json,sqlite3,sys,time
from contextlib import closing
from pathlib import Path
sys.path.insert(0,sys.argv[3])
from rpcs3_assist_probe import AssistReadRace, process_identity, camera_mode, player_snapshot
from rpcs3ctl import PineClient
from rpcs3_transition_state import verify_peer
pid,start=process_identity()
if pid!=int(sys.argv[4]):raise RuntimeError('owned PID changed')
verify_peer(28012,pid)
c=PineClient(28012)
uuid=c.query_string('uuid')
if uuid!='PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a':raise RuntimeError('executable changed')
baseline=None
last_revision=-1
for attempt in range(4):
 if process_identity()!=(pid,start):raise RuntimeError('process changed during read')
 verify_peer(28012,pid)
 if c.query_string('uuid')!=uuid:raise RuntimeError('executable changed')
 if c.status()['status']!='running':raise RuntimeError('emulator not running')
 mode=camera_mode(c)
 if mode not in (0,4):raise RuntimeError('playable camera ended')
 with closing(sqlite3.connect(Path(sys.argv[1]).absolute().as_uri()+'?mode=ro',uri=True,timeout=2)) as db:
  db.execute('PRAGMA query_only=ON')
  row=db.execute('SELECT revision,state_json FROM game_instances WHERE id=?',(sys.argv[2],)).fetchone()
  if row is None:raise RuntimeError('requested game instance missing')
  snapshot=json.loads(row[1])
 state=snapshot['state']
 identity=(snapshot['instance_id'],snapshot['activity'],snapshot['owner'],state.get('scene'),state.get('sceneEpoch'),(state.get('stats') or {}).get('deaths',0))
 if identity[:2]!=(sys.argv[2],'devils-lair') or state.get('interrupted'):raise RuntimeError('game lifetime changed during read')
 if baseline is None:baseline=identity
 if identity!=baseline or row[0]<last_revision:raise RuntimeError('game lifetime/revision changed during read')
 last_revision=row[0]
 owner=None
 try:
  if mode==4:_,owner=player_snapshot(c,int(sys.argv[5]))
 except AssistReadRace:
  if attempt==3:raise
  time.sleep(.05)
  continue
 if process_identity()!=(pid,start):raise RuntimeError('process changed during read')
 verify_peer(28012,pid)
 if c.query_string('uuid')!=uuid:raise RuntimeError('executable changed')
 print(json.dumps(dict(snapshot=snapshot,pid=pid,start=start,uuid=uuid,owner=owner,camera=mode,revision=row[0],read_attempts=attempt+1)))
 break
'''

# No controller calls or guest writes. Identity is checked on both sides of
# the potentially moving squad list, followed by a fresh DB/connection check
# on the workstation before any measured hop can start.
READ_HINTS = r'''
import json,sys,time
sys.path.insert(0,sys.argv[1])
from rpcs3_assist_probe import process_identity, camera_mode, player_snapshot
from rpcs3ctl import PineClient
from rpcs3_transition_state import verify_peer
from rpcs3_sensor_catalog import catalog
from rpcs3_squad_targets import read_squad
expected=json.loads(sys.argv[2]);indices=json.loads(sys.argv[3])
c=PineClient(28012)
def verify():
 if process_identity()!=(expected['pid'],expected['start']):raise RuntimeError('hint process changed')
 verify_peer(28012,expected['pid'])
 if c.query_string('uuid')!=expected['uuid'] or c.status()['status']!='running':raise RuntimeError('hint executable/status changed')
 if camera_mode(c)!=4:raise RuntimeError('hint requires first-person camera')
 _,owner=player_snapshot(c,expected['owner'])
 if owner!=expected['owner']:raise RuntimeError('hint player lifetime changed')
verify()
snapshot=catalog(c)
samples=[];unavailable=[]
for index in indices:
 matches=[e for e in snapshot['sensors'] if e['key']=='4c63792c' and e['variant']==1 and e['index']==index]
 if len(matches)!=1:
  unavailable.append(dict(index=index,reason='expected exactly one loaded squad'))
  continue
 try:samples.append(read_squad(c,matches[0]))
 except RuntimeError as exc:unavailable.append(dict(index=index,reason=str(exc)))
verify()
if c.read('read16',0x01a1dec0)!=snapshot['activity_registry']:raise RuntimeError('hint activity registry changed')
print(json.dumps(dict(**expected,squads=samples,unavailable=unavailable)))
'''


class Stop(RuntimeError):
    pass


def squad_bindings(catalog):
    scenes = [s for s in catalog['scenario']['scenes']
              if s['state_hash'] == 'aa58dac2' and s['map_bubble'] == 19]
    if len(scenes) != 1:
        raise Stop('expected exactly one authored Refinery scene')
    result = {}
    for suffix in {n for names in GATE_NAMES.values() for n in names}:
        name = 'sq_objective_' + suffix
        matches = [s for s in scenes[0]['sensors'] if s['name'] == name]
        if (len(matches) != 1 or matches[0]['key'] != SQUAD_KEY
                or matches[0]['variant'] != 1
                or matches[0]['sense_schema'] != '80800357'
                or matches[0]['auth_schema'] != '8080071e'):
            raise Stop('unsupported authored gate squad: ' + name)
        result[name] = matches[0]['index']
    if len(set(result.values())) != len(result):
        raise Stop('duplicate authored gate squad indices')
    return result


def gate_indices(state, bindings):
    names = GATE_NAMES.get(state.get('stage'), ())
    squads = state.get('squads') or {}
    return [bindings['sq_objective_' + name] for name in names
            if (squads.get('sq_objective_' + name) or {}).get('cleared') is not True]


def hint_positions(packet, sample, indices, elapsed):
    """Validate a fresh owned hint, without assigning life or landing status."""
    if not 0 <= elapsed <= 15 or sample['camera'] != 4:
        return []
    if any(packet.get(k) != sample[k] for k in ('pid', 'start', 'uuid', 'owner')):
        return []
    positions = []
    owners = set()
    rows = packet.get('squads', [])
    # Partial/missing lists are unresolved, not evidence of a cleared group.
    if sorted(r.get('index', -1) for r in rows) != sorted(indices):
        return []
    for row in rows:
        if row.get('key') != SQUAD_KEY or row.get('variant') != 1 or row.get('unresolved'):
            return []
        for target in row.get('targets', []):
            owner, p = target.get('owner'), target.get('position')
            if (type(owner) is not int or not 0 < owner < 0xffffffff
                    or not isinstance(p, list) or len(p) != 3
                    or any(type(v) not in (int, float) or not math.isfinite(v) or abs(v) >= 10000 for v in p)):
                return []
            if owner not in owners:
                positions.append(p)
                owners.add(owner)
    return positions


def rank_hops(hops, positions, tried=()):
    """Rank existing measured poses; 9m is a heuristic, not a super radius."""
    if not positions:
        return []
    ranked = []
    for index, hop in enumerate(hops):
        p = hop['position']
        distances = [math.sqrt((p[0]-q[0])**2 + (p[1]-q[1])**2 + 4*(p[2]-q[2])**2)
                     for q in positions]
        # Try each measured alternative before repeating a no-progress choice.
        score = (hop['id'] in tried, -sum(d <= 9 for d in distances),
                 sum(min(d, 40) for d in distances)/len(distances), min(distances), index)
        ranked.append((score, hop))
    return [hop for _, hop in sorted(ranked, key=lambda item: item[0])]


class Guard:
    def __init__(self, instance, pid, owner):
        self.instance, self.pid, self.owner = instance, pid, owner
        self.identity = self.baseline_deaths = self.game_owner = self.epoch = None
        self.revision = -1
        self.kills = 0
        self.stage_rank = -1

    def check(self, sample):
        s = sample['snapshot']; state = s['state']
        if s['instance_id'] != self.instance or s['activity'] != 'devils-lair':
            raise Stop('wrong game instance/activity')
        if sample['pid'] != self.pid or sample['uuid'] != UUID:
            raise Stop('emulator/executable changed')
        if (sample['camera'] not in (0, 4) or sample['owner'] not in (None, self.owner)
                or sample['camera'] == 4 and sample['owner'] != self.owner):
            raise Stop('player lifetime/camera changed')
        identity = (sample['pid'], sample['start'], sample['uuid'])
        stats = state.get('stats') or {}
        deaths = stats.get('deaths', 0)
        kills = stats.get('kills', 0)
        if not all(type(v) is int and v >= 0 for v in (kills, deaths, sample['revision'])):
            raise Stop('invalid persisted counters')
        if not isinstance(s.get('owner'), str) or not s['owner']:
            raise Stop('game owner missing')
        if self.identity is None:
            if sample['camera'] != 4 or sample['owner'] != self.owner:
                raise Stop('initial first-person owner proof required')
            self.identity, self.baseline_deaths = identity, deaths
            self.game_owner, self.epoch = s['owner'], state.get('sceneEpoch')
        if (identity != self.identity or s['owner'] != self.game_owner
                or state.get('sceneEpoch') != self.epoch or sample['revision'] < self.revision):
            raise Stop('process/game lifetime or revision changed')
        if deaths != self.baseline_deaths or state.get('interrupted'):
            raise Stop('death/interruption: manual recovery required')
        if kills < self.kills:
            raise Stop('kill counters moved backwards')
        self.kills = kills
        self.revision = sample['revision']
        if state.get('scene') != 'refinery':
            raise Stop('left Refinery')
        if state.get('phase') == 'reach_blast':
            return 'complete', kills
        stage = state.get('stage')
        if stage not in STAGES or state.get('phase') != f'refinery_wave_{STAGES[stage]}':
            raise Stop('unsupported phase: manual interaction required')
        rank = list(STAGES).index(stage)
        if rank < self.stage_rank:
            raise Stop('stage moved backwards')
        self.stage_rank = rank
        return stage, kills


def supervise(backend, hops, guard, duration=600, stall=120, hop_timeout=75,
              clock=time.monotonic, sleep=time.sleep, in_place_fallback=False,
              squad_hints=False):
    start = clock(); progress_at = start; previous = None; sweep = None
    step = 0; child = None; tried = set(); hint_point = None
    try:
        while True:
            now = clock()
            if now-start >= duration:
                raise Stop('duration limit')
            observation = backend.observe()
            point = guard.check(observation)
            if point[0] == 'complete':
                return dict(status='refinery_cleared', hops=step, mission_completion_verified=False)
            if point != previous:
                progress_at, previous = now, point
            if now-progress_at >= stall:
                raise Stop('progress stalled: visual aim fallback required')
            if step % len(hops) == 0:
                if sweep == point:
                    if in_place_fallback:
                        for _ in range(2):
                            observation = backend.observe()
                            current = guard.check(observation)
                            if current[0] == 'complete':
                                return dict(status='refinery_cleared', hops=step, mission_completion_verified=False)
                            if current != point:
                                break
                            if clock()-start >= duration or observation['camera'] != 4:
                                raise Stop('in-place fallback requires remaining time and first-person camera')
                            backend.cast()
                            sleep(min(3, max(0, start+duration-clock())))
                        else:
                            current = guard.check(backend.observe())
                        if current != point:
                            previous, progress_at = current, clock()
                            sweep = None
                            continue
                    raise Stop('sweep made no progress: visual aim fallback required')
                sweep = point
            hop = hops[step % len(hops)]
            if squad_hints:
                fresh, positions = backend.hints(observation)
                current = guard.check(fresh)
                if current != point:
                    continue  # Re-resolve the new stage, never act on old hints.
                if hint_point != point:
                    tried.clear()
                    hint_point = point
                if len(tried) == len(hops):
                    tried.clear()
                ranked = rank_hops(hops, positions, tried)
                if ranked:
                    hop = ranked[0]
                backend.journal(dict(status='hop_ranking', stage=point[0],
                    candidate_members=len(positions), alive_status_known=False,
                    ranked=[h['id'] for h in ranked], selected=hop['id']))
                tried.add(hop['id'])
            if clock()-start >= duration:
                raise Stop('duration limit before hop')
            if clock()-progress_at >= stall:
                raise Stop('progress stalled before hop')
            backend.journal(dict(status='hop_start', step=step, stage=point[0], kills=point[1], hop=hop['id']))
            child = backend.start(hop, step)
            deadline = min(start+duration, clock()+hop_timeout)
            while child.poll() is None:
                if clock() >= deadline:
                    raise Stop('hop/duration timeout')
                current = guard.check(backend.observe())
                if current[0] == 'complete':
                    stopping, child = child, None
                    backend.cancel(stopping)
                    return dict(status='refinery_cleared', hops=step, mission_completion_verified=False)
                if current != previous:
                    previous, progress_at = current, clock()
                if clock()-progress_at >= stall:
                    raise Stop('progress stalled during hop')
                sleep(.5)
            backend.finish(child, step)
            child = None
            step += 1
    finally:
        if child is not None:
            backend.cancel(child)  # Interrupt once; never repeat relocation/input.


def single_hop_route(route, hop):
    measured = copy.deepcopy(hop)
    measured.pop('prealign_view', None)
    measured['preserve_view'] = True
    actions = measured.get('actions', [])
    reload = dict(kind='press', control='square', x=0, y=0, seconds=.3)
    # V2 hit retail inactivity despite repeated super chords. Keep four actions:
    # normal reload, existing wait, one real super with brief forward movement,
    # existing wait. This is an inactivity trial, not a watchdog bypass/proof.
    if (len(actions) == 4 and [a.get('kind') for a in actions] == ['press', 'wait', 'press', 'wait']
            and actions[0].get('control') == actions[2].get('control') == 'super'):
        actions[0] = reload
    elif (len(actions) == 3 and actions[0].get('kind') == 'stick'
            and actions[0].get('control') == 'left' and actions[1].get('kind') == 'press'
            and actions[1].get('control') == 'super' and actions[2].get('kind') == 'wait'):
        # east-step already has a measured ordinary movement before its super.
        actions.insert(0, reload)
    else:
        raise Stop('unsupported measured combat template')
    # north-spawn's source holds .8s. New forward motion remains bounded to
    # the requested .3s, rather than extending it with that stationary hold.
    actions[2].update(x=0, y=-1, seconds=min(.3, actions[2]['seconds']))
    return dict(route, hops=[measured])


class Backend:
    def __init__(self, args, route, out):
        from rpcs3_visual_drive import Remote
        self.args, self.route, self.out = args, route, out
        self.remote = Remote(args.host, args.container, args.control, args.display)
        self.launch = self.connection = None
        self.log = out/'supervisor.jsonl'
        self.bindings = None
        if args.squad_hints:
            catalog_dir = Path(__file__).resolve().parents[1]/'v2/internal/bap/content'
            catalog_gz = catalog_dir/'devils-lair_sensor_catalog.json.gz'
            if catalog_gz.exists():
                with gzip.open(catalog_gz, 'rt', encoding='utf-8') as f:
                    self.bindings = squad_bindings(json.load(f))
            else:
                self.bindings = squad_bindings(json.loads((catalog_dir/'devils-lair_sensor_catalog.json').read_text()))

    def journal(self, row):
        with self.log.open('a') as f:
            f.write(json.dumps(dict(timestamp=time.time(), **row))+'\n')

    def observe(self):
        from rpcs3_mission_route import latest_selection, primary_activity_connection, analyze
        selection = latest_selection(self.args.trace)
        if selection[0] != SELECTOR or self.launch is not None and selection != self.launch:
            raise Stop('activity selection changed')
        self.launch = selection
        sessions = analyze(self.args.trace)['sessions']
        connection = primary_activity_connection(sessions, selection[1])
        if self.connection is not None and connection != self.connection:
            raise Stop('primary stream changed')
        self.connection = connection
        s = sessions[connection]
        if time.time()-s['last_client'] >= 15 or any(e['client'] and e['kind']==14 for e in s['events']):
            raise Stop('activity disconnected/trace stale')
        try:
            result = self.remote.command(['python3','-c',READ_STATE,self.args.db,self.args.instance,
                str(Path(self.args.control).parent),str(self.args.pid),str(self.args.player_owner)],capture_output=True)
        except subprocess.CalledProcessError as exc:
            stderr = exc.stderr or ''
            if isinstance(stderr, bytes):
                stderr = stderr.decode('utf-8', errors='replace')
            # Preserve the actual remote guard failure, not the huge embedded
            # python command. Never retry transport errors or controller work.
            self.journal(dict(status='observation_failed', returncode=exc.returncode, stderr=stderr))
            raise Stop(f'read-only observation failed (exit {exc.returncode}): {stderr.strip() or "no remote stderr"}') from exc
        sample=json.loads(result.stdout)
        self.journal(dict(status='observed', **sample))
        return sample

    def cast(self):
        self.journal(dict(status='in_place_super'))
        self.remote.action(dict(kind='press',control='super',seconds=.3,x=0,y=0))

    def hints(self, sample):
        indices = gate_indices(sample['snapshot']['state'], self.bindings)
        packet = {}; started = time.monotonic()
        if indices and sample['camera'] == 4:
            identity = {k: sample[k] for k in ('pid', 'start', 'uuid', 'owner')}
            try:
                result = self.remote.command(['python3', '-c', READ_HINTS,
                    str(Path(self.args.control).parent), json.dumps(identity), json.dumps(indices)],
                    capture_output=True, timeout=20)
                packet = json.loads(result.stdout)
                self.journal(dict(status='squad_hints', indices=indices, packet=packet))
            except (subprocess.CalledProcessError, subprocess.TimeoutExpired, json.JSONDecodeError) as exc:
                stderr = getattr(exc, 'stderr', '') or ''
                if isinstance(stderr, bytes):
                    stderr = stderr.decode('utf-8', errors='replace')
                self.journal(dict(status='hints_unavailable', reason=type(exc).__name__, stderr=stderr))
        # Always recheck connection, process, player and persisted state after
        # the read. Hint failure alone cannot authorize a hop on a new lifetime.
        fresh = self.observe()
        positions = hint_positions(packet, fresh, indices, time.monotonic()-started)
        if gate_indices(fresh['snapshot']['state'], self.bindings) != indices:
            positions = []
        return fresh, positions

    def start(self, hop, step):
        route = single_hop_route(self.route, hop)
        path = self.out/f'hop-{step:03d}.json'
        path.write_text(json.dumps(route,indent=2)+'\n')
        self.journal(dict(status='combat_actions_planned', step=step, hop=hop['id'],
                          actions=route['hops'][0]['actions']))
        command=[sys.executable,str(Path(__file__).with_name('rpcs3_mission_route.py')),
            'replay',str(path),'--host',self.args.host,'--container',self.args.container,
            '--control',self.args.control,'--display',self.args.display,
            '--trace',str(self.args.trace),'--output-dir',str(self.out/f'hop-{step:03d}')]
        return subprocess.Popen(command)

    def finish(self, child, step):
        summary=json.loads((self.out/f'hop-{step:03d}'/'summary.json').read_text())
        if child.returncode != 0 or summary.get('status') != 'route_passed':
            raise Stop('guarded hop failed; inspect its receipt, do not replay blindly')

    def cancel(self, child):
        if child.poll() is None:
            child.send_signal(signal.SIGINT)  # Existing route finally clears pad.
            try: child.wait(timeout=50)
            except subprocess.TimeoutExpired:
                child.kill(); child.wait()
                raise Stop('route cancellation timed out; owner must inspect remote inputs')


def main(argv=None):
    parser=argparse.ArgumentParser(description=__doc__,formatter_class=argparse.RawDescriptionHelpFormatter)
    for name in ('host','container','control','db','instance'):
        parser.add_argument('--'+name,required=True)
    parser.add_argument('--trace',type=Path,required=True)
    parser.add_argument('--output-dir',type=Path,required=True)
    parser.add_argument('--pid',type=int,required=True)
    parser.add_argument('--player-owner',type=lambda s:int(s,0),required=True)
    parser.add_argument('--display',default=':99')
    parser.add_argument('--duration',type=float,default=600)
    parser.add_argument('--stall',type=float,default=120)
    parser.add_argument('--hop-timeout',type=float,default=75)
    parser.add_argument('--in-place-fallback',action='store_true',help='try at most two real supers in place before no-progress fallback')
    parser.add_argument('--squad-hints',action='store_true',help='rank only measured hops using fresh read-only current gate squad positions; unresolved hints use the original sequence')
    parser.add_argument('--execute',action='store_true',help='authorize measured player hops and real controller combat')
    args=parser.parse_args(argv)
    if not args.execute:parser.error('--execute is required; no live actions performed')
    if not (0<args.duration<=600 and 1<=args.stall<=600 and 1<=args.hop_timeout<=120 and args.pid>0 and 0<args.player_owner<0xffffffff):
        parser.error('invalid duration/identity bounds')
    from rpcs3_mission_route import validate_route
    root=Path(__file__).parent/'input_examples'/'routes'
    route=json.loads((root/'devils_lair_refinery_combat.json').read_text())
    supplemental=json.loads((root/'devils_lair_refinery_supplemental.json').read_text())
    for r in (route,supplemental):
        validate_route(r)
        if r['selector_hex']!=SELECTOR or r['game_uuid']!=UUID:raise Stop('route provenance mismatch')
    hops=route['hops']+supplemental['hops']
    if any(h['from_bubble']!=152 or h['to_bubble']!=152 for h in hops):raise Stop('route leaves Refinery')
    args.output_dir.mkdir(parents=True,exist_ok=False)
    backend=Backend(args,route,args.output_dir)
    try:
        result=supervise(backend,hops,Guard(args.instance,args.pid,args.player_owner),args.duration,args.stall,args.hop_timeout,in_place_fallback=args.in_place_fallback,squad_hints=args.squad_hints)
    except (Exception,KeyboardInterrupt) as exc:
        result=dict(status='stopped',reason=str(exc),mission_completion_verified=False)
    backend.journal(result)
    (args.output_dir/'summary.json').write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps(result))
    return 0 if result['status']=='refinery_cleared' else 1


if __name__=='__main__':raise SystemExit(main())
