"""Select nonsecret native joins from the closed raw083 evidence."""
import hashlib
import json
from pathlib import Path
import sys

root = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/cold-s01-boolean083')
phase = sys.argv[1]
assert phase in ('A', 'B')
evidence = root / ('runtime-' + phase) / 'evidence'
base = evidence / ('client' if phase == 'A' else 'client/reentry1/client')
truth = phase == 'B'
window = json.loads((base / 'window-result083.json').read_text())
assert window.get('error') is None and window['ordinary_R1'] == window['publish_invocations'] == 1
assert window['publish_result']['returncode'] == 0 and window['recorder_exit'] == 0
assert window['before_publish_state']['stats']['deaths'] == 1
assert window['before_publish_state']['stats']['kills'] == 0
assert window['automatic_respawn_receipt'] is None
if truth:
    assert not window['manual_Square'] and window['after_body']['returncode'] == 0
names = ['alive-source083.json', 'immediate-before-death083.json', 'before-publish026.json']
names += ['after-publish-' + str(i) + '.json' for i in range(1, 6)]
selected = []
for name in names:
    path = base / name
    value = json.loads(path.read_text())
    assert value['status'] == 'sampled'
    life = value['lifetime']
    origin = life['s01_origin']
    assert life['Phase'] == 3 and life['PhaseHash'] == '904f3e56'
    assert life['parameters']['count'] == origin['F16_parameters_count'] == origin['F16_modifier_count'] == 0
    assert origin['boolean'] is truth and '6fe14f01' not in origin['later_keys']
    row = dict(file=str(path), sha256=hashlib.sha256(path.read_bytes()).hexdigest(), lifetime=life)
    for key in ('eligibility_before', 'eligibility_after'):
        sample = value[key]
        assert sample['effective_key']['typed_boolean'] and sample['effective_key']['true'] is truth
        assert sample['block_predicate']['value'] is False
        own = sample['owned_before']
        assert own['current_slice_raw'] == 16 and own['character_key_hex'] == '2000000011f35ec8'
        row[key] = {k: sample[k] for k in ('started_unix', 'completed_unix', 'process',
            'logical_player', 'effective_key', 'block_predicate', 'avatar_word', 'pending_byte', 'pending_kind', 'eligible')}
        row[key]['ownership'] = {k: own[k] for k in ('process', 'uuid', 'owner', 'native_player_datum',
            'native_player_index', 'character_key_hex', 'hardware_sha256', 'fallback_raw', 'current_slice_raw')}
    if name.startswith('after-publish-'):
        assert life['PhaseIndex'] == 1
        assert all((row[k]['avatar_word'] != 'ffffffff') is truth for k in ('eligibility_before', 'eligibility_after'))
    elif name == 'before-publish026.json':
        assert life['PhaseIndex'] == 0
        assert all(row[k]['avatar_word'] == 'ffffffff' for k in ('eligibility_before', 'eligibility_after'))
    else:
        assert life['PhaseIndex'] == 0
    selected.append(row)
body = None
if truth:
    raw = (base / 'after-body083.jsonl').read_bytes()
    bodies = [json.loads(line) for line in raw.splitlines()]
    assert len(bodies) == 3
    body = dict(path=str(base / 'after-body083.jsonl'), sha256=hashlib.sha256(raw).hexdigest(),
                samples=[{key: b[key] for key in ('process', 'uuid', 'owner', 'native_player_datum',
                'character_key_hex', 'hardware_sha256', 'fallback_raw', 'current_slice_raw')} for b in bodies])
clip = base / 'index-change083.mkv'
output = dict(phase=phase, Boolean=truth, native_samples=selected, owned_body_after=body,
    window=window, recording=dict(path=str(clip), bytes=clip.stat().st_size,
    sha256=hashlib.sha256(clip.read_bytes()).hexdigest()),
    scope='Exact cold S01 Boolean origin/effective-map and F16-notification context; no other key, F16 parameter or universal respawn claim. Raw memory receipts stay private on NAS.')
print(json.dumps(output, indent=2))
