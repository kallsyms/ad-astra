"""Small structural audit of this live trace; no captured expected responses."""
import hashlib,json
from collections import defaultdict
from pathlib import Path
p=Path(__file__).parent
trace=p/'trace.jsonl'
connections={}; n=-1; grants=[]; events=[]; owned={}; identities=[]; keepalives=defaultdict(list)
allocated=0
for line in trace.read_text().splitlines():
    try: r=json.loads(line)
    except json.JSONDecodeError: continue
    if r.get('kind')=='bap_connection':
        n+=1;connections[n]={k:r[k] for k in ('client','server')};continue
    if r.get('kind')!='bap_frame':continue
    c=r['conn_index']; tag=r['id']; direction=r['direction']; payload=bytes.fromhex(r['payload_hex'])
    base={'frame':r['frame_order'],'time':r['frame_ts'],'connection':c}
    if tag==8 and direction=='client_to_server' or tag==9 and direction=='server_to_client':
        header=21 if tag==8 else 17
        assert len(payload)>=header
        kind=int.from_bytes(payload[9:13],'big');body=payload[header:]
        assert len(body)==int.from_bytes(payload[13:17],'big')
        if tag==8 and kind==3:
            identities.append(base|{'identity_sha256':hashlib.sha256(payload[33:41]).hexdigest(),'client_ip':connections[c]['client'].rsplit(':',1)[0]})
        if tag==8 and kind==0x0f:keepalives[c].append(r['frame_ts'])
        if tag==9 and kind==0:
            assert len(body)==1536
            mask=int.from_bytes(body,'big')
            assert not mask&allocated,'overlapping new grant'
            allocated|=mask;grants.append(base|{'entities':mask.bit_count()})
        if tag==8 and kind==0x1f:
            assert len(body)==1540
            owned[c]=int.from_bytes(body[4:],'big')
            events.append(base|{'tag':'C1f','query':int.from_bytes(body[:4],'big')^0x80000000,'owned':owned[c].bit_count()})
        if tag==9 and kind==0x17:
            assert len(body)==1538
            mask=int.from_bytes(body[1:1537],'big')
            assert c in owned,'claim without prior survivor report'
            assert not mask&owned[c],'claim overlaps survivor'
            events.append(base|{'tag':'S17','epoch':body[0],'claimed':mask.bit_count(),'disjoint_from_survivor':True})
        if tag==9 and kind in (0x2a,0x18,0x0d,4):
            event=base|{'tag':f'S{kind:02x}','body_bytes':len(body)}
            if kind==0x2a:event['epoch']=body[0]
            if kind==0x18:event['epoch']=(int.from_bytes(body[:2],'big')>>5)&255
            events.append(event)
by_ip=defaultdict(set)
for row in identities:by_ip[row['client_ip']].add(row['identity_sha256'])
assert len(by_ip)==2
assert not set.intersection(*by_ip.values())
out={'trace_sha256':hashlib.sha256(trace.read_bytes()).hexdigest(),'connections':connections,'identities':identities,'distinct_network_identities':True,'grants':grants,'all_grants_pairwise_disjoint':True,'recovery_events':events,'keepalives':{str(k):{'count':len(v),'first':min(v),'last':max(v)} for k,v in keepalives.items()},'scope':'Wire structural checks; actual loaded state and named avatar rendering established separately by native screenshots. No equality to historical counters.'}
(p/'trace-audit.json').write_text(json.dumps(out,indent=2)+'\n')
print(json.dumps({'connections':len(connections),'grants':len(grants),'recovery_events':len(events),'keepalives':out['keepalives']}))
