"""Close only the exact three containers frozen for a Monitor046 trial.

Called immediately on a required setup refusal. No source research or new
field attempt intervenes. Every close command has a short timeout; the result
records actual deadline compliance rather than assuming shutdown succeeded.
"""
from concurrent.futures import ThreadPoolExecutor
import json
import re
import subprocess
import threading
import time


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def close_owned(runtime, first_refusal, invoke=subprocess.run, clock=time.monotonic):
    clients = runtime['clients']
    require(set(clients)=={'leader','follower'}, 'exact two owned client roles required')
    ids = [clients[who]['cid'] for who in ('leader','follower')]+[runtime['server']['cid']]
    require(len(set(ids))==3 and all(re.fullmatch(r'[0-9a-f]{64}',key) for key in ids),
            'three distinct full owned CIDs required')
    target_deadline = first_refusal+30
    # Even an incorrectly late caller still attempts owned cleanup and reports
    # the missed deadline. It never labels that late closure a timely pass.
    deadline = min(target_deadline,clock()+25) if clock()<target_deadline else clock()+10
    records=[]
    lock=threading.Lock()

    def call(label, command, maximum):
        began=clock()
        remaining=deadline-began
        if remaining<=0:
            raise TimeoutError('owned shutdown budget expired: '+label)
        try:
            result=invoke(command,capture_output=True,text=True,timeout=min(maximum,remaining))
            row=dict(label=label,command=command,began=began,ended=clock(),
                     exit_code=result.returncode,stdout=result.stdout,stderr=result.stderr)
        except subprocess.TimeoutExpired as error:
            row=dict(label=label,command=command,began=began,ended=clock(),
                     exit_code=124,error=repr(error))
            result=None
        with lock:
            records.append(row)
        return result

    inspected=call('initial-owned-inspect',['docker','inspect',*ids],2)
    require(inspected is not None and inspected.returncode==0, 'owned CID inspection refused')
    actual=json.loads(inspected.stdout)
    # A renamed or replaced container cannot inherit this cleanup authority.
    require(len(actual)==3 and {x['Id'] for x in actual}==set(ids), 'full owned CID differs')

    def client_close(who):
        cid=clients[who]['cid']
        exec_prefix=['docker','exec',cid]
        call(who+'-padclear',exec_prefix+['python3','/run/tools/rpcs3ctl.py','pad','clear','--all'],1)
        call(who+'-owned-X-keyup',exec_prefix+['env','DISPLAY=:99','xdotool','keyup',
             '--clearmodifiers','Up','Down','Left','Right','Return','Escape','space',
             'w','a','s','d','q','e','z','x','c','v','f','Shift_L','Control_L','Alt_L'],1)
        call(who+'-standard-stop',exec_prefix+['python3','/run/tools/rpcs3ctl.py','stop'],2)
        status=call(who+'-native-status',exec_prefix+['python3','/run/tools/rpcs3ctl.py','status'],1)
        clean_native=False
        if status is not None and status.returncode==0:
            try:
                value=json.loads(status.stdout)
                clean_native=value.get('processes')==[] and value.get('tracked_pid') is None
            except (TypeError,ValueError):
                pass
        # This exact owned container is also closed if native/PINE cleanup
        # refused. Such a fallback is recorded, never called standard success.
        call(who+'-owned-container-stop',['docker','stop','-t','1',cid],3)
        return dict(role=who,standard_native_status_pass=clean_native)

    with ThreadPoolExecutor(max_workers=2) as pool:
        futures=[pool.submit(client_close,who) for who in ('leader','follower')]
        native=[future.result() for future in futures]
    call('owned-server-stop',['docker','stop','-t','2',runtime['server']['cid']],4)
    final=call('final-owned-inspect',['docker','inspect',*ids],2)
    require(final is not None and final.returncode==0, 'closed CID inspection refused')
    states=json.loads(final.stdout)
    require({x['Id'] for x in states}==set(ids), 'final full CID set differs')
    closed=all(x['State']['Pid']==0 and not x['State']['Running'] for x in states)
    elapsed=clock()-first_refusal
    return dict(closed=closed,closed_within30s=closed and elapsed<=30,
                elapsed_since_first_refusal=elapsed,native=native,commands=records,
                final=[dict(cid=x['Id'],state=x['State']) for x in states],
                limit='Only frozen owned CIDs. No field retry, gameplay write, or inferred native pass.')
