"""Read the exact owned primary admission and current player; never write memory."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import sys

sys.path[:0] = ['/run/entry', '/run/tools']
from decode_bap_schema_bits import ElfImageClient
from decode_service_select import decode_service_select
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits


def primary(trace, native):
    requests = {}
    services = {}
    for line in trace.read_text().splitlines():
        row = json.loads(line)
        if row.get('kind') != 'bap_frame':
            continue
        packet = bytes.fromhex(row['payload_hex'])
        connection = row['conn_index']
        if row['direction'] == 'client_to_server' and row['id'] == 6:
            value = decode_service_select(packet)
            if value['host_header']['unknown_08'] == 0:
                assert value['descriptor']['resolved_activity_index'] == 272
                requests[connection] = row['frame_order']
        elif connection in requests and row['direction'] == 'server_to_client' and row['id'] == 7:
            assert packet[0] == 0
            match = re.search(rb'ad-astra@(activity-[0-9a-f-]+)@tiger.service', packet)
            assert match is not None
            services[connection] = (match.group(1).decode(), packet[3:11], row['frame_order'])
        elif connection in services and row['direction'] == 'client_to_server' and row['id'] == 8:
            if len(packet) < 21 or int.from_bytes(packet[9:13], 'big') != 3:
                continue
            assert len(packet) == 21 + int.from_bytes(packet[13:17], 'big')
            session, token, service_frame = services[connection]
            assert packet[:8] == token
            bits = Bits(packet[21:])
            fields = native.read(bits, 0x80800E98)
            count = bits.pos
            padding = len(bits.data) * 8 - count
            assert 0 <= padding <= 7 and bits.u(padding) == 0
            identity = fields[2]['value']
            assert identity[2]['value'] == 0x400000000ABAD13F
            assert identity[3]['value'] == 0x2000000011F35EC8
            assert fields[1]['value'] == int.from_bytes(token, 'big')
            return dict(session_id=session, connection=connection, request_frame=requests[connection],
                        service_frame=service_frame, join_frame=row['frame_order'],
                        C03_bits=count, C03_sha256=hashlib.sha256(packet[21:]).hexdigest())
    raise RuntimeError('no complete owned primary C06/C07/C03 admission')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--trace', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    parser.add_argument('--binding-only', action='store_true')
    args = parser.parse_args()
    assert not args.output.exists()
    boot = Path('/run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf')
    native = NativeSchemaReader(ElfImageClient(boot, 0x10000))
    result = primary(args.trace, native)
    if not args.binding_only:
        from rpcs3ctl import PineClient
        from rpcs3_assist_probe import player_snapshot, process_identity
        from rpcs3_memory import discover_physics_component, physics_snapshot
        client = PineClient(28012)
        actor, owner = player_snapshot(client)
        component = discover_physics_component(client, actor)
        physics = physics_snapshot(client, actor, component)
        assert physics['owner'] == owner
        result.update(process=list(process_identity()), owner=owner,
                      physics_component=component, actor=actor, physics=physics)
    result['binding_only'] = args.binding_only
    args.output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps({key: result[key] for key in ('session_id', 'connection', 'binding_only')}))


if __name__ == '__main__':
    main()
