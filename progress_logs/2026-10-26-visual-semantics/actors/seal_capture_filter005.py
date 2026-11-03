#!/usr/bin/env python3
"""Seal the closed Filter005 originals without operating a native client."""
import base64
from collections import defaultdict
import hashlib
import json
from pathlib import Path
import subprocess
import sys


ROOT = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001')
RUN = ROOT / 'probe/capture-filter005'
HOST = Path('/home/nickgregory/d1-visual-semantics-20261026/actors')
TRACE = ROOT / 'server/traces-capture-filter005/decrypted_bap.jsonl'
BASELINE = '380c4073acf966154d2d75dba9fe03954526415df6143dc7d362aca8ba3ef0ab'
ELF = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf')
TOOLS = ROOT / 'source/capture-filter001/decoder-tools'


def digest(path):
    sha = hashlib.sha256()
    with path.open('rb') as stream:
        for block in iter(lambda: stream.read(1024 * 1024), b''):
            sha.update(block)
    return sha.hexdigest()


def save(name, value):
    path = RUN / name
    with path.open('x') as stream:
        json.dump(value, stream, indent=2)
        stream.write('\n')
    return path


def info(path):
    return dict(path=str(path.relative_to(ROOT)), bytes=path.stat().st_size,
                sha256=digest(path))


def main():
    closure = json.loads((RUN / 'automatic-closure.json').read_text())
    assert closure['Filter_execution']['returncode'] == 0
    assert closure['OwnerTeam_execution']['returncode'] == 1
    assert [step['code'] for step in closure['teardown']] == [0, 0, 0, 0]
    complete = json.loads((RUN / 'case001/completed.json').read_text())
    assert complete['original'] == complete['final_authority']
    assert digest(HOST / 'server/server.sqlite') == BASELINE
    fixture = json.loads((RUN / 'fixture-launcher.json').read_text())
    restored = {}
    for name, row in fixture['launchers'].items():
        restored[name] = digest(HOST / name)
        assert restored[name] == row['before']
    states = {}
    for role in ('client', 'server'):
        name = 'd1-visual-semantics-actors-20261026-' + role
        state = json.loads(subprocess.check_output(
            ['docker', 'inspect', '--format', '{{json .State}}', name], text=True))
        assert state['Status'] == 'exited' and state['Pid'] == 0
        states[role] = state
    assert not (ROOT / 'probe/request.json').exists()
    assert json.loads((RUN / 'completed-request-disabled.json').read_text())['case_id'] == 'CAPTURE_FILTER005-C-original'
    save('closed-state-verification.json', dict(
        owned_containers=states, restored_launchers=restored,
        immutable_source_DB_sha256=BASELINE, root_private_request_absent=True,
        last_known_request_archived='completed-request-disabled.json',
        primary_authority_exactly_restored=True,
        B_cleanup=complete['B_cleanup'],
        scope='Only owned slot B containers inspected. B scaffold retired with the closed owned activity lifetime; no invented authored B reset.'))

    samples = [json.loads(line) for line in (RUN / 'case001/native.jsonl').read_text().splitlines()]
    assert len(samples) == 36 and all(row['ready'] for row in samples)
    first = samples[0]
    held = ('process', 'guardian', 'player', 'player_after', 'target', 'target_after',
            'identity_after', 'source_after', 'controller', 'controller_header',
            'component_handle', 'component_header', 'definition', 'source_asset',
            'rate_selectors', 'rate_words', 'ticks_per_second', 'player_candidates',
            'player_candidates_after', 'predicate_selectors')
    phases = defaultdict(list)
    pairs = []
    for row in samples:
        for key in held:
            assert row[key] == first[key], (row['phase'], key)
        native = row['native']
        assert native['raw_contact_mask'] == 1 and native['contested'] == 0
        assert native['owner_team'] == 254 and native['capturing_team'] == complete['actual_team']
        assert native['reset_revision'] == 3 and native['revision'] == 1
        assert native['owner_reset'] == native['hold_reset'] == 0
        assert native['elapsed_seconds'] < 18
        assert native['filter'][:2] == [0x25211add, 33]
        assert (native['filter'][2], native['effective_contact_mask'], native['rate_selector']) in ((222, 1, 5), (226, 0, 0))
        if row['filter_pair'] is not None:
            pairs.append(row['filter_pair'])
        phases[row['phase']].append({key: native[key] for key in (
            'filter', 'raw_contact_mask', 'effective_contact_mask', 'remaining_fixed',
            'rate_selector', 'reset_revision', 'hold_reset', 'elapsed_seconds')})
    assert pairs and all(pair == pairs[0] for pair in pairs)
    assert len(pairs[0]['222']['cache_words']) == len(pairs[0]['226']['cache_words']) == 28
    assert pairs[0]['222']['cache_words'][0] == 1
    assert pairs[0]['226']['cache_words'][0] == 2
    for phase, reference in (('A-linked-one', 222), ('B-linked-zero', 226), ('C-linked-one-restored', 222)):
        assert all(row['filter'][2] == reference for row in phases[phase])
    assert {row['remaining_fixed'] for row in phases['B-linked-zero']} == {106840}
    native_summary = save('native-summary.json', dict(
        samples=len(samples), process=first['process'], guardian=first['guardian'],
        character_key=complete['character_key'], actual_team=complete['actual_team'],
        held_fields=list(held), phases=dict(phases),
        complete_filter_pair_samples=len(pairs), filter_pair=pairs[0],
        measured_wall_seconds=complete['wall_seconds'],
        statement='All coherent samples retain exact owned pose/source/contact1/uncontested identity; A/B filter cache contents are held after B setup. B native effective mask/rate become 0/0 with constant remaining; C returns to 1/5 and progresses.',
        limits=['Sensed combat outputs are not byte-held by the private writer; retained F12 authority and effective identity/Core/Team are held.',
                'Server captureObservation rejects nonauthored B226: serverPercent plateau is not a native capture timing oracle.',
                'No terminal completion or OwnerTeam observation.']))

    sys.path.insert(0, str(TOOLS))
    sys.path.append('/tmp/d1-visual-semantics-20261026/source/tools')
    from analyze_story_sensors import sensor_records
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits
    assert digest(ELF) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    messages, target_records = [], []
    for line in TRACE.read_bytes().splitlines(keepends=True):
        assert line.endswith(b'\n')
        row = json.loads(line)
        if row.get('id') != 9:
            continue
        raw = bytes.fromhex(row['payload_hex'])
        if len(raw) < 17 or int.from_bytes(raw[9:13], 'big') != 5:
            continue
        assert len(raw) == 17 + int.from_bytes(raw[13:17], 'big')
        records = sensor_records(raw[17:], True)['records']
        messages.append((row, raw[17:], records))
        for record in records:
            if record['key'] != '25211add' or (record['variant'], record['index']) not in ((4, 41), (33, 226)):
                continue
            entry = dict(frame=row['frame_order'], frame_ts=row.get('frame_ts'),
                         conn_index=row['conn_index'], original=record)
            if record['bits'] > 2:
                bits = Bits(bytes.fromhex(record['payload_hex']))
                entry['reset'] = bool(bits.u(1))
                entry['authority_present'] = bool(bits.u(1))
                if entry['authority_present']:
                    entry['native_authority'] = native.read(bits, 0x808007d9 if record['variant'] == 4 else 0x80800750)
                if record['variant'] == 4:
                    entry['sense_present'] = bool(bits.u(1))
                    if entry['sense_present']:
                        entry['sense_flags'] = [bits.u(1), bits.u(1)]
                        if bits.u(1):
                            entry['native_sense'] = native.read(bits, 0x80800387)
                        entry['sense_sequence'] = bits.u(32)
                assert bits.pos == record['bits'], (row['frame_order'], bits.pos, record['bits'])
                entry['consumed_bits'] = bits.pos
            target_records.append(entry)
    receipts, joins = [], []
    for path in sorted((RUN / 'case001').glob('CAPTURE_FILTER005-*.json')):
        receipt = json.loads(path.read_text())
        receipts.append(dict(**info(path), case_id=receipt['case_id'], status=receipt['status']))
        if receipt['status'] != 'written':
            continue
        for published in receipt['result']['rows']:
            body = base64.b64decode(published['Body'])
            found = [dict(frame=row['frame_order'], frame_ts=row.get('frame_ts'),
                          conn_index=row['conn_index'], records=records)
                     for row, original_body, records in messages if original_body == body]
            assert len(found) == 1, receipt['case_id']
            joins.append(dict(case_id=receipt['case_id'], request_sha256=receipt['request_sha256'],
                              body_sha256=hashlib.sha256(body).hexdigest(), **found[0]))
    assert len(joins) == 4
    frames = {row['case_id']: row['frame'] for row in joins}
    lo, hi = frames['CAPTURE_FILTER005-N-original-control'], frames['CAPTURE_FILTER005-C-original']
    measured = [dict(frame=row['frame_order'], conn_index=row['conn_index'], record=record)
                for row, body, records in messages if lo <= row['frame_order'] <= hi
                for record in records if record['variant'] in (4, 12, 33, 15)]
    decode = save('original-wire-records.json', dict(
        trace=info(TRACE), pristine_ELF_sha256=digest(ELF),
        target_records=target_records, whole_write_joins=joins,
        measured_family_4_12_33_15_scan=measured,
        authority_schemas={'4': '808007d9', '33': '80800750'},
        sense_schema={'4': '80800387', '33': None},
        limits='Full original record decode, not receipt re-encoding. Ordinary clock publications distinguished; serverPercent is not the native timing oracle.'))
    images = [info(RUN / 'case001' / name) for name in (
        'A-linked-one.png', 'B-linked-zero.png', 'C-linked-one-restored.png')]
    result = save('result.json', dict(
        status='completed scoped causal candidate; awaiting independent review',
        canonical_case='actors::go.bap.ObjectCaptureArgument.Filter',
        source_id='sym_e11ea2f075df22ac89fcf273',
        context=complete['context'], character_key=complete['character_key'], actual_team=complete['actual_team'],
        recipient='25211add:4:41', A='25211add:33:222', B='25211add:33:226',
        scaffold='B226 is a disclosed fixed PlayerInclude0/PlayerExclude1 set. A222 is authored PlayerInclude0. ObjectFilterArgument.Reference stays A222; no Operation or count claim.',
        claim='Sole capture Filter reference A/B/A changes visible Guardians Linked 1/0/1 with owned raw contact1 held, native effective mask 1/0/1 and exact A authority restoration.',
        native_summary=info(native_summary), original_wire_decode=info(decode), images=images,
        receipts=receipts, whole_write_frame_anchors=frames,
        primary_restoration='completed.json original equals final_authority; final native A222/raw1/effective1/rate5.',
        B_cleanup=complete['B_cleanup'],
        assists='Disclosed guarded player-only vitality scale100 before route; no refresh helper started, no enemy/state/progress writes.',
        setup='Known safe direct floor hop from actual004 contact pose, ordinary <=.18s pulse, original60s deploy deadline unchanged; real Ghost with18.483s left and fresh post-ack measured baseline.',
        OwnerTeam='Tooling-only: missing analyze_bap7b_capture import before observer/helper/ordinary input. No terminal or OwnerTeam result. Closed-data real F12 decode repair is recorded separately.',
        limitations=['Server captureObservation rejects B226; no serverPercent-derived native timing claim.',
                     'No lower/global filter policy, enum semantics, broader capture mode, combat immunity, earned completion or sensed-field control claim.',
                     'Brightness and weapon surface renderer artifacts are excluded.',
                     '001-004 remain setup-only; no negative Filter conclusion.']))
    paths = sorted(path for path in RUN.rglob('*') if path.is_file())
    paths += sorted(path for path in (ROOT / 'server/traces-capture-filter005').rglob('*') if path.is_file())
    paths += [ROOT / 'client/capture-filter005-original.mp4']
    for path in sorted(ROOT.joinpath('probe/requests').glob('CAPTURE_FILTER005-*.json')):
        paths.append(path)
    manifest = save('sealed-manifest.json', dict(
        status='immutable closed Filter005 originals', root=str(ROOT),
        canonical_case='actors::go.bap.ObjectCaptureArgument.Filter',
        source_id='sym_e11ea2f075df22ac89fcf273',
        result=info(result), artifacts=[info(path) for path in sorted(set(paths))],
        scope='Filter completed/restored. OwnerTeam import refusal is separate tooling-only. No further runtime for Filter.',
        manifest_self='This manifest is hashed by the separate compact local locator. No old manifest is rewritten.'))
    print(json.dumps(dict(manifest=info(manifest), result=info(result), native_samples=len(samples),
                          artifacts=len(set(paths)), frame_anchors=frames)))


if __name__ == '__main__':
    main()
