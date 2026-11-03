#!/usr/bin/env python3
"""One bounded12-control quantitative block on the existing car-b door.

No input or memory writes. An uncertain publication stops the sequence. The
supervising owned trial must close if a guarded return cannot be established.
"""
import argparse
import copy
import fcntl
import hashlib
import importlib
import json
from pathlib import Path
import subprocess
import sys
import time

from bounded_recording009 import BoundedRecording
from call_support009 import UncertainWrite, exchange, json_lines, written_frame
from decode_record009 import RecordDecoder

sys.path.insert(0, str(Path(__file__).resolve().parent.parent))
from matrix109 import prepare

EMPTY_PHYSICS = 'error: expected one live player physics body, found component targets: {}'


class InitialCameraSettling(RuntimeError):
    """Exact guarded read reached the known following-camera refusal; no result."""


def settle_initial(source_guard, actor_read, expected_owner, clock=time.monotonic, sleep=time.sleep):
    """At most3s read-only settling. Only the exact known empty-body refusal retries."""
    deadline=clock()+3
    attempts=[]
    while clock()<deadline:
        try:
            source_guard()
        except InitialCameraSettling:
            sleep(.1)
            continue
        if clock()>=deadline: break
        read=actor_read()
        attempts.append(read)
        if read['returncode']==1 and read['stderr'].strip()==EMPTY_PHYSICS:
            sleep(.1)
            continue
        if read['returncode']!=0: raise RuntimeError('initial actor read refused: '+read['stderr'])
        actor=json.loads(read['stdout'])
        if (actor.get('physics',{}).get('owner')!=expected_owner
                or actor.get('camera',{}).get('camera_mode')!=4
                or actor.get('uuid')!='PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'):
            raise RuntimeError('initial physics owner/camera differs')
        source_guard()
        if clock()>=deadline: break
        return dict(status='qualified_initial_physics',attempts=attempts,actor=actor)
    raise RuntimeError('initial physics still settling; no publication, retain healthy client')


def fields0():
    return dict(zip(('field'+str(i) for i in range(9)), (1,0,1,1,0,0,1,0,1)))


def baseline(sample):
    channels = sample['physical']['channels']
    applied = [{key: row[key] for key in ('revision','immediate_revision','current','target')} for row in channels]
    return prepare(fields0(), applied)


def matches(sample, expected, settled):
    for actual, wanted in zip(sample['physical']['channels'], expected):
        if any(actual[key] != wanted[key] for key in ('revision','immediate_revision','target')):
            return False
        if settled and abs(actual['current'] - wanted['current']) > 1e-5:
            return False
    return True


def outer(tree):
    tree = copy.deepcopy(tree)
    found = []
    def visit(value):
        if isinstance(value, dict):
            if value.get('handle') == '8080279a':
                found.append(value)
            for child in value.values(): visit(child)
        elif isinstance(value, list):
            for child in value: visit(child)
    visit(tree)
    if len(found) != 1: raise RuntimeError('one native typed Fields subtree required')
    found[0]['fields'] = []
    return tree


def perform(plan, publish, observe, start, deadline, clock=time.monotonic):
    """Small sequence body; all real writer/reader operations remain injected."""
    result, held_outer = [], None
    for step, phase in enumerate(plan['phases'], 1):
        if clock() >= deadline: raise RuntimeError('absolute block expired before publication')
        receipt, frame, decoded = publish(step, phase)
        wanted = [dict(revision=phase['fields']['field'+str(i)],
                       immediate_revision=phase['fields']['field'+str(i+1)],
                       target=phase['fields']['field'+str(i+2)]) for i in (0,3,6)]
        if decoded['channels'] != wanted: raise RuntimeError('original full F4 fields differ')
        held = outer(decoded['authority'])
        if held_outer is not None and held != held_outer: raise RuntimeError('native outer authority changed')
        held_outer = held
        samples = observe(phase, frame['frame_ts'], deadline)
        if not samples or not all(row['read_start_unix'] >= frame['frame_ts'] for row in samples):
            raise RuntimeError('native observation precedes actual whole-written packet')
        applied = [row for row in samples if matches(row, phase['expected_applied'], False)]
        if not applied or not matches(applied[-1], phase['expected_applied'], True):
            raise RuntimeError('applied counters/current failed to settle')
        channel = phase['channel']
        currents = [row['physical']['channels'][channel]['current'] for row in applied]
        if phase['requires_intermediate_sample'] and not any(0 < value < 1 for value in currents):
            raise RuntimeError('normal intermediate absent; immediate comparison prohibited')
        if phase['expected_first_applied_current'] is not None:
            if abs(currents[0] - phase['expected_first_applied_current']) > 1e-5:
                raise RuntimeError('first qualified applied sample is not expected endpoint')
        if samples[-1]['native_ticks'][-1] == samples[0]['native_ticks'][0]:
            raise RuntimeError('native ticks did not advance')
        result.append(dict(step=step,phase=phase,receipt=receipt,frame=frame,decoded=decoded,
                           currents=currents,first=applied[0],last=applied[-1]))
    return dict(status='qualified_native_quantitative_block',phases=result,
                seconds=clock()-start,pixel_verification=False,
                limit='Target/current restored; applied positive counters intentionally remain advanced.')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--root',type=Path,required=True)
    parser.add_argument('--proof',type=Path,required=True)
    parser.add_argument('--tools',type=Path,required=True)
    parser.add_argument('--controller-lock',type=Path,required=True)
    parser.add_argument('--run-id',required=True)
    args = parser.parse_args()
    if not args.run_id.replace('-','').isalnum() or not 1 <= len(args.run_id) <= 24:
        raise RuntimeError('simple unique run ID required')
    proof = json.loads(args.proof.read_text())
    if (not 0 <= time.time()-proof['observed_unix'] <= 10
            or not all(proof[k] for k in ('digital_advanced','analog_advanced','combined_advanced','displacement_verified','original_traffic_fresh'))
            or proof['controller_lock'] != str(args.controller_lock)):
        raise RuntimeError('fresh qualified safe-floor input and original traffic prerequisite required')
    sys.path.insert(0,str(args.tools.resolve(strict=True)))
    importlib.import_module('analyze_story_sensors')
    decoder = RecordDecoder(proof['native_elf'])
    output = args.root/'evidence'/('channels-'+args.run_id)
    output.mkdir(exist_ok=False)
    result = dict(status='refused_before_sequence',writes_possible=False)
    process = None
    guest_output = '/run/evidence/'+output.name
    guest_samples = guest_output+'/samples.jsonl'
    samples = output/'samples.jsonl'
    env = json.loads(Path(proof['environment_file']).read_text())
    env['PYTHONPATH']='/run/tools:/run/local-tools'
    guest = ['docker','exec']
    for key,value in sorted(env.items()): guest += ['-e',key+'='+value]
    guest += [proof['client_container']]
    base = dict(scope='activity',domain='object',catalog='cayde-stash',registry=0x9d6d5f70,
                family=4,sensor_name='specops_ball_elevator_b.o_door_top',expected_session_id=proof['session_id'],
                baseline_id='ACTORS-F4-CHANNELS-'+args.run_id+'-original')
    recording = BoundedRecording(guest,output,guest_output)
    fixed = None
    start = time.monotonic()
    deadline = start+90
    def fresh():
        recording.check()
        if process is None or process.poll() is not None: raise RuntimeError('owned observer stopped')
        rows = [row for row in json_lines(samples) if row.get('status')=='sample']
        if not rows or not 0 <= time.time()-rows[-1]['read_end_unix'] <= 2: raise RuntimeError('native observation stale')
        row=rows[-1]
        value=(row['physical']['handle'],row['physical']['owner'],row['physical']['callbacks'],row['physical']['external_device_handle'])
        if fixed is not None and value != fixed: raise RuntimeError('source/owner/callback binding changed')
        if time.monotonic() >= deadline: raise RuntimeError('absolute block expired')
        return row
    def request(action,label,values=None):
        fresh()
        original=[row for row in json_lines(Path(proof['trace_path'])) if row.get('kind')=='bap_frame'
                  and row.get('direction')=='client_to_server' and row.get('conn_index')==proof['activity_connection']]
        if not original or not 0<=time.time()-original[-1]['frame_ts']<10:
            raise RuntimeError('original activity-connection client frames stale')
        result.setdefault('traffic_brackets',[]).append(dict(frame_order=original[-1]['frame_order'],frame_ts=original[-1]['frame_ts'],id=original[-1]['id']))
        body=dict(base,case_id='ACTORS-F4-CHANNELS-'+args.run_id+'-'+label,action=action,
                  deadline_unix_milli=int((time.time()+min(5,deadline-time.monotonic()))*1000))
        if values is not None: body.update(field='/arguments/0/fields',value=values)
        receipt=exchange(args.root,proof,body,output)
        return receipt
    def publish(step,phase):
        result['writes_possible']=True
        receipt=request('restore' if step==12 else 'publish',str(step),None if step==12 else phase['fields'])
        frame=written_frame(proof,receipt)
        return receipt,frame,decoder.decode(frame['record'])
    def observe(phase,after,absolute):
        first=time.monotonic();end=min(first+5,absolute);rows=[];seen=set()
        while time.monotonic()<end:
            row=fresh()
            if row['read_start_unix']>=after and row['read_end_unix'] not in seen:
                rows.append(row);seen.add(row['read_end_unix'])
            if time.monotonic()-first>=.3 and rows and matches(rows[-1],phase['expected_applied'],True): return rows
            time.sleep(.025)
        return rows
    with args.controller_lock.open('a') as lock, (output/'sampler.stdout').open('xb') as stdout, (output/'sampler.stderr').open('xb') as stderr:
        try:
            fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
            initial_reads=[0]
            initial_deadline=time.monotonic()+3
            def initial_timeout():
                left=initial_deadline-time.monotonic()
                if left<=0: raise RuntimeError('initial read-only settle deadline expired')
                return min(4,left)
            def source_guard():
                initial_reads[0]+=1
                target=guest_output+'/initial-source-'+str(initial_reads[0])+'.json'
                read=subprocess.run(guest+['python3','/run/local-tools/read_channels110.py','once',
                    '--pid',str(proof['pid']),'--start-ticks',str(proof['start_ticks']),'--guardian',str(proof['guardian']),
                    '--binding',proof['container_binding'],'--output',target],capture_output=True,text=True,timeout=initial_timeout())
                if read.returncode:
                    if read.stderr.strip().splitlines()[-1:] == ['rpcs3_assist_probe.AssistSuspended: following camera; writes suspended']:
                        raise InitialCameraSettling('full qualification withheld until first-person camera settles')
                    raise RuntimeError('initial full source/owner guard refused: '+read.stderr)
            actor_reads=[0]
            def actor_read():
                actor_reads[0]+=1
                command=guest+['python3','/run/tools/rpcs3ctl.py','memory','actor','--address','auto','--physics-component','auto']
                read=subprocess.run(command,capture_output=True,text=True,timeout=initial_timeout())
                row=dict(returncode=read.returncode,stdout=read.stdout,stderr=read.stderr,argv=command)
                with (output/('initial-actor-'+str(actor_reads[0])+'.json')).open('x') as stream: json.dump(row,stream,indent=2)
                return row
            result['initial_physics']=settle_initial(source_guard,actor_read,proof['guardian'])
            recording.start()
            process=subprocess.Popen(guest+['python3','/run/local-tools/read_channels110.py','sample',
                '--pid',str(proof['pid']),'--start-ticks',str(proof['start_ticks']),'--guardian',str(proof['guardian']),
                '--binding',proof['container_binding'],'--output',guest_samples,'--seconds','90'],stdout=stdout,stderr=stderr)
            end=time.monotonic()+4
            while not samples.exists() and process.poll() is None and time.monotonic()<end: time.sleep(.025)
            row=fresh()
            fixed=(row['physical']['handle'],row['physical']['owner'],row['physical']['callbacks'],row['physical']['external_device_handle'])
            plan=baseline(row)
            result['capture']=request('capture','capture')
            result.update(perform(plan,publish,observe,start,deadline))
        except BaseException as error:
            status='stopped_no_retry_close_owned_trial' if result['writes_possible'] else 'read_only_prerequisite_refused_no_publication'
            result.update(status=status,error=repr(error),uncertain=isinstance(error,UncertainWrite))
        finally:
            # This does not clear another controller or claim client closure.
            if process is not None:
                samples.with_suffix('.stop').touch()
                try: process.wait(timeout=4)
                except subprocess.TimeoutExpired:
                    result['sampler_cleanup_error']='owned sampler did not acknowledge stop; supervisor must close owned CID'
            try: recording.finish();result['recorder_closed']=True
            except BaseException as error: result['recorder_cleanup_error']=repr(error)
            result['live_client_stopped']=False
            (output/'result110.json').write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps(dict(status=result['status'],output=str(output))))
    return 0 if result['status']=='qualified_native_quantitative_block' else 1


if __name__=='__main__':
    raise SystemExit(main())
