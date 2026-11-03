#!/usr/bin/env python3
"""Reproduce the closed twelve-phase proof from original wire and native rows.

This does not import the live caller, its matrix, or its cached decoded result.
It uses the retained pristine-descriptor decoder and original packet boundaries.
"""
import argparse
import copy
import hashlib
import json
from pathlib import Path
import struct
import sys


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def load_rows(path):
    return [json.loads(line) for line in path.read_text().splitlines()]


def held_authority(tree):
    tree = copy.deepcopy(tree)
    found = []
    def walk(value):
        if isinstance(value, dict):
            if value.get('handle') == '8080279a':
                found.append(value)
            for child in value.values():
                walk(child)
        elif isinstance(value, list):
            for child in value:
                walk(child)
    walk(tree)
    assert len(found) == 1
    found[0]['fields'] = []
    return tree


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--ram', type=Path, required=True)
    p.add_argument('--output', type=Path)
    p.add_argument('--compare', type=Path)
    args = p.parse_args()
    sys.path.insert(0, str(args.ram / 'tools'))
    from analyze_story_sensors import sensor_records
    from decode_record009 import RecordDecoder
    from prepare_context110 import decode_connection

    evidence = args.ram / 'evidence'
    block = evidence / 'channels-actual112'
    trace = evidence / 'server/traces/decrypted_bap.jsonl'
    sample_file = block / 'samples.jsonl'
    elf = args.ram / 'EBOOT.ca.elf'
    proof_file = evidence / 'context112-final-proof.json'
    proof = json.loads(proof_file.read_text())
    rows = load_rows(trace)
    decoder = RecordDecoder(elf)
    c03 = decode_connection(rows, proof['activity_connection'], elf)
    assert c03 == proof['c03']
    assert all(proof[k] for k in ('digital_advanced', 'analog_advanced',
                                'combined_advanced', 'displacement_verified',
                                'original_traffic_fresh'))
    assert proof['input_original']['feedback_before']['age_available'] is False

    frames = []
    receipts = []
    decoded = []
    for step in range(1, 13):
        receipt_path = block / ('ACTORS-F4-CHANNELS-actual112-' + str(step) + '.receipt.json')
        receipt = json.loads(receipt_path.read_text())
        request_path = receipt_path.with_name(receipt_path.name.replace('.receipt.', '.request.'))
        assert receipt['request_sha256'] == sha(request_path)
        original_request = json.loads(request_path.read_text())
        normalized_request = dict(field='', value=None, setup_state=None, parameters=None)
        normalized_request.update(original_request)
        assert normalized_request == receipt['request']
        assert receipt['status'] == 'written'
        assert receipt['binary_sha256'] == proof['binary_sha256']
        assert receipt['source_digest'] == proof['source_digest']
        assert receipt['finished_unix_milli'] <= receipt['request']['deadline_unix_milli']
        matches = []
        for row in rows:
            if (row.get('kind') != 'bap_frame' or row.get('conn_index') != proof['activity_connection']
                    or row.get('direction') != 'server_to_client' or row.get('id') != 9):
                continue
            raw = bytes.fromhex(row['payload_hex'])
            if len(raw) < 17 or int.from_bytes(raw[9:13], 'big') != 5:
                continue
            assert len(raw) == 17 + int.from_bytes(raw[13:17], 'big')
            parsed = sensor_records(raw[17:], include_payload=True)
            result = receipt['result']
            if (parsed['epoch'], parsed['sequence']) != (result['epoch'], result['sensor_sequence_after']):
                continue
            target = [r for r in parsed['records']
                      if (r['key'], r['variant'], r['index']) == ('9d6d5f70', 4, 46)]
            assert len(target) == 1
            matches.append((row, target[0]))
        assert len(matches) == 1
        row, record = matches[0]
        assert row['frame_ts'] * 1000 <= receipt['request']['deadline_unix_milli']
        frames.append(row)
        receipts.append(receipt)
        decoded.append(decoder.decode(record))
    outer = held_authority(decoded[0]['authority'])
    assert all(held_authority(d['authority']) == outer for d in decoded)

    source_rows = load_rows(sample_file)
    samples = [r for r in source_rows if r['status'] == 'sample']
    refused = [r for r in source_rows if r['status'] != 'sample']
    binding = json.loads((evidence / 'context112/binding.json').read_text())
    first = samples[0]
    fixed = (first['physical']['handle'], first['physical']['owner'],
             first['physical']['callbacks'], first['physical']['external_device_handle'])
    assert fixed[:2] == (binding['physical_handle'], binding['owner'])
    assert fixed[2] == [0xffffffff, 0] * 4 and fixed[3] == 0xffffffff
    for r in samples:
        physical = r['physical']
        assert r['qualified'] and r['memory_writes'] == 0 and r['inputs_sent'] == 0
        assert physical['applicable']
        assert (physical['handle'], physical['owner'], physical['callbacks'],
                physical['external_device_handle']) == fixed
        assert r['player']['identity'] == [proof['pid'], proof['start_ticks'], proof['guardian'], 8]
        assert physical['prefix'][:3] == [0x80cc0f04, 0x4b4, 0x808025e3]
        assert physical['prefix'][5] == fixed[0] and physical['prefix'][7] == fixed[1]
        for channel, after in zip(physical['channels'], physical['channel_after_raw']):
            raw = channel['raw']
            values = [struct.unpack('>f', value.to_bytes(4, 'big'))[0] for value in raw[:2]]
            assert values == [channel['current'], channel['target']]
            assert raw[2:] == [channel['revision'], channel['immediate_revision']]
            assert raw[1:] == after[1:]

    # Independent literal experiment contract: R, incoming I and target for the
    # treated channel. The other channel and channel2 are explicitly held.
    treatments = [(2, 0, 1), (2, 0, 0), (3, 0, 0), (4, 0, 1), (5, 1, 0), (6, 0, 1),
                  (2, 0, 0), (2, 0, 1), (3, 0, 1), (4, 0, 0), (5, 1, 1), (6, 0, 0)]
    wire = [[1, 0, 1], [1, 0, 0], [1, 0, 1]]
    applied = copy.deepcopy(wire)
    summary = []
    for n, (revision, immediate, target) in enumerate(treatments):
        channel = n // 6
        phase = n % 6
        old_target = applied[channel][2]
        wire[channel] = [revision, immediate, target]
        wanted_wire = [dict(revision=r, immediate_revision=i, target=t) for r, i, t in wire]
        assert decoded[n]['channels'] == wanted_wire
        committed = receipts[n]['result']['committed']['arguments'][0]['fields']
        assert [committed['field' + str(i)] for i in range(9)] == sum(wire, [])
        if phase != 1:  # Equal R changes the received target but is not admitted.
            applied[channel] = [revision, max(applied[channel][1], immediate), target]
        end = frames[n + 1]['frame_ts'] if n < 11 else samples[-1]['read_end_unix'] + .001
        window = [r for r in samples if frames[n]['frame_ts'] <= r['read_start_unix'] < end]
        matching = [r for r in window if all(
            [c['revision'], c['immediate_revision'], c['target']] == want
            for c, want in zip(r['physical']['channels'], applied))]
        assert matching
        for c, want in zip(matching[-1]['physical']['channels'], applied):
            assert abs(c['current'] - want[2]) < 1e-5
        currents = [r['physical']['channels'][channel]['current'] for r in matching]
        if phase in (2, 3, 5):
            assert any(0 < value < 1 for value in currents)
        if phase == 1:
            assert all(value == old_target for value in currents)
        if phase == 4:
            assert all(value == target for value in currents)
        assert matching[-1]['native_ticks'][-1] > matching[0]['native_ticks'][0]
        summary.append(dict(step=n + 1, channel=channel, received=wire[channel].copy(),
                            applied=copy.deepcopy(applied), original_frame=frames[n]['frame_order'],
                            original_envelope_sha256=hashlib.sha256(bytes.fromhex(frames[n]['payload_hex'])).hexdigest(),
                            native_samples=len(matching), first_current=currents[0], last_current=currents[-1],
                            intermediate_count=sum(0 < v < 1 for v in currents),
                            first_read=matching[0]['read_start_unix'], last_read=matching[-1]['read_end_unix']))
    assert applied == [[6, 1, 1], [6, 1, 0], [1, 0, 1]]
    report = dict(status='reproduced_original_wire_and_native', phases=summary,
                  c03=c03, qualified_native_samples=len(samples),
                  unqualified_read_count=len(refused), unqualified_reasons=sorted(set(r.get('error', '') for r in refused)),
                  callback_words=fixed[2], external_device_handle=fixed[3],
                  final_applied=applied, pixel_verification=False,
                  limit='Native quantitative role only. Targets/current restored; positive applied counters remain advanced.',
                  input_age_unavailable=True,
                  pins={name: sha(path) for name, path in [('trace', trace), ('samples', sample_file),
                        ('native_elf', elf), ('context', proof_file), ('caller_result', block / 'result110.json')]})
    rendered = json.dumps(report, indent=2, sort_keys=True) + '\n'
    if args.compare:
        assert args.compare.read_text() == rendered
    if args.output:
        with args.output.open('x') as stream:
            stream.write(rendered)
    print(json.dumps(dict(status=report['status'], phases=12, samples=len(samples),
                          proof_sha256=hashlib.sha256(rendered.encode()).hexdigest())))


if __name__ == '__main__':
    main()
