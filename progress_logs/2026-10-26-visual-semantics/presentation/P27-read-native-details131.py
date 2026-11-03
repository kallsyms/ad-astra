"""Read exact resource6 account link and selected-character details; no calls or writes."""

import argparse
import hashlib
import json
from pathlib import Path
import socket
import struct
import time

from rpcs3ctl import PineClient, ipc_socket_path


def process_start(pid):
    fields = Path(f"/proc/{pid}/stat").read_text().rsplit(")", 1)[1].split()
    command = Path(f"/proc/{pid}/cmdline").read_bytes().split(b"\0")[0]
    assert command.endswith(b"rpcs3"), "unexpected process executable"
    return int(fields[19])


def peer_pid(port):
    with socket.socket(socket.AF_UNIX, socket.SOCK_STREAM) as connection:
        connection.settimeout(2)
        connection.connect(str(ipc_socket_path(port)))
        return struct.unpack("3i", connection.getsockopt(socket.SOL_SOCKET, socket.SO_PEERCRED, 12))[0]


def raw(client, address, size):
    assert 0x10000 <= address <= 0xBFFFFFFF - size and 0 < size <= 4096
    return bytes(client.read_many([("read8", address + i) for i in range(size)]))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--key", type=lambda value: int(value, 16), required=True)
    parser.add_argument("--target-key", type=lambda value: int(value, 16), required=True)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--source-sha256", required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    assert not args.output.exists() and 0 < args.key < 1 << 64 and 0 < args.target_key < 1 << 64
    source = args.source.read_bytes()
    assert hashlib.sha256(source).hexdigest() == args.source_sha256
    proof = json.loads(source)
    assert proof["id"] == "P27-kind6-provider031"
    assert process_start(args.pid) == args.start_ticks and peer_pid(28012) == args.pid
    client = PineClient(28012, timeout=3)
    assert client.query_string("id") == "NPUB31202"
    uuid = client.query_string("uuid")
    assert client.status()["status"] == "running"
    for label in ("resource getter", "kind/class lookup"):
        span = next(row for row in proof["spans"] if row["label"] == label)
        assert raw(client, int(span["start"], 16), 16) == bytes.fromhex(span["raw_hex"])[:16]
    started = time.time()
    manager = client.read("read32", 0x01AD5FA4)
    assert 0x10000 <= manager <= 0xBFF00000
    descriptor_addresses = [manager + 0x49398 + 6 * 0x60 + slot * 0x10 for slot in (0, 1)]
    descriptors = [raw(client, address, 16) for address in descriptor_addresses]
    rows = []
    for descriptor, expected in zip(descriptors, ((0x157B8, 16, 0x808018DC), (0x157C8, 1000, 0x8080188A))):
        offset, count_word, stride, schema = struct.unpack(">4I", descriptor)
        count = struct.unpack(">h", struct.pack(">H", count_word & 0xFFFF))[0]
        assert (offset, count, stride, schema) == (expected[0], 1, expected[1], expected[2]), "registered descriptor changed"
        address = manager + 0x40A0 + offset
        rows.append((address, raw(client, address, stride)))
    link, details = rows[0][1], rows[1][1]
    link_key, target_key = struct.unpack(">QQ", link)
    assert link_key == args.key and target_key == args.target_key, "requested link not resident"
    assert int.from_bytes(details[:8], "big") == target_key, "target details not resident"
    members = []
    for index in range(20):
        row = details[8 + index * 48:8 + (index + 1) * 48]
        key = int.from_bytes(row[:8], "big")
        if key:
            name = row[10:44].decode("utf-16-be").split("\0", 1)[0]
            members.append({"index": index, "account_key": f"{key:016x}", "name": name})
    assert client.read("read32", 0x01AD5FA4) == manager
    assert [raw(client, address, 16) for address in descriptor_addresses] == descriptors
    assert [raw(client, address, len(body)) for address, body in rows] == [body for _, body in rows], "resource changed during non-atomic read"
    assert client.query_string("uuid") == uuid and peer_pid(28012) == args.pid
    assert process_start(args.pid) == args.start_ticks
    result = {"id": "P27-native-resource6-details131", "start_time_unix": started, "end_time_unix": time.time(),
              "pid": args.pid, "start_ticks": args.start_ticks, "uuid": uuid, "manager": f"{manager:08x}",
              "requested_key": f"{args.key:016x}", "target_key": f"{target_key:016x}", "members": members,
              "descriptors_hex": [body.hex() for body in descriptors],
              "native_rows": [{"address": f"{address:08x}", "hex": body.hex()} for address, body in rows],
              "source_sha256": args.source_sha256, "read_only": True,
              "limits": "Non-atomic bounded cache snapshot; UI instance and pixels require separate original frames."}
    with args.output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps({key: result[key] for key in ("id", "pid", "requested_key", "members", "read_only")}))


if __name__ == "__main__":
    main()
