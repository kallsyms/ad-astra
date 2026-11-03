"""Observe the exact owned P12 HUD wrapper and interface dispatch, without calls or writes."""

import argparse
import json
import math
from pathlib import Path
import socket
import struct
import time

from rpcs3ctl import PineClient, ipc_socket_path
from rpcs3_vitality_assist import UUID, OFFSETS, component_is_current, inspect


ABSENT = 0xFFFFFFFF
POOL = 0x01A21CB0
CODE = {0x00733300: 0x839A25BC, 0x00733340: 0x4BBA89C5,
        0x00292690: 0x80C500E8, 0x00292694: 0x80A500EC,
        0x002DB10C: 0xC0250010, 0x002DB13C: 0xC0250024}


def pointer(address, size=4):
    if address & 3 or not 0x10000 <= address <= 0xC0000000 - size:
        raise ValueError("unaligned/out-of-range native pointer")
    return address


def process_guard(pid, start_ticks):
    proc = Path(f"/proc/{pid}")
    if (int((proc / "stat").read_text().rsplit(")", 1)[1].split()[19]) != start_ticks
            or not (proc / "cmdline").read_bytes().split(b"\0")[0].endswith(b"rpcs3")):
        raise ValueError("native process lifetime changed")
    with socket.socket(socket.AF_UNIX, socket.SOCK_STREAM) as connection:
        connection.settimeout(2)
        connection.connect(str(ipc_socket_path(28012)))
        peer = struct.unpack("3i", connection.getsockopt(socket.SOL_SOCKET, socket.SO_PEERCRED, 12))[0]
    if peer != pid:
        raise ValueError("PINE belongs to another process")


class Read:
    def __init__(self, client):
        self.client = client
        self.deadline = time.monotonic() + 10
        self.bytes = 0
        self.retained = {}

    def words(self, address, count=1):
        pointer(address, 4 * count)
        if not 1 <= count <= 256 or time.monotonic() >= self.deadline:
            raise ValueError("read extent/deadline exceeded")
        self.bytes += count * 4
        if self.bytes > 32768:
            raise ValueError("read byte bound exceeded")
        values = self.client.read_many([("read32", address + 4 * i) for i in range(count)])
        if len(values) != count:
            raise ValueError("incomplete native read")
        for i, value in enumerate(values):
            location = address + 4 * i
            if location in self.retained and self.retained[location] != value:
                raise ValueError("native source changed during sample")
            self.retained[location] = value
        return values

    def word(self, address):
        return self.words(address)[0]

    def recheck(self):
        items = sorted(self.retained.items())
        for offset in range(0, len(items), 256):
            batch = items[offset:offset + 256]
            if time.monotonic() >= self.deadline:
                raise ValueError("final reread deadline exceeded")
            actual = self.client.read_many([("read32", address) for address, _ in batch])
            self.bytes += 4 * len(batch)
            if actual != [value for _, value in batch] or self.bytes > 32768:
                raise ValueError("native metadata changed during final reread")


def resource(read, handle):
    """Exact signed bank/unsigned compaction arithmetic, reused from P05/P15."""
    if handle == ABSENT:
        raise ValueError("absent interface resource")
    tables = pointer(read.word(pointer(read.word(0x01896D50))))
    shifted = (handle if handle < 0x80000000 else handle - 0x100000000) >> 13
    bank = shifted & (((shifted & ABSENT) >> 18) | 0x3FF)
    table = pointer(tables + bank * 64, 64)
    data = pointer(read.word(table + 0x10))
    stride, mask = read.word(table + 0x30), read.word(table + 0x34)
    if not 0 < stride <= 1 << 20:
        raise ValueError("invalid resource slot spacing")
    slot = pointer(data + (handle & 0x1FFF) * stride, 12)
    indirect = read.word(slot + 8)
    return {"handle": handle, "table": table, "slot": slot,
            "resolved": pointer((slot - (indirect & mask)) & ABSENT)}


def object_token(pool_identity, counter, index):
    # Native00108b00..38; the object's own pool supplies both identity and counter.
    if pool_identity & 0x40000000:
        return 0x80000000 | ((counter & 7) << 27) | ((pool_identity & 0x3FFF) << 13) | index
    return ((counter & 0xFF) << 23) | ((pool_identity & 0x3FF) << 13) | index


def hud_object(read, handle):
    if handle == ABSENT:
        raise ValueError("owned player has no HUD component")
    # Retain only source-relevant fixed metadata; unrelated allocation counts may advance.
    fields = {offset: read.word(POOL + offset) for offset in (8, 12, 16, 24, 28, 32, 36, 48)}
    if [fields[o] for o in (12, 16, 24, 28, 32, 36)] != [24, 8192, 4, 24, ABSENT, ABSENT]:
        raise ValueError("fixed native object pool layout changed")
    slot = pointer(fields[8] + (handle & 0x1FFF) * 24, 24)
    counter = read.word(slot + fields[24])
    if object_token(fields[48], counter & fields[32], handle & 0x1FFF) != handle:
        raise ValueError("owned HUD object generation changed")
    indirect = read.word(slot + 8)
    address = pointer((slot - (indirect & fields[36])) & ABSENT, 0x260)
    # A root's runtime+14 is export data, not a universal token. Only own-pool generation is used.
    return {"handle": handle, "slot": slot, "counter": counter,
            "pool_fields": fields, "address": address, "prefix": read.words(address, 8)}


def snapshot(client, args, diagnostic):
    diagnostic["stage"] = "process_and_game"
    process_guard(args.pid, args.start_ticks)
    if (client.query_string("id") != "NPUB31202" or client.query_string("uuid") != UUID
            or client.status()["status"] != "running"):
        raise ValueError("wrong game/build/lifecycle")
    read = Read(client)
    diagnostic["stage"] = "native_source_code"
    diagnostic["retained_words"] = read.retained
    for address, expected in CODE.items():
        if read.word(address) != expected:
            raise ValueError("native source instruction changed")
    # This is the existing exact player-owned vitality lookup, not a new HUD heap scan.
    diagnostic["stage"] = "owned_vitality"
    owned = inspect(client)
    diagnostic["owned_vitality"] = {k: owned[k] for k in ("pid", "owner", "component", "limits")}
    if owned["pid"] != args.pid or owned["owner"] != args.owner:
        raise ValueError("owned vitality/player differs from controller qualification")
    diagnostic["stage"] = "native_player_row"
    mapping, players, stride, local = [read.word(a) for a in (0x01A1D714, 0x01A1D728, 0x01A1D72C, 0x01B294F0)]
    if stride != 0x1B0:
        raise ValueError("native player row stride changed")
    handles = read.words(pointer(mapping + 8), 20)
    matches = [i for i, value in enumerate(handles) if value == args.owner]
    if len(matches) != 1 or matches[0] >= 16:
        raise ValueError("no unique owned native player row")
    row = pointer(players + matches[0] * stride, stride)
    character_words = read.words(row + 0x18, 2)
    if ((character_words[0] << 32) | character_words[1]) != args.character:
        raise ValueError("selected character differs")
    datum = read.word(row + 0x4C)
    if datum == ABSENT or read.word(pointer(local + 0xCC)) != datum:
        raise ValueError("full local player datum differs")
    unit_root = pointer(read.word(0x01B29450))
    units = pointer(read.word(unit_root + 4))
    unit = pointer(units + (datum & 0xFFFF) * 0x2930, 0x25C0)
    diagnostic.update(player_row=row, player_datum=datum, unit_row=unit)
    diagnostic["stage"] = "owned_HUD_object"
    hud = hud_object(read, read.word(unit + 0x25BC))
    diagnostic["hud"] = hud
    if hud["prefix"][7] != args.owner:
        raise ValueError("HUD wrapper owner differs")
    pair = read.words(hud["address"] + 0x250, 4)
    diagnostic["stage"] = "interface_resources"
    diagnostic["pair"] = pair
    descriptor, body = resource(read, pair[0]), resource(read, pair[1])
    diagnostic.update(descriptor=descriptor, body=body)
    diagnostic["stage"] = "interface_dispatch"
    interface = pointer((descriptor["resolved"] + read.word(descriptor["resolved"] + 0x10)) & ABSENT, 0xF0)
    method, adjustment = read.words(interface + 0xE8, 2)
    receiver = pointer((body["resolved"] + pair[2] + adjustment) & ABSENT)
    opd = method
    if method & 1:
        vtable = pointer(read.word(receiver))
        opd = read.word(pointer((vtable + method - 1) & ABSENT))
    opd = pointer(opd, 8)
    entry, toc = read.words(opd, 2)
    pointer(entry, 16)
    code = read.words(entry, 4)
    diagnostic["stage"] = "owned_source_limits"
    limits = read.words(owned["component"] + OFFSETS[0], 2) + read.words(owned["component"] + OFFSETS[2], 2)
    floats = [struct.unpack(">f", struct.pack(">I", value))[0] for value in limits]
    if floats != owned["limits"] or not all(math.isfinite(v) and v > 0 for v in floats):
        raise ValueError("owned maximum-source baseline changed")
    diagnostic.update(player_row=row, player_datum=datum, unit_row=unit, pair=pair,
                      descriptor=descriptor, body=body, interface=interface, method=method,
                      adjustment=adjustment, receiver=receiver, opd=opd, entry=entry, toc=toc,
                      entry_words=code, body_equals_owned_vitality=body["resolved"] == owned["component"],
                      receiver_equals_owned_vitality=receiver == owned["component"])
    diagnostic["stage"] = "final_recheck"
    read.recheck()
    if not component_is_current(client, owned["component"]):
        raise ValueError("owned vitality component retired")
    if client.read("read32", owned["actor"]["address"] - 0x90 + 0xC) != args.owner:
        raise ValueError("owned actor changed")
    process_guard(args.pid, args.start_ticks)
    if client.query_string("uuid") != UUID or client.status()["status"] != "running":
        raise ValueError("game lifecycle changed")
    diagnostic.update(bytes_read=read.bytes, read_only=True, guest_calls=0,
                      stage="complete",
                      limits="Non-atomic dispatch observation; no getter invocation, maximum effect or bar binding claim.")
    return diagnostic


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--owner", type=lambda s: int(s, 0), required=True)
    parser.add_argument("--character", type=lambda s: int(s, 16), required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if args.output.exists() or args.pid <= 0 or args.start_ticks <= 0:
        parser.error("new exclusive output and positive process qualification required")
    result = {"id": "P12-direct-owned-wrapper-read192", "start_time_unix": time.time(),
              "pid": args.pid, "start_ticks": args.start_ticks, "owner": args.owner}
    try:
        snapshot(PineClient(28012, timeout=3), args, result)
        result["status"] = "qualified_read_only_dispatch"
    except Exception as error:
        result.update(status="refused", error=f"{type(error).__name__}: {error}")
    result["end_time_unix"] = time.time()
    with args.output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps({k: result[k] for k in ("id", "status", "pid", "owner")}))
    return 0 if result["status"] == "qualified_read_only_dispatch" else 2


if __name__ == "__main__":
    raise SystemExit(main())
