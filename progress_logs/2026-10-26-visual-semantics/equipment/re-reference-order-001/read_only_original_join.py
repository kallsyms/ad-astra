from pathlib import Path
import hashlib,json,sys
root=Path('/home/nickgregory/d1-visual-semantics-20261026/equipment')
case=root/'evidence/cases/eq-vault-roundtrip-001'
trace=case/'decrypted_bap.frozen.jsonl'
expected='bc4fb2f0aae7cf12e20f3dfd214dc07e72458d26cdc68c9dbcf1b5540ddd8b1c'
assert hashlib.sha256(trace.read_bytes()).hexdigest()==expected
sys.path[:0]=[str(root.parent/'shared/tools'),str(root/'evidence/cases/eq-native-dye-channel-roster-001/audit-tools')]
from inspect_equip_trace import Reader,children
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
Reader.u=Reader.uint
elf=Path('/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf')
assert hashlib.sha256(elf.read_bytes()).hexdigest()=='81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c'
native=NativeSchemaReader(ElfImageClient(elf,0x10000))
records=[]; requests={}
for frame in map(json.loads,trace.read_text().splitlines()):
    order=frame.get('frame_order',-1)
    if frame.get('conn_index')!=11 or order>9625:
        continue
    if order in (9443,9446,9622,9625):
        requests[str(order)]={k:frame[k] for k in ('frame_order','direction','id','context','payload_hex')}
    if frame.get('id')!=123 or frame.get('direction')!='server_to_client':
        continue
    for parent,parent_key,sequence,flags,token,key,body in children(bytes.fromhex(frame['payload_hex'])):
        if token!=0xeb4b8439 or key!=0x200000000ef35ec8:
            continue
        fields=native.read(Reader(body),0x80801714)
        if not fields[3]['present']:
            continue
        reference=fields[3]['value']
        rec={'frame_order':order,'body_bytes':len(body),'body_sha256':hashlib.sha256(body).hexdigest(),
             'parent_type':parent,'parent_key':f'{parent_key:016x}','sequence':sequence,
             'fields_present':[i for i,x in enumerate(fields) if x['present']]}
        if reference[0]['present']:
            rec['next_item_order']=reference[0]['value']-0x80000000
        if reference[1]['present']:
            rec['entries']={}
            for slot in (63,93):
                values=reference[1]['value'][slot][0]['value']
                rec['entries'][str(slot)]={'raw_kind':values[0]['value'],'key':f"{values[1]['value']:016x}",
                    'count':values[2]['value']-0x80000000,'item_order':values[3]['value']-0x80000000,
                    'meta2':values[4]['value']-0x80000000}
        records.append(rec)
state={}; joins=[]
for label,request,response,slot,key in [('primary_take',9443,9446,93,'60000019d4579372'),('chest_take',9622,9625,63,'60000019d42416a6')]:
    before={}; writes=[]
    for rec in records:
        if rec['frame_order']<request:
            if 'next_item_order' in rec:
                before['next_item_order']=rec['next_item_order'];before['header_frame']=rec['frame_order']
            if 'entries' in rec:
                before['entries']=rec['entries'];before['entries_frame']=rec['frame_order']
        elif rec['frame_order']<response:
            writes.append(rec)
    assert len(writes)==1,(label,writes)
    after=writes[0]
    entry=after['entries'][str(slot)]
    assert entry['key']==key
    assert before['entries'][str(slot)]['key']=='0000000000000000'
    assert entry['item_order']==before['next_item_order']
    assert after['next_item_order']==before['next_item_order']+1
    joins.append({'name':label,'request':requests[str(request)],'response':requests[str(response)],'before':before,'publication':after,
                  'same_prior_header_assigned_to_returned_reference':True,'header_incremented_once':True})
out={'scope':'Read-only original Vault request/publication join. Numerical allocator association, not an independent header-only causal visual effect.',
     'trace':{'path':str(trace),'sha256':expected,'bytes':trace.stat().st_size},'elf_sha256':hashlib.sha256(elf.read_bytes()).hexdigest(),
     'native_schema':'80801714 (direct wrapper 80801743)','canonical_case_id':'equipment::sym_3ec6b26e7cffdd22e0ce76ac',
     'source_ids':['sym_3ec6b26e7cffdd22e0ce76ac'],'joins':joins,
     'db_snapshots':{},'limits':['Header is not capacity or membership count.','Membership, references and header co-change under actual native Take. No independent controlled header input or counter-derived drawer comparison occurs.','No new transaction, runtime, grant, purchase or DB mutation. Existing original screenshots qualify returned item membership only.']}
for name in ('primary','chest'):
    rows=[]
    for phase in ('A','B','A2'):
        path=case/f'{name}-{phase}.json';x=json.loads(path.read_text())
        rows.append({'phase':phase,'path':str(path),'sha256':hashlib.sha256(path.read_bytes()).hexdigest(),
                     'character_inventory_state':x['state']['character_inventory_state'],
                     'target_references':[r for r in x['state']['selected_item_references'] if r['runtime_key_hex'] in ('60000019d4579372','60000019d42416a6')]})
    out['db_snapshots'][name]=rows
target=root/'evidence/cases/eq-next-item-order-association-001'
target.mkdir()
p=target/'original-vault-allocation-join.json'
p.write_text(json.dumps(out,indent=2)+'\n')
print(json.dumps({'path':str(p),'sha256':hashlib.sha256(p.read_bytes()).hexdigest(),'bytes':p.stat().st_size,
                  'joins':[{'name':x['name'],'before_header':x['before']['next_item_order'],'before_header_frame':x['before']['header_frame'],
                    'publication_frame':x['publication']['frame_order'],'after_header':x['publication']['next_item_order'],
                    'target_order':x['publication']['entries'][str(93 if x['name']=='primary_take' else 63)]['item_order']} for x in joins]},indent=2))
