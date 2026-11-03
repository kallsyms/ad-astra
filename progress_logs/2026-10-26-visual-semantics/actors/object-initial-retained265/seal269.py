"""Propose only exact authority Generation/Enabled retained observational roles."""
from pathlib import Path
import hashlib
import json

HERE=Path(__file__).resolve().parent
REPO=HERE.parents[3]
TOP=REPO/'progress_logs/2026-10-26-visual-semantics'


def pin(path):
    data=path.read_bytes()
    return dict(path=str(path.relative_to(REPO)),bytes=len(data),sha256=hashlib.sha256(data).hexdigest())


inventory=json.loads((TOP/'actors/inventory.json').read_text())
prior={str(i):inventory['fields'][i] for i in [68,69]}
assert prior['68']['ast_id']=='sym_a707c062a5602ed00e1aae69'
assert prior['69']['ast_id']=='sym_0615d5c9c5e771ad2fd418b3'
(HERE/'owner-input268.json').write_text(json.dumps(prior,indent=2)+'\n')
raw=(REPO/'v2/internal/bap/sensor_initialization.go').read_text()
a=raw.index('type ObjectInitialState struct')
b=raw.index('\n}',a)+2
c=raw.index('\t\tcase state.Object != nil:')
d=raw.index('\n\t\tcase state.Trigger != nil:',c)
(HERE/'current-object-writer268.go.txt').write_text(raw[a:b]+'\n\n'+raw[c:d]+'\n')
base=REPO/'progress_logs/2026-10-17-darkness-implementation/earth-moon-story/pair21-first-reset-object-review'
probe=json.loads((base/'object-probes.json').read_text())
paired=[]
for phase,sides in probe['phases'].items():
    if phase not in ['before-death','after-extra0']:continue
    for side in ['host','guest']:
        row=sides[side]
        target=row['raw']
        paired.append(dict(phase=phase,side=side,pid=row['pid'],time=row['native_timestamp'],sensor=row['sensor'],raw=target))
(HERE/'pair21-applied268.json').write_text(json.dumps(paired,indent=2)+'\n')

result={
    'kind':'same_declaration_retained_authority_roles',
    'proposed_status':'verified-observational',
    'exact_cases':[
        {
            'row':68,'case_id':'actors::go.bap.ObjectInitialState.Generation',
            'source_id':prior['68']['ast_id'],'proposed_grade':'O',
            'scope':'In the qualified DarkWithin41d61614:4:46 checkpoint lifetime, actual authority Generation1→2 is applied in native+110, acknowledged by+1f0 and accompanies replacement bound entities on both admitted clients. Exact actual fullS05 constructors/republications carry the same new value2 through Initial/Current. This is observational authority-lifetime role confirmation, not isolated generation causality.',
            'strongest_evidence':'Ten original complete S05s from hash-qualified closed pair21 prefix, three complete C06 bodies/81 records independently decoded; guarded before-death and post-Extra0 authority/sensed/full entity probes; previously reviewed actual Ghost/Square and raised-shutter passage companion.',
            'preserved_failure':'Old cage requested3/4 generations were normalized to actual2/3. Those remain unsuccessful requested-value contrasts; this proposal uses later actually delivered/applied values and never relabels the old requests.',
            'limits':[
                'No isolated generation treatment or candidate19 sole-cause inference; checkpoint retry also changes scene/lifetime inputs.',
                'No global respawn counter, universal recreation, rollback/wrap/negative semantics or every object/definition/activity.',
                'Guest before-death sensedGeneration0/livefalse coexists with authority1 and a bound entity; do not synthesize guest acknowledgment1 or conflate sensed-live and entity presence.',
                'The accepted ObjectSense.Generation125 result is context/source evidence only. This proposal independently verifies actual authority68 records and current writer identity; no automatic sensed-field or sibling grade transfer.',
            ],
        },
        {
            'row':69,'case_id':'actors::go.bap.ObjectInitialState.Enabled',
            'source_id':prior['69']['ast_id'],'proposed_grade':'O',
            'scope':'On the qualified managed Lair152 cage11 controller80cb92da, changing actual Enabled true→false at unchanged committed Generation1 retains full entity46fb802a; repeating at Generation2 retains10fb82db. The exact current Boolean is applied in native+114. Re-enabling is a joint Boolean/new-generation transition and produces a different bound entity. This confirms the bounded native allocation/retention role without a visible/collision switch claim.',
            'strongest_evidence':'Six original whole S05 authorities independently decode against808007d9. Consecutive changes are[Generation,Enabled],[Enabled],[Generation,Enabled],[Enabled],[Generation,Enabled]. Six guarded native reads retain generation/full resource/entity identities. Source definition+68 is1 for this managed controller.',
            'preserved_failure':'No old cage motion/visual result is promoted. The unbound motion group, unresolved wrapper and animated scan/fire imagery remain their original limits. Native entity retention is not proof of model visibility/collision/interaction.',
            'limits':[
                'Bounded native roleO only; no new pixel proof or causal visual grade.',
                'Same-generation false is tested at committed1 and2 on one managed controller; no universal Enabled/despawn/death/AI/collision behavior.',
                'Positive enable changes generation as well. Do not isolate allocation causality or call semantic restoration original entity/AI rewind.',
                'Old explicit generation requests remain normalized, not successful direct generation controls.',
            ],
        },
    ],
    'native_source':{
        'authority_schema':'808007d9',
        'current_writer':'ObjectInitialState.Generation is serialized as biased signed32; Enabled as the following independent bit. Native descriptor offsets0/4 match every complete authority decode.',
        'consumer':'2151d0 managed-object branch retires on increasing signed generation;215b2c checks authority+110 above sensed+1f0 and Enabled+114 before creation, then stores new bound entity and acknowledged generation. Exact canonical raw spans are retained; the old decompiler noreturn truncations are not treated as complete control-flow proof.',
        'managed_definition':{
            **pin(REPO/'.d1/lair-generation-tags/80cb92da_ref-80800861_type-10_subtype-00.bin'),
            'root_offset':820,'field68_byte':1,
        },
    },
    'independent_reproducer':{
        'command':'python3 '+str((HERE/'decode266.py').relative_to(REPO)),
        'whole_S05':16,'whole_C06':3,'C06_records':81,'cage_native_reads':6,
        'output':pin(HERE/'native266.json'),
    },
    'unchanged':[
        'All runtime-case original statuses/history/scopes, prior failed requests and old accepted causal cases.',
        'Source70 and every sibling/source ID/classification. Source is canonical null in these selected records; no nonnull Source role follows.',
        'No new native run, GPU/controller action, field write, Go job, production/source mutation or owner edit.',
    ],
    'integration_if_accepted':{
        'exact_rows':[68,69],'full_priors_preserved':True,
        'all_siblings_top_sections_IDs_held':True,
        'new_runtime_cases':0,'no_automatic_grade_transfer':True,
    },
}
files=[HERE/'owner-input268.json',HERE/'current-object-writer268.go.txt',HERE/'pair21-applied268.json',HERE/'native-spans267.json',HERE/'decompile267.txt',HERE/'decode266.py',HERE/'decode266.log',HERE/'native266.json',HERE/'seal269.py']
files+=sorted((HERE/'retained').rglob('*.json'))
files+=[base/n for n in ['receipt.json','object-authority.json','object-probes.json','object-senses.json','wire.json']]
files+=[TOP/'actors/interaction-target-retained002/object-sensed-generation-role004.json',TOP/'actors/retained-cage-controls.md',TOP/'actors/retained-device-stopped-manifest.json',TOP/'actors/read_retained_object.py',REPO/'v2/internal/bap/sensor_initialization.go',REPO/'v2/internal/bap/guardian_command_state.go']
result['pins']=[pin(f) for f in files]
output=HERE/'proposal269.json'
output.write_text(json.dumps(result,indent=2)+'\n')
print(json.dumps(pin(output)))
