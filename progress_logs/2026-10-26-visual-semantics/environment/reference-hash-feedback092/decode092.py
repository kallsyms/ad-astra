"""Minimize two complete public hardware C15 reference-hash records."""
import hashlib
import importlib.util
import json
from pathlib import Path

HERE = Path(__file__).resolve().parent
BASE = HERE.parents[1]
REPO = BASE.parent.parent
spec = importlib.util.spec_from_file_location('reference091', BASE / 'environment/reference-role091/decode091.py')
reference = importlib.util.module_from_spec(spec)
spec.loader.exec_module(reference)


def main():
    source = REPO / 'captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl'
    elf = REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf'
    expected_elf = 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    assert hashlib.sha256(elf.read_bytes()).hexdigest() == expected_elf
    native = reference.NativeSchemaReader(reference.ElfImageClient(elf, 0x10000))
    wanted = {45012: (48, 'a9276ae3'), 56317: (88, '86308fe4')}
    selected = []
    connection = -1
    source_digest = hashlib.sha256()
    for line in source.open('rb'):
        source_digest.update(line)
        row = json.loads(line)
        if row.get('kind') == 'bap_connection':
            connection += 1
        if row.get('kind') != 'bap_frame' or row.get('frame_order') not in wanted:
            continue
        if row['id'] != 8 or row['direction'] != 'client_to_server':
            continue
        packet = bytes.fromhex(row['payload_hex'])
        # Hardware frame_order can contain coalesced BAP records. Select the
        # exact public13-byte C15 anchor used by the existing Go witness.
        if len(packet) != 34 or int.from_bytes(packet[9:13], 'big') != 0x15:
            continue
        assert int.from_bytes(packet[13:17], 'big') == len(packet) - 21
        assert packet[17:21] == bytes(4)
        value = reference.world_state(native, packet[21:].hex())
        assert value['consumed_bits'] == 101 and value['padding_bits'] == 3
        identity = next(field for field in value['native_fields'] if field['offset'] == '0')
        assert not identity['present']
        world = reference.active(value['native_fields'], 'b8')
        for item in world:
            if item['offset'] in ('0', 'a0') and item['present']:
                assert not any(field['present'] for field in item['value'] if field['offset'] == '10')
        assert list(value['explicit_references']) == ['Requested']
        requested = value['explicit_references']['Requested']
        index, expected_hash = wanted[row['frame_order']]
        assert requested['Ordinal'] == requested['Index'] == index
        assert requested['Hash'] == expected_hash
        selected.append(dict(frame=row['frame_order'], time=row['frame_ts'],
            connection=row.get('conn_index', connection), packet_sha256=hashlib.sha256(packet).hexdigest(),
            complete_native=value, private_identity_and_peer_subtrees_absent=True))
    assert len(selected) == 2 and {row['frame'] for row in selected} == set(wanted)
    value = dict(scope='Native-reported reference-hash identity, exact two preselected hardware packets; no new corpus or runtime trial.',
        source=str(source.relative_to(REPO)), source_sha256=source_digest.hexdigest(),
        source_bytes=source.stat().st_size, decoder_ELF_sha256=expected_elf,
        schemas={'root': '80800c56', 'world': '80800d9f', 'reference': '80800d82',
                 'hash': 'mandatory uint32 +4 inside an explicitly present reference'},
        records=selected,
        privacy='Only public13-byte native bodies are retained. Selected-account token/header, identity and peer data are excluded.',
        limits=['No retail connection-name label or hash algorithm from FNV dictionary preimages.',
                'No Kind/Mode grade, input legality, scene/position/spawn causation, S0b control effect or arbitrary alternate hash sweep.',
                'This declares native-reported feedback through bubbleReference.Hash; other declaring types and received-authority effects stay separate.'])
    output = HERE / 'native-hardware092.json'
    assert not output.exists()
    output.write_text(json.dumps(value, indent=2) + '\n')
    print(json.dumps(dict(output=str(output), sha256=hashlib.sha256(output.read_bytes()).hexdigest(),
                         frames=[row['frame'] for row in selected])))


if __name__ == '__main__':
    main()
