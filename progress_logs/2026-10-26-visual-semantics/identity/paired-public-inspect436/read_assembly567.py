"""Qualify keyed type1 link, fixed equipment references and item rows; read-only."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import struct
import time

import read_profile486 as profile

ASSEMBLY_SOURCE = "778318c72f3cde28336489b1d375693b9035d129438c59e1ba1346c8fef1ee43"
MANAGER_SOURCE = "25ccb8a90c81954ffd055f1b141cd190a2fc83d596327fea24cd5cbbfaa0cbab"
PAYLOAD_SOURCE = "e5e2d88dd3c04055bb26d37d14967cd4c65d48306a8648a2947c4bfef843a166"
REFERENCE_SOURCE = "2fb2063d40f44ccad48133867159c783cda47c14f92f5d3b1ed095de4a3136e7"
profile.cache.MAX_READ_BYTES = 32768


def source_guards(reader, sources):
    profile.source_guards(reader, sources["profile"], sources["manager"])
    span = next(row for row in sources["assembly"]["spans"]
                if row["role"] == "kind1_link_required")
    start, raw = int(span["start"], 16), bytes.fromhex(span["raw_hex"])
    words = reader.many([("read32", address)
                         for address in range(start, start + len(raw), 4)])
    if b"".join(struct.pack(">I", word) for word in words) != raw:
        raise RuntimeError("native link prerequisite code differs")
    for span in sources["payload"]["spans"] + sources["reference"]["spans"]:
        start, raw = int(span["start"], 16), bytes.fromhex(span["raw_hex"])
        words = reader.many([("read32", address)
                             for address in range(start, start + len(raw), 4)])
        if b"".join(struct.pack(">I", word) for word in words) != raw:
            raise RuntimeError("native equipped/key schema differs")


def table(reader, manager, slot, stride, schema):
    descriptor = manager + 0x49398 + 0x60 + slot * 0x10
    locations = [("read32", descriptor + index) for index in range(0, 16, 4)]
    header = reader.many(locations)
    offset, count_word, actual_stride, actual_schema = header
    count = struct.unpack(">h", struct.pack(">H", count_word & 0xFFFF))[0]
    reader.descriptor_observations.append(dict(
        manager=manager, descriptor=descriptor, descriptor_words=header))
    if (offset == 0xFFFFFFFF or not 1 <= count <= 64
            or actual_stride != stride or actual_schema != schema):
        raise RuntimeError(f"type1 class{slot} descriptor differs")
    rows = (manager + 0x40A0 + offset) & 0xFFFFFFFF
    profile.cache.address(rows, count * stride, 8)
    key_locations = [("read64", rows + index * stride) for index in range(count)]
    return dict(slot=slot, descriptor=descriptor, header=header,
                locations=locations, rows=rows, stride=stride,
                key_locations=key_locations, keys=reader.many(key_locations))


def row(reader, current_table, key):
    matches = [index for index, actual in enumerate(current_table["keys"])
               if actual == key]
    if len(matches) != 1:
        raise RuntimeError(f"type1 class{current_table['slot']} key is not unique")
    address = current_table["rows"] + matches[0] * current_table["stride"]
    raw = b"".join(struct.pack(">I", word) for word in reader.many([
        ("read32", address + index)
        for index in range(0, current_table["stride"], 4)]))
    if struct.unpack_from(">Q", raw)[0] != key:
        raise RuntimeError("keyed native row changed during read")
    return dict(address=address, key=f"{key:016x}", raw_hex=raw.hex())


def snapshot(reader, parent_key, target_key):
    manager = reader.word(0x01AD5FA4)
    profile.cache.address(manager, 0x49478, 4)
    link_table = table(reader, manager, 0, 0x800, 0x8080191C)
    link = row(reader, link_table, parent_key)
    if struct.unpack_from(">Q", bytes.fromhex(link["raw_hex"]), 8)[0] != target_key:
        raise RuntimeError("keyed link does not target the expected selected character")
    profile_table = table(reader, manager, 1, 0x1438, 0x808017A5)
    character = row(reader, profile_table, target_key)
    raw = bytes.fromhex(character["raw_hex"])
    equipped = list(struct.unpack_from(">20Q", raw, 0xAB0))
    nonzero = [key for key in equipped if key]
    if not nonzero or len(set(nonzero)) != len(nonzero):
        raise RuntimeError("trial requires a nonempty unique equipped-key set")
    references = []
    for index, key in enumerate(equipped):
        offset = 0x830 + index * 0x20
        kind = struct.unpack_from(">h", raw, offset)[0]
        reference_key = struct.unpack_from(">Q", raw, offset + 8)[0]
        if reference_key != key or (key == 0 and kind != -1) or (key != 0 and kind < 0):
            raise RuntimeError("indexed equipment reference differs from its equipment slot")
        references.append(dict(index=index, address=character["address"] + offset,
                               kind=kind, key=f"{key:016x}"))
    item_table = table(reader, manager, 3, 0xA8, 0x80801732)
    items = [row(reader, item_table, key) for key in nonzero]
    kinds = {reference["key"]: reference["kind"] for reference in references if int(reference["key"], 16)}
    for item in items:
        if struct.unpack_from(">h", bytes.fromhex(item["raw_hex"]), 0x24)[0] != kinds[item["key"]]:
            raise RuntimeError("indexed reference and runtime item kind differ")
    if b"".join(struct.pack(">I", word) for word in reader.many([
            ("read32", character["address"] + offset)
            for offset in range(0x830, 0xAB0, 4)])) != raw[0x830:0xAB0]:
        raise RuntimeError("indexed reference array changed after item reads")
    tables = [link_table, profile_table, item_table]
    # Fence all three tables after the final item read. A table's registration
    # or count alone never authorizes a claim about initialized keyed payloads.
    for current in tables:
        if (reader.many(current["key_locations"]) != current["keys"]
                or reader.many(current["locations"]) != current["header"]):
            raise RuntimeError("native table/key array changed after payload reads")
    critical = [("read64", link["address"]), ("read64", link["address"] + 8),
                ("read64", character["address"])]
    critical.extend(("read64", character["address"] + 0xAB0 + index * 8)
                    for index in range(20))
    if reader.many(critical) != [parent_key, target_key, target_key, *equipped]:
        raise RuntimeError("link target or equipped references changed after item reads")
    if reader.word(0x01AD5FA4) != manager:
        raise RuntimeError("native resource manager changed after payload reads")
    return dict(manager=manager, link=link, profile=character, items=items,
                equipped_keys=[f"{key:016x}" for key in equipped],
                indexed_references=references,
                identity_bytes=list(raw[8:11]),
                integer_level=struct.unpack_from(">i", raw, 0xB60)[0],
                light=struct.unpack_from(">f", raw, 0xB6C)[0],
                tables=[dict(slot=value["slot"], descriptor=value["descriptor"],
                             header=value["header"], rows=value["rows"],
                             keys=[f"{key:016x}" for key in value["keys"]])
                        for value in tables])


def observe(client, sources, ownership, parent_key, target_key):
    ownership()
    reader = profile.cache.Reader(client, seconds=4)
    source_guards(reader, sources)
    first = snapshot(reader, parent_key, target_key)
    second = snapshot(reader, parent_key, target_key)
    source_guards(reader, sources)
    ownership()
    if first != second:
        raise RuntimeError("keyed assembly payload set changed across complete observations")
    return dict(status="observed", native=second, guest_read_bytes=reader.bytes,
                limits="Non-atomic received keyed payloads only. Supplied parent key must join the actual C0c request separately; no sampled preview input/PC, assembly, spinner cause or render claim.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--parent-key", type=lambda value: int(value, 16), required=True)
    parser.add_argument("--target-key", type=lambda value: int(value, 16), required=True)
    parser.add_argument("--profile-source", type=Path, required=True)
    parser.add_argument("--manager-source", type=Path, required=True)
    parser.add_argument("--assembly-source", type=Path, required=True)
    parser.add_argument("--payload-source", type=Path, required=True)
    parser.add_argument("--reference-source", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if (args.pid <= 0 or args.start_ticks <= 0
            or not 0 < args.parent_key < 1 << 64
            or not 0 < args.target_key < 1 << 64):
        parser.error("positive actual process generation and nonzero full keys required")
    sources = {}
    for name, expected in [("profile", profile.PROFILE_SOURCE),
                           ("manager", MANAGER_SOURCE), ("assembly", ASSEMBLY_SOURCE),
                           ("payload", PAYLOAD_SOURCE), ("reference", REFERENCE_SOURCE)]:
        raw = getattr(args, name + "_source").read_bytes()
        if hashlib.sha256(raw).hexdigest() != expected:
            raise RuntimeError(f"unqualified {name} source")
        sources[name] = json.loads(raw)
    # Exclusive output creation precedes imports or operations on the live peer.
    with args.output.open("x") as output:
        started = time.time()
        try:
            from rpcs3_assist_probe import process_identity
            from rpcs3_transition_state import verify_peer
            from rpcs3ctl import PineClient

            if process_identity() != (args.pid, args.start_ticks):
                raise RuntimeError("owned process generation differs")
            with Path(f"/proc/{args.pid}/exe").open("rb") as executable:
                digest = hashlib.sha256()
                for chunk in iter(lambda: executable.read(1024 * 1024), b""):
                    digest.update(chunk)
                if digest.hexdigest() != profile.cache.RUNTIME_SHA256:
                    raise RuntimeError("custom RPCS3 executable differs")
            client = PineClient(28012, timeout=1)

            def ownership():
                if process_identity() != (args.pid, args.start_ticks):
                    raise RuntimeError("owned process generation changed")
                verify_peer(28012, args.pid)
                if (client.query_string("uuid") != profile.cache.UUID
                        or client.query_string("id") != "NPUB31202"
                        or client.query_string("game-version") != "01.24"
                        or client.status()["status"] != "running"):
                    raise RuntimeError("native executable/lifecycle changed")

            result = observe(client, sources, ownership, args.parent_key, args.target_key)
        except Exception as error:
            result = dict(status="refused", error_type=type(error).__name__, error=str(error))
        result.update(started=started, finished=time.time(), pid=args.pid,
                      start_ticks=args.start_ticks, parent_key=f"{args.parent_key:016x}",
                      target_key=f"{args.target_key:016x}", read_only=True)
        json.dump(result, output, indent=2)
        output.write("\n")
        output.flush()
        os.fsync(output.fileno())
    print(json.dumps(dict(status=result["status"], output=str(args.output))))
    return 0 if result["status"] == "observed" else 2


if __name__ == "__main__":
    raise SystemExit(main())
