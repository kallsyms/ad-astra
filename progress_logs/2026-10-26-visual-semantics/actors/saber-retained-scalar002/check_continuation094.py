import copy,hashlib,importlib.util,json,sys
from pathlib import Path
root=Path('/home/nickgregory/d1-visual-semantics-20261026/actors/saber-scalar004');sys.path.insert(0,str(root/'local-tools'))
import continue_scalar094 as c
proof=json.loads((root/'evidence/setup001/scalar-proof043.json').read_text());p=root/'evidence/scalar-live044'
def read(suffix):return json.loads(next(p.glob('*'+suffix+'.json')).read_text())
base=[proof,json.loads((p/'result.json').read_text()),read('capture.request'),read('control.request'),read('capture.receipt'),read('control.receipt'),c.caller.json_lines(root/'probe/receipts-saber002.jsonl')]
c.validate_chain(*base);checks=['actual stored chain accepts normalized zero-valued Go request companions']
for index,field,value in [(0,'binary_sha256','wrong'),(0,'session_id','another'),(1,'sampler_closed',False),(1,'treatment_whole_write',True),(1,'uncertain_write',True),(2,'baseline_id','other'),(3,'deadline_unix_milli',0),(4,'status','written'),(5,'status','observed'),(5,'request_sha256','wrong')]:
 changed=copy.deepcopy(base);changed[index][field]=value
 try:c.validate_chain(*changed)
 except (ValueError,KeyError):checks.append(f'refused changed input{index}/{field}')
 else:raise AssertionError((index,field))
x=copy.deepcopy(base);x[5]['result']['committed']['Route']['Unknown00']=2
try:c.validate_chain(*x)
except ValueError:checks.append('refused changed committed route marker')
else:raise AssertionError('marker')
x=copy.deepcopy(base);x[6].append(dict(case_id=x[2]['case_id'].removesuffix('capture')+'one',status='planned'))
try:c.validate_chain(*x)
except ValueError:checks.append('refused any prior treatment including planned')
else:raise AssertionError('used identity')
print(json.dumps(dict(status='PASS',checks=checks,script_sha256=hashlib.sha256(Path(c.__file__).read_bytes()).hexdigest()),indent=2))
