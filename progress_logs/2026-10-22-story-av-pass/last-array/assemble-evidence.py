"""Compact complete scoped inventory and reviewed event ledger; no new simulator."""
from collections import Counter, defaultdict
from pathlib import Path
import gzip,hashlib,json
ROOT=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/last-array')
SOURCE=Path('/tmp/d1-story-av-20261022/last-array/source')
def digest(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def write(name,data):
    text=(json.dumps(data,indent=2)+'\n').encode()
    (ROOT/(name+'.json.gz')).write_bytes(gzip.compress(text,mtime=0))
    return dict(path=name+'.json.gz',sha256=digest(ROOT/(name+'.json.gz')))
graph=json.loads((ROOT/'encounter-graph.json').read_text())
catalog=json.loads((ROOT/'source-catalog.json').read_text())
source=json.loads((SOURCE/'v2/internal/bap/testdata/last-array-av-source.json').read_text())
changes=json.loads((ROOT/'original-demand-changes.json').read_text())
used={('85639457',row['index']):'capture-positive finite private cohort' for row in source['groups']}
used.update({('41d61611',i):'existing installed ordinary Lunar skirmish; one occurrence/category is reconstructed' for i in range(3,10)})
used.update({('85639457',i):'capture-positive fixed actor parent with zero dynamic demand; source/tier combatant joined independently'for i in [13,32,34,36]})
used[('34e80eed',7)]='existing earned finite world recovery supply; source-qualified F35 pickups, not generic kills'
world=json.loads((SOURCE/'v2/internal/bap/content/patrol_world_encounters.json').read_text())
worldrows={(row['key'],row['index']):row for scene in world['scenes']for row in scene['squads']}
def legacy_ambient(name):
    return name.endswith('._squad[0]') and '_m2_' not in name and name.startswith(('amb_smpl_','amb_ptrl_smpl_','amb_dropship_','simple_','dropship_','vex_dropship_'))
rows=defaultdict(list)
for c in graph['controllers']:
    if c['variant']==1:rows[(c['key'],c['index'])].append(c)
report=[]
for key,bindings in sorted(rows.items()):
    c=bindings[0]
    category='unresolved'
    reason='Source membership supplies neither activation callback nor a finite refill/kill budget; no automatic enablement.'
    if key in used:category='used';reason=used[key]
    elif key in worldrows and legacy_ambient(worldrows[key]['name']):
        category='ambient';reason='Exact shared world controller/definition is covered by existing legacy ambient-name fallback; this is not the reviewed public_ambient_policy allowlist or a recovered retail scheduler.'
    elif key[0]=='85639457':
        reason='Private Array alternative has no positive dynamic demand or implemented fixed-actor ownership in this ordinary recording. Difficulty/transport/name hints alone do not prove variant-only or automatic activation.'
    report.append(dict(key=f'{key[0]}:1:{key[1]}',name=c['name'],category=category,basis=reason,
                       source_bindings=bindings,shared_world_definition=worldrows.get(key),
                       captured_demand_history=[r for r in changes if key[0]=='85639457' and r['index']==key[1]]))
write('full-squad-inventory',dict(scenario='80cb8089',source_graph_sha256=digest(ROOT/'encounter-graph.json'),
    family_counts=catalog['summary']['families'],unique_groups=len(report),scoped_binding_rows=sum(map(len,rows.values())),
    counts=Counter(row['category']for row in report),groups=report,
    limits=['No F6/F11/F40 exists anywhere in this complete installed scenario closure; F5 closure alone would not establish that.',
            'Variant names are hints only. Unresolved does not mean unused, suppressed or proven automatic.',
            'Shared ambient scheduling is existing server policy with its own finite budget; no broad scheduler changes in this mission.',
            'Captured desired quota, consumed quota, kills, visibility and required progression gates are distinct.']))
actors=[]
for c in graph['controllers']:
    if c['variant']!=2:continue
    key=(c['key'],c['index'])
    category='unresolved'
    reason='Installed actor membership alone supplies no ordinary activation or choreography policy.'
    if key[0]=='85639457':
        if key[1]in[14,33,35,37]:category='used';reason='Positive original F2, independent parent/member and all tier AI identity joins; source-qualified inferred monitor release, optional ground actor.'
        elif key[1]in[60,62,64,66]:category='positive_choreography_gap';reason='Original enabled plus ordered route/task, command cursor and changing passenger cohorts; no bare enablement/deployment claim.'
        elif key[1]==16:category='unresolved_no_positive';reason='Other corridor actor never enabled in bounded ordinary original capture; do not infer difficulty exclusion.'
    actors.append(dict(key=f"{key[0]}:2:{key[1]}",name=c['name'],category=category,basis=reason,source_binding=c))
write('full-actor-inventory',dict(actors=actors,counts=Counter(a['category']for a in actors),limits=['F2 ownership/Enabled is distinct from F1 quota and from visible enemies or deployed passengers.']))
write('original-demand-timeline',dict(source_capture_sha256=source['source_capture_sha256'],rows=changes,
    limits=['Raw selector/attachment words retained. Typed values subtract exactly the independently decoded schema +1 bias.',
            'No consumed-template field10 in this bounded July26 stream; no full native quota replay claim.',
            'Pressure pool cumulative vectors2,2→4,4→6,6→8,8 do not establish a finite repeat budget or a server timer. Only first finite2,2 is reconstructed.']))
write('source-spatial-review',json.loads((ROOT/'mission-source-review.json').read_text()))
ledger=dict(recordings={'b':dict(id='lk0IYsEnKl8',duration_s=1945,publication='2014-09-12',version='launch Dinklage speech',full_context_sample_step_s=40),
                        'c':dict(id='xcZUFXqBs0k',duration_s=1681,publication='2014-09-17',version='launch Dinklage speech',full_context_sample_step_s=40)},
    reviewed=dict(context_contacts='All context contacts from launch through Results reviewed',dense_contacts='All b0..3,c0..5 contacts reviewed; selected six-second defense and ten-second route frames',
                  audio='Full143declared streams decoded;142hash-unique references matched against both full recordings, including null matches'),
    events=[
        dict(id='early-route',b=[200,390],c=[320,570],observation='Return through indoor Fallen/Hive skirmish to Skywatch courtyard; visible first sightings do not identify exact squad or all-clear'),
        dict(id='recovery',b=[390,880],c=[570,730],observation='Ghost drops recovered in Skywatch; objective changes to control station after third pickup; no generic kill-count substitution'),
        dict(id='station-fallen',b=[1350,1416],c=[1120,1162],observation='Fallen control hall fight then Ghost deployment prompt; camera/sampling interval does not prove every additional cohort is mandatory'),
        dict(id='console',b=[1416,1422],c=[1162,1168],observation='Accepted Ghost deployment at control panel'),
        dict(id='outside',b=[1428,1440],c=[1174,1180],observation='Player returns outside; opening Array line and SECURE THE ARRAY objective; source post-tap outdoor monitor chosen as earliest inferred deployment anchor'),
        dict(id='array-actuation',b=[1440,1446],c=[1180,1186],observation='Amazing, it is activating subtitle; no owned native actuator deadline recovered'),
        dict(id='tombships',b=[1446,1458],c=[1186,1198],observation='Hive Tombships cutting through subtitle and ships visible, then defending Hive; native ship/voice sequencing remains separate'),
        dict(id='defense',b=[1458,1722],c=[1198,1582],observation='Multiple Hive cohorts including Thrall, Acolytes and Knights. Player repeatedly moves inside/outside; exact group clearance/callback cannot be read from sampled frames'),
        dict(id='death-recovery',c=[1282,1300],observation='Guardian Down at1288, active again1294; do not label red damage at1360 as a second death. No automatic full-wipe inference from this video'),
        dict(id='return-objective',b=[1716,1722],c=[1576,1582],observation='RETURN TO GHOST objective after defense'),
        dict(id='qualified-console-return',b=[1722,1728],c=[1594,1600],observation='Mission completes on return approach, no second deployment interaction'),
        dict(id='ending',b=[1728,1760],c=[1600,1640],observation='Warmind/Rasputin ending speech and mission countdown then Results; local authored outro has empty bank and gets no audible credit'),
    ],
    original_music=dict(controller='f9e600a7:5:19',updates=[dict(frame=f,mask=m,start_tick=3701) for f,m in [(17713,7),(18653,15),(18717,31),(19920,63)]],
                        stop_frame=19927,limits='Native eligibility remains spatial. Updates retain activation, not new starts. Secondary release has40s native Stop; no40s server timer.'),
    remaining=[dict(scope='fixed actors and transports',gap='All9privateF2 reviewed: actors14/33/35/37 now independently allocated at qualified monitors70/74 with zero parent quotas. Actor16 never enabled. Four positive transports60/62/64/66 remain unsupported ordered F56 task/operation, command cursor and passenger-cohort choreography; bare actor enablement is not deployment.'),
               dict(cue='f9e600a7:5:11',identity='opening outside line',gap='Original18698 follows voice10. Its6.027s duration alone would not prove server continuation; no sensed completion/native callback edge recovered. Do not overlap deliberately at tap/outdoor or invent a timer/FIFO.'),
               dict(cues=['f9e600a7:5:14','f9e600a7:5:13'],gap='Activating Array and Tombship comments are independently identified but lack owned actuator/ship terminal callback. Outdoor release is earliest best-effort population anchor, not proof both comments should start together.'),
               dict(cue='f9e600a7:5:15',gap='Original defense-clear line15 precedes return line16. No qualified speech-completion edge; preserve existing16 and avoid simultaneous independent VO starts.'),
               dict(scope='fresh insertion',gap='Existing reconstructed56 differs from original first Ready/Started ordinal6. OriginalF16phase0/map0/no spawn override does not prove a fresh56→48 insertion correction. Current56 retained; canonical current56 tests only captured Playing batch and25tick gap.')],
    limits=['Independent recordings have different traversal/combat pace and launch-era speech; installed package has Nolan speech. Unmatched VO is not deletion evidence.',
            'Video sample clocks, fingerprint file-zero and producer clocks remain separate.',
            'Whole source/video review plus bounded registered tests is not full native playback or gameplay validation.'])
(ROOT/'whole-flow-ledger.json').write_text(json.dumps(ledger,indent=2)+'\n')
print(json.dumps(dict(groups=len(report),scoped_rows=sum(map(len,rows.values())),counts=Counter(r['category']for r in report))))
