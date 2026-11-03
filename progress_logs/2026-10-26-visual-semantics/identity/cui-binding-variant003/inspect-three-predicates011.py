"""One fixed original asset and three source-qualified integer predicates only."""
from pathlib import Path
import hashlib,json,struct,sys
sys.path.insert(0,'tools')
from inspect_cui_program import inspect_program
p=Path('.d1/runlogs/cui-binding-variant003/80aaa3ac_ref-80802dd5_type-10_subtype-00.bin')
b=p.read_bytes();assert len(b)==80740
assert hashlib.sha256(b).hexdigest()=='6b9ad61701f16a29e9c1fc4b584c14b8244b3bca67f9af82abac1f55c7c55f5d'
d=inspect_program(b)
assert d['widgets'][4]['class_uid']=='a4f986c0ca06ebb8'
assert 1+sum(c['count']for c in d['children'])+4==93
rows=[]
for index,destination,threshold in [(28,106,1),(30,107,2),(32,108,3)]:
 row=d['bindings'][index];offset=row['offset'];field=offset+28
 assert row['source_component']==93 and row['destination_component']==destination
 assert [(p['code'],p['argument'])for p in row['source_path']['pairs']]==[(0x610,0)]
 assert [(p['code'],p['argument'])for p in row['destination_path']['pairs']]==[(0x200,0)]
 assert b[offset+24:offset+28]==bytes.fromhex('02000000')
 relative=struct.unpack_from('>i',b,field)[0];operand=field+relative
 assert 0<=operand and operand+8<=len(b)
 payload=b[operand:operand+8]
 assert payload[:4]==bytes.fromhex('04000000')
 assert struct.unpack_from('>i',payload,4)[0]==threshold
 rows.append(dict(binding_index=index,record_offset=offset,record_hex=b[offset:offset+32].hex(),source_component=93,source_path=[[0x610,0]],destination_component=destination,destination_path=[[0x200,0]],variant_tag=2,relative_field_offset=field,signed_relative=relative,operand_offset=operand,operand_hex=payload.hex(),comparison_opcode=4,signed_threshold=threshold,predicate=f'signed32(Count) >= {threshold}'))
result=dict(asset_sha256=hashlib.sha256(b).hexdigest(),bytes=len(b),root_class_provenance='presentation/P10-objective-count006/80aaa3ac-extraction.r2.json advertises80802dd5; parser does not authenticate root class.',tool_sha256=hashlib.sha256(Path('tools/inspect_cui_program.py').read_bytes()).hexdigest(),rows=rows,derived_truth_table=[dict(signed_count=n,outputs=[n>=1,n>=2,n>=3])for n in [-2147483648,-1,0,1,2,3,4,2147483647]],limits=['Truth table is source-derived, not executed native/runtime output.','Only this asset/three bindings; no general expression or variant VM.','Destination0200 semantic name, resource/image content, visibility and actual loaded application remain presentation\u2019s separate joins.'])
out=Path('.d1/runlogs/cui-binding-variant003/three-predicates011.json');assert not out.exists();out.write_text(json.dumps(result,indent=2)+'\n');print(json.dumps(dict(rows=len(rows),sha256=hashlib.sha256(out.read_bytes()).hexdigest())))
