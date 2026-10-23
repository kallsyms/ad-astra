"""Qualify direct VO event paths with verified bank bytes, preserving others."""
import gzip
import hashlib
import json
from pathlib import Path

ROOT = Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/siege-warmind')
MEDIA = Path('/mnt/nas/srv/tmp/d1-story-av-20261022/media/siege-warmind')
digest = lambda path: hashlib.sha256(path.read_bytes()).hexdigest()
bundle = json.loads((ROOT / 'audio-bundle-decoded-full-text.json').read_text())
banks = {row['bank']['filename'][:-4]: row for row in json.loads((ROOT / 'audio/bank-summary.json').read_text())}
descriptors = {row['resource']: row for row in bundle['descriptors']}
proofs = []
for reference in bundle['references']:
    wav = ROOT / 'audio/wav' / reference['reference']
    assert reference['sha256'] == digest(wav)
    for controller in reference['controllers']:
        descriptor = descriptors[controller['descriptor']]
        bank_tag = descriptor['bank_tag']
        bank_path = ROOT / 'audio/banks' / (bank_tag + '.bnk')
        raw = bank_path.read_bytes()
        objects = {int(row['id']): row for row in banks[bank_tag]['objects']}
        event = objects.get(int(controller['event_id'], 16), {})
        if event.get('type') != 'CAkEvent':
            continue
        paths = []
        for field in event['fields']:
            if field['name'] != 'ulActionID':
                continue
            action = objects.get(int(field['value']), {})
            if action.get('type') != 'CAkActionPlay':
                continue
            target = next((v for v in action['fields'] if v['name'] == 'idExt'), None)
            sound = objects.get(int(target['value']), {}) if target else {}
            if sound.get('type') != 'CAkSound':
                continue
            media = [v for v in sound['fields'] if v['name'] == 'sourceID' and int(v['value']) == int(reference['media_id'], 16)]
            if not media:
                continue
            fields = [field, target, *media]
            for value in fields:
                offset = int(value['offset'])
                assert int.from_bytes(raw[offset:offset + 4], 'big') == int(value['value'])
            paths.append({'event': controller['event_id'], 'action': f'{int(action["id"]):08x}',
                          'action_type': action['type'], 'sound': f'{int(sound["id"]):08x}',
                          'media_id': reference['media_id'], 'raw_verified_fields': fields})
        if not paths:
            continue
        proof = {'bank': bank_tag, 'bank_sha256': digest(bank_path), 'wav_sha256': reference['sha256'],
                 'paths': paths, 'limit': 'Direct event Play-to-Sound reachability; no server timing, queue or predicate proof.'}
        controller.update(media_event_path_verified=True, media_event_role_unresolved=False,
                          native_audio_transition='start', media_event_path_provenance=proof)
        proofs.append({'controller': controller['key'], 'reference': reference['reference'], **proof})
(ROOT / 'audio-bundle-verified-v2.json').write_text(json.dumps(bundle, indent=2) + '\n')
(ROOT / 'direct-vo-paths.json').write_text(json.dumps(proofs, indent=2) + '\n')

recordings = []
for letter in 'abd':
    source = json.loads((MEDIA / ('context-' + letter) / 'samples.json').read_text())
    dense_path = MEDIA / ('dense-' + letter) / 'samples.json'
    source['dense_samples'] = json.loads(dense_path.read_text())['samples'] if dense_path.exists() else []
    source['context_contacts'] = [{'path': str(p), 'sha256': digest(p)} for p in sorted((MEDIA / ('context-' + letter)).glob('contact-*.jpg'))]
    source['dense_contacts'] = [{'path': str(p), 'sha256': digest(p)} for p in sorted((MEDIA / ('dense-' + letter)).glob('contact-*.jpg'))]
    recordings.append(source)
(ROOT / 'recording-sources.json').write_text(json.dumps(recordings, indent=2) + '\n')
for name in ['audio-bundle-verified-v2.json', 'audio-matches-b.json', 'audio-matches-d.json', 'audio-matches-a.json',
             'direct-vo-paths.json', 'recording-sources.json', 'source-integrity.json', 'source-closure.json']:
    path = ROOT / name
    (ROOT / (name + '.gz')).write_bytes(gzip.compress(path.read_bytes(), mtime=0))
print(json.dumps({'verified_direct_paths': len(proofs), 'reference_identities': len(bundle['references']), 'stream_tags': bundle['coverage']['stream_tags']}))
