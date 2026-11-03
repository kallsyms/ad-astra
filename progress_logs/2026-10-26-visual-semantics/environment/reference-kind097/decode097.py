"""Minimize two complete public hardware C15 Kind reports."""
import argparse
import hashlib
import importlib.util
import json
from pathlib import Path

HERE = Path(__file__).resolve().parent
BASE = HERE.parents[1]
REPO = BASE.parent.parent
spec = importlib.util.spec_from_file_location(
    'reference091', BASE / 'environment/reference-role091/decode091.py')
reference = importlib.util.module_from_spec(spec)
spec.loader.exec_module(reference)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    assert not args.output.exists()
    source = REPO / 'captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl'
    elf = REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf'
    assert hashlib.sha256(elf.read_bytes()).hexdigest() == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    native = reference.NativeSchemaReader(reference.ElfImageClient(elf, 0x10000))
    wanted = {886: (1, 24, 0), 45012: (9, 48, 1)}
    selected, digest = [], hashlib.sha256()
    connection = -1
    for line in source.open('rb'):
        digest.update(line)
        row = json.loads(line)
        if row.get('kind') == 'bap_connection':
            connection += 1
        frame = row.get('frame_order')
        if row.get('kind') != 'bap_frame' or frame not in wanted:
            continue
        expected_connection, index, kind = wanted[frame]
        if connection != expected_connection or row['id'] != 8 or row['direction'] != 'client_to_server':
            continue
        packet = bytes.fromhex(row['payload_hex'])
        if len(packet) != 34 or int.from_bytes(packet[9:13], 'big') != 0x15:
            continue
        assert int.from_bytes(packet[13:17], 'big') == 13
        assert packet[17:21] == bytes(4)
        value = reference.world_state(native, packet[21:].hex())
        assert value['consumed_bits'] == 101 and value['padding_bits'] == 3
        root = {field['offset']: field for field in value['native_fields']}
        assert not any(root[offset]['present'] for offset in ('0', '200', '208'))
        world = reference.active(value['native_fields'], 'b8')
        assert list(value['explicit_references']) == ['Requested']
        requested = value['explicit_references']['Requested']
        assert requested['Index'] == index and requested['Kind'] == kind
        for field in world:
            if field['offset'] in ('0', 'a0') and field['present']:
                assert not any(child['present'] for child in field['value'] if child['offset'] in ('e', '10'))
        selected.append(dict(frame=frame, time=row['frame_ts'], connection=connection,
            reported_kind=kind, reference=requested,
            complete_native=value,
            private_identity_peer_extra_and_transition_subtrees_absent=True))
    assert len(selected) == 2 and [row['reported_kind'] for row in selected] == [0, 1]
    result = dict(scope='Native-reported Kind0/1, interpreted only under the separately qualified normal-builder predicate path.',
        source=str(source.relative_to(REPO)), source_sha256=digest.hexdigest(),
        source_bytes=source.stat().st_size, records=selected,
        limits=['The complete reference has a required biased2-bit Kind at native+0c. Values-1/2 remain unqualified.',
                'No Mode, social-space, account visibility, JoinPolicy.Privacy or independent public-world gameplay semantics are inferred.',
                'No recorded execution of the source predicate or isolated received-authority intervention is claimed.'])
    args.output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(dict(output=str(args.output), sha256=hashlib.sha256(args.output.read_bytes()).hexdigest(), records=2)))


if __name__ == '__main__':
    main()
