"""Decode three complete public native C15 stage reports from one connection."""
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
    elf_digest = hashlib.sha256(elf.read_bytes()).hexdigest()
    assert elf_digest == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    native = reference.NativeSchemaReader(reference.ElfImageClient(elf, 0x10000))
    wanted = {45012: (13, 2), 45250: (2, 3), 45453: (2, 4)}
    selected = []
    connection = -1
    source_digest = hashlib.sha256()
    for line in source.open('rb'):
        source_digest.update(line)
        row = json.loads(line)
        if row.get('kind') == 'bap_connection':
            connection += 1
        if connection != 9 or row.get('kind') != 'bap_frame':
            continue
        frame = row.get('frame_order')
        if frame not in wanted or row['id'] != 8 or row['direction'] != 'client_to_server':
            continue
        packet = bytes.fromhex(row['payload_hex'])
        size, expected_stage = wanted[frame]
        # A hardware frame may coalesce a second, richer C15. Select exactly
        # the public body and require uniqueness below; never retain its peer.
        if len(packet) != 21 + size or int.from_bytes(packet[9:13], 'big') != 0x15:
            continue
        assert int.from_bytes(packet[13:17], 'big') == size
        assert packet[17:21] == bytes(4)
        value = reference.world_state(native, packet[21:].hex())
        root = {field['offset']: field for field in value['native_fields']}
        assert not any(root[offset]['present'] for offset in ('0', '200', '208'))
        assert root['b8']['present']
        world = {field['offset']: field for field in root['b8']['value']}
        assert world['142']['present']
        stage = world['142']['value'] - 1
        assert stage == expected_stage
        for offset in ('0', 'a0'):
            if world[offset]['present']:
                fields = {field['offset']: field for field in world[offset]['value']}
                assert not fields['e']['present'] and not fields['10']['present']
        if size == 2:
            assert [offset for offset, field in world.items() if field['present']] == ['142']
            assert value['consumed_bits'] == 13 and value['padding_bits'] == 3
        else:
            assert value['explicit_references']['Requested']['Index'] == 48
            assert value['explicit_references']['Requested']['Hash'] == 'a9276ae3'
            assert value['consumed_bits'] == 101 and value['padding_bits'] == 3
        selected.append(dict(frame=frame, time=row['frame_ts'], connection=connection,
            stage=stage, packet_sha256=hashlib.sha256(packet).hexdigest(),
            complete_native=value, private_identity_peer_and_transition_subtrees_absent=True))
    assert len(selected) == len(wanted)
    assert [row['frame'] for row in selected] == list(wanted)
    assert [row['stage'] for row in selected] == [2, 3, 4]
    value = dict(scope='Exact native-reported optional world-stage field; no isolated stage-control or numeric symbolic meaning.',
        source=str(source.relative_to(REPO)), source_sha256=source_digest.hexdigest(),
        source_bytes=source.stat().st_size, decoder_ELF_sha256=elf_digest,
        schemas={'root': '80800c56', 'world': '80800d9f', 'stage': 'optional signed byte +142, u3 with +1 wire bias'},
        records=selected,
        privacy='Only public13/2/2-byte native bodies are retained; service-token/header and private identity/peer data are excluded.',
        limits=['One hardware connection reports literal stages2,3,4. This does not name their individual client meanings.',
                'No universal readiness order, Ready66, incoming authority-control effect, scene/avatar or pixel causality.',
                'The adapter is qualified only for these reference-only bodies; richer authority subtrees remain separate.'])
    args.output.write_text(json.dumps(value, indent=2) + '\n')
    print(json.dumps(dict(output=str(args.output), sha256=hashlib.sha256(args.output.read_bytes()).hexdigest(), records=len(selected))))


if __name__ == '__main__':
    main()
