"""Qualify the retained original selection call; disclose truncated polling."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import struct


def word(data, offset):
    return struct.unpack_from('>I', data, offset)[0]


def capture(hit, kind, offset):
    return next(c for c in hit['captures'] if c['kind'] == kind and c['offset'] == offset)


def qualify(base):
    log = base / 'client/static-selection-trace.log'
    text = log.read_text()
    assert 'Qd1TraceRemoveAll -> OK' in text
    assert text.count('Qd1TraceClearHits -> OK') == 1
    raw = next(line.split(' -> ', 1)[1] for line in text.splitlines()
               if line.startswith('Qd1TraceDump -> '))
    header, *blocks = raw.split('|hit,')
    counts = {int(k, 16): int(v) for k, v in re.findall(r'([0-9a-f]{8})=(\d+)', header)}
    hits = []
    for index, block in enumerate(blocks):
        parts = block.split(',')
        registers, captures = {}, []
        for value in parts[4:]:
            if value.startswith('r') and '=' in value:
                key, scalar = value.split('=', 1)
                if key[1:].isdigit():
                    registers[int(key[1:])] = int(scalar, 16)
            if value.startswith('cap='):
                match = re.fullmatch(r'cap=(abs|r\d+|p\d+)\+([0-9a-f]+)@([0-9a-f]+):([0-9a-f]*)', value)
                assert match, value
                kind, offset, address, data = match.groups()
                captures.append(dict(kind=kind, offset=int(offset, 16),
                                     address=int(address, 16), data=bytes.fromhex(data)))
        hits.append(dict(index=index, pc=int(parts[0], 16), thread=int(parts[1], 16),
                         registers=registers, captures=captures,
                         original_hit_sha256=hashlib.sha256(block.encode()).hexdigest()))
    total = sum(counts.values())
    assert 6 <= len(hits) <= total
    for pc in (0x3a9ad0, 0x3a9c00, 0x3a9c34, 0x3a9c54):
        assert counts[pc] == 1
    assert counts[0x3a9c4c] == 0
    call = hits[-6:]
    assert [h['pc'] for h in call] == [0x3a97a4, 0x3a97b4, 0x3a9ad0, 0x3a9c00, 0x3a9c34, 0x3a9c54]
    assert len({h['thread'] for h in call}) == 1
    entry = capture(call[0], 'r3', 0)
    repeated = capture(call[2], 'r4', 0)
    assert entry['address'] == repeated['address'] and entry['data'] == repeated['data']
    character = struct.unpack_from('>Q', entry['data'], 0x18)[0]
    datum = word(entry['data'], 0x4c)
    assert character == 0x200000000ef35ec8
    data_header = capture(call[1], 'r3', 0)
    data_base = word(data_header['data'], 4)
    record = data_base + (datum & 0xffff) * 0x2930
    fallback_address = record + 0x5d0
    for hit in call[2:]:
        assert hit['registers'][25] == record
        fallback = capture(hit, 'r25', 0x5d0)
        assert fallback['address'] == fallback_address
        assert word(fallback['data'], 0) == 0x811c9dc5
    # 3a9ad0 precedes the datum load at3a9adc: r30 still holds the row there.
    assert call[2]['registers'][30] == entry['address']
    for hit in call[3:]:
        assert hit['registers'][30] & 0xffffffff == datum
    compared, selected = call[4:]
    before = capture(compared, 'r1', 0x1c8)['data']
    after = capture(selected, 'r1', 0x1c8)['data']
    assert word(before, 8) == word(after, 8) == 0x73253222
    assert word(before, 12) == word(before, 20) == 32
    assert compared['registers'][3] == 0
    assert selected['registers'][31] == 1
    post = json.loads((base / 'client/postspawn-owned-native.json').read_text())
    assert post['character_key_hex'] == f'{character:016x}'
    assert post['native_player_datum'] == datum
    assert post['data_header'] == data_header['address'] and post['data_base'] == data_base
    assert post['getter_result'] == record + 0x50 and post['fallback_address'] == fallback_address
    assert post['native_player_row'] == entry['address']
    assert post['hardware_sha256'] == hashlib.sha256(entry['data'][8:16]).hexdigest()
    assert len({h['registers'][24] for h in call}) == 1
    player_handle = call[0]['registers'][24] & 0xffffffff
    assert post['native_player_roots'][1] + (player_handle & 8191) * 0x1b0 == entry['address']
    limits = [
        'Specific PPU Interpreter(static)/SPU LLVM source diagnostic, not gameplay acceptance.',
        'The global ring retained only its final suffix. Earlier polling entries were lost; no complete whole-trial trace claim.',
        'The six consecutive final hits retain the complete one selection call. Late-site counts are each one, and its fallback branch was not taken.',
        'Fallback storage is empty at this selection; this does not show a native fallback load or predict the generic landing after disabling the override.',
        'No slice mismatch/disable, alternate landing, source-field causal or visual scalar grade.',
        'Full raw trace remains private NAS; selected semantic values and original hit hashes are retained here.',
    ]
    return dict(
        status='qualified retained selection-call empty-fallback stop; no scalar intervention',
        trace_sha256=hashlib.sha256(log.read_bytes()).hexdigest(), trace_bytes=log.stat().st_size,
        counts={f'{pc:08x}': count for pc, count in counts.items()},
        total_hits_counted=total, retained_global_hits=len(hits),
        earlier_global_hits_not_retained=total-len(hits), complete_selected_call=True,
        selected_call_retained_indices=[h['index'] for h in call],
        thread=f"{call[0]['thread']:016x}", selected_character=f'{character:016x}',
        full_native_player_handle=f'{player_handle:08x}', full_native_player_datum=f'{datum:08x}',
        postspawn_owned_process=post['process'], postspawn_full_actor_owner=f"{post['owner']:08x}",
        entry_and_repeated_row_identical=True, hardware_hash_matches_postspawn=True,
        player_row=entry['address'], data_header=data_header['address'], data_base=data_base,
        native_computed_record_base=record, fallback_address=fallback_address,
        selection_time_fallback_storage='811c9dc5', F16_override_full_slice=32,
        native_Current=32, F16_group='73253222', slice_comparison_return=0,
        override_eligible=1, selected_effective_group='73253222', fallback_branch_hits=0,
        owned_feet=post['actor']['position'],
        selected_original_hit_hashes=[h['original_hit_sha256'] for h in call], limits=limits)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('evidence', type=Path)
    args = parser.parse_args()
    result = qualify(args.evidence)
    with (args.evidence / 'selection-time-result017.json').open('x') as stream:
        json.dump(result, stream, indent=2)
        stream.write('\n')
    print(json.dumps(result))


if __name__ == '__main__':
    main()
