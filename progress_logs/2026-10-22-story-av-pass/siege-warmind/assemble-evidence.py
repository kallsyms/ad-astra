"""Compact reviewed source, recording and audio ledgers; bulk stays on NAS."""
from collections import Counter
from pathlib import Path
import gzip
import hashlib
import json
import re

ROOT = Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/siege-warmind')
SOURCE = Path('/tmp/d1-story-av-20261022/siege-warmind/source')
MEDIA = ROOT.parent.parent / 'media/siege-warmind'
graph = json.loads((ROOT / 'encounter-graph.json').read_text())
catalog = json.loads((ROOT / 'source-catalog.json').read_text())
used = set(re.findall(r'\{"(sq_[^" ]+)"', (SOURCE / 'v2/internal/bap/siege_of_the_warmind_population.go').read_text()))
used.update(f'sq_minions_{kind}{portal}' for kind in ['wizard', 'a', 'b', 'c', 'd'] for portal in range(6))
fixed = {'sq_omnigul', 'sq_omnigul_watch', 'sq_boss'}
mission = {'a303830e', 'bc9a36c7', '698062d6', '60aa1f18', 'ef78ad7a'}
public = {r['map_bubble'] for r in catalog['scenario']['scenes'] if r['public']}
rows = []
seen = set()
for controller in graph['controllers']:
    if controller['variant'] not in [1, 2]:
        continue
    identity = tuple(controller[k] for k in ['key', 'variant', 'index', 'config_tag', 'object'])
    if identity in seen:
        continue
    seen.add(identity)
    name = controller['name']
    if controller['key'] in mission and controller['variant'] == 1 and name in used | fixed:
        category = 'used'
        reason = 'Existing finite demanded cohort or zero-demand parent of an explicit fixed actor. Counts remain reconstructed; source categories/routing are independently checked.'
    elif controller['key'] in mission and controller['variant'] == 2 and name in ['sq_omnigul__wizard', 'sq_omnigul_watch__wizard', 'sq_boss__ultra_ogre']:
        category = 'used'
        reason = 'Explicit fixed lifetime. Only active Omnigul and unique Might have gameplay terminal bindings; watch remains protected and cannot end the mission.'
    elif controller['key'] in mission:
        category = 'unresolved'
        reason = ('No independent additional allocation proved. Source-positive alternate portal/add/enforcer or fixed slot remains cold. '
                  'The repeated/shared visible archetypes in hard-mode videos do not distinguish this exact source controller, count, wave or callback. '
                  'No original206 retail authority is retained; do not enable all alternatives or add required gates from membership alone.')
    elif any(scope['map_bubble'] in public for scope in controller.get('scopes', [])):
        category = 'ambient'
        reason = 'Shared public-world source context, delegated to existing source-qualified public-world lifecycle. This does not claim every embedded alternative is active or observed.'
    else:
        category = 'unresolved'
        reason = 'Shared non-mission registry without qualified ordinary206 activation; retained as an explicit source alternative.'
    definition = graph['definitions'].get(controller.get('squad_definition'), {})
    rows.append(dict(controller=controller, classification=category, reason=reason,
                     squad_definition=definition))
report = dict(scenario='80cb8101', all_family_counts=catalog['summary']['families'],
              source_catalog_sha256=hashlib.sha256((ROOT / 'source-catalog.json').read_bytes()).hexdigest(),
              classifications=dict(Counter(r['classification'] for r in rows)), groups_and_actors=rows,
              limits=['Full source scope is not an enemy visibility or active population census.',
                      'Normal206 historical native acceptance is custom-server validation, not retail-authority evidence.',
                      'Unused explicit F2 slots are not counted as missing enemies when dynamic parent F1 demand exists; their exact extra activation is unresolved.',
                      'No F6/F11/F40 definitions occur in the resolved explicit source closure. Other unknown audio producers are not ruled out.'])
(ROOT / 'group-inventory.json.gz').write_bytes(gzip.compress((json.dumps(report, indent=2)+'\n').encode(), mtime=0))

recordings = [dict(id='a', video_id='1mgd_gLulFU', review_scope_seconds=[0,125],
                  qualification='2016 dialogue compilation with large gameplay cuts; identity/order context only, not a full playthrough or count/timing reference.'),
              dict(id='b', video_id='0na5X-HHyWg', review_scope_seconds=[0,725],
                   qualification='Full recording sampled throughout and densely72..680. Level30 enemies/hard selection; travel cut72..96 and inventory commentary80..92. Bunker through ending retained; no normal installed population claim.'),
              dict(id='d', video_id='VgeXtV3beIU', review_scope_seconds=[0,1460],
                   qualification='Full recording sampled throughout, dense300..1370. Tower/prior Fist0..295 excluded; Siege launch300, arrival~334, surface route through Bunker, defense and ending1344..1370, Tower1400+. Level30 enemies and co-op peer appear; no normal installed count/health or solo-clear inference.')]
events = [
    ('landing', [26,34], None, [334,343], 'Initial approach mission speech; source controller3 has its own2s trigger delay.'),
    ('surface-transition', [35,47], None, [379,392], 'Eris surface-route speech before Forgotten Shore location subtitle. Source F58-only prerequisite; no equivalent reportable F29 recovered.'),
    ('bunker', [47,57], [102,113], [450,478], 'Bunker approach and classical-music warning. Room admission is the best-effort server anchor; exact callback unknown.'),
    ('door', [64,72], [112,129], [480,493], 'Earned door approach/opening and visitor speech. Preserve existing producer and authored4s trigger delay.'),
    ('hive-entry', [71,80], [136,155], [528,543], 'Hive found a way inside / do not let them reach Rasputin near Vault entry. Controller9 shares first line with two-action10; choose10, never both.'),
    ('controls', [81,87], [296,307], [730,747], 'After hall battle, find-controls line; existing finite hall gate retained.'),
    ('console', [87,98], [315,336], [790,809], 'Approach console automatically changes objective; Omnigul/intro thrall follow. No held Square required.'),
    ('wave-1', None, [352,418], [870,963], 'First front portal/Watcher battle. First sighting and approximate visible interval, not source allocation time.'),
    ('wave-2', None, [416,490], [960,1035], 'Two-portal battle. Repeated model identities cannot uniquely identify fixed Watcher slots.'),
    ('wave-3', None, [486,550], [1025,1248], 'Three-portal battle, after earlier waves; hidden survivors/camera gaps limit clearance inference.'),
    ('might', [109,113], [551,660], [1248,1341], 'Might of Crota and support; death earns ending, not another console interaction.'),
    ('ending', [111,125], [660,685], [1338,1372], 'Light-event audio candidate precedes outro VO; event15 vs existing native light/device producer remains unresolved. Existing empty outro bank gets no audible stinger credit.')]
review = dict(recordings=recordings, decisions=[], events=[])
accepted = {
    'a': {'109764515.wav','296737778.wav','609268372.wav','78818511.wav','841980364.wav','878364526.wav'},
    'b': {'265937602.wav','609268372.wav','78818511.wav'},
    'd': {'109764515.wav','193683823.wav','265937602.wav','296737778.wav','358860041.wav','491601568.wav','609268372.wav','78818511.wav','841980364.wav'}
}
for letter in 'abd':
    matches = json.loads((ROOT / f'audio-matches-{letter}.json').read_text())
    for row in matches['references']:
        if row['reference'] not in accepted[letter]:
            continue
        peak = row['peaks'][0]
        null = max([p['distinct_reference_landmarks'] for p in row['shuffled_time_null']] or [0])
        review['decisions'].append(dict(recording_id=letter, reference=row['reference'], peak_index=0, status='supported',
            reason=f"{peak['distinct_reference_landmarks']} coherent landmarks across{peak['supported_half_second_bins']} half-second bins; shuffled-time maximum{null}. Reviewed source-clock context and cross-recording/source subtitle identity corroborate this candidate. Short music-warning supports are explicitly weaker; no calibrated threshold, exact callback/mask, timer or audible-onset inference."))
for identity,a,b,d,observation in events:
    for letter,interval in [('a',a),('b',b),('d',d)]:
        if interval is not None:
            review['events'].append(dict(id=f'{identity}-{letter}',recording_id=letter,interval_seconds=interval,observation=observation))
(ROOT / 'audio-reviews.json').write_text(json.dumps(review,indent=2)+'\n')
(ROOT / 'whole-flow-ledger.json').write_text(json.dumps(dict(recordings=recordings,
    events=[dict(id=i,a=a,b=b,d=d,observation=o) for i,a,b,d,o in events],
    limitations=['Actual frames sampled throughout each recording and densely around all mission stages; not every frame viewed.',
                 'Both full mission contexts are hard-mode2014; A is newer but edited. None is a native installed ordinary206 census.',
                 'Music support sample-zero is separate from first supported landmarks and synthetic runtime clock.']),indent=2)+'\n')
print(json.dumps(dict(groups=len(rows),classifications=report['classifications'],reviewed_identities=len(review['decisions']))))
