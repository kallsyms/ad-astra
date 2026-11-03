"""Read the exact typed audio lists and queued event445ab4f9 records.

No guest function calls or writes. A nonzero command ID is not audible playback.
The caller owns the fixed media window and all controller actions.
"""

import argparse
import hashlib
import importlib.util
import json
import math
import os
from pathlib import Path
import struct
import time

from rpcs3ctl import PineClient


ABSENT = 0xFFFFFFFF
EVENT = 0x445AB4F9
DESCRIPTOR = 0x809D99CE
READY_SHA = "9a935541add61a78150640c6a48799f1d879150f4d8e79db2cffb8219df80451"
GATES_SHA = "fea5bccfb26641a189b35c126ed864db88a89f6ab90360a329c9260fcf6cb275"
LIST_SHA = "6b7cb986af1523319e3af2a2e1e71dc0d50cab3aafbc260aa6be3775aa3c29dc"
MAX_VOICES = 256
MAX_RECORDS = 16


def load(path, expected, name):
    if hashlib.sha256(path.read_bytes()).hexdigest() != expected:
        raise ValueError("frozen dependency changed: " + name)
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def floats(words):
    values = [struct.unpack(">f", word.to_bytes(4, "big"))[0] for word in words]
    if not all(math.isfinite(value) for value in values):
        raise ValueError("nonfinite audio vector")
    return values


def owned_pool(read, base, root):
    offsets = (8, 12, 16, 24, 28, 32, 36, 48)
    fields = {offset: read.word(base.pointer(root + offset)) for offset in offsets}
    stride, capacity = fields[12], fields[16]
    if (not 12 <= stride <= 4096 or stride % 4 or not 1 <= capacity <= 8192
            or fields[28] != stride or fields[24] % 4
            or not 0 <= fields[24] <= stride - 4):
        raise ValueError("audio own-pool layout is outside supported bounds")
    base.pointer(fields[8], stride * capacity)
    return dict(root=root, fields=fields)


def owned_object(read, base, pool, handle):
    f = pool["fields"]
    if handle == ABSENT or handle & 0x1FFF >= f[16]:
        raise ValueError("audio object handle exceeds its own namespace")
    slot = base.pointer(f[8] + (handle & 0x1FFF) * f[12], f[12])
    counter = read.word(slot + f[24])
    if base.object_token(f[48], counter & f[32], handle & 0x1FFF) != handle:
        raise ValueError("audio object full generation changed")
    indirect = read.word(slot + 8)
    address = base.pointer((slot - (indirect & f[36])) & ABSENT)
    tables = base.pointer(read.word(base.pointer(read.word(0x01896D50))))
    shifted = (handle if handle < 0x80000000 else handle - 0x100000000) >> 13
    bank = shifted & (((shifted & ABSENT) >> 18) | 0x3FF)
    table = base.pointer(tables + bank * 64, 64)
    if (read.word(table + 0x10) != f[8]
            or read.word(table + 0x30) != f[12]
            or read.word(table + 0x34) != f[36]):
        raise ValueError("own-pool and native generic-bank metadata differ")
    native = base.resource(read, handle)
    if native["slot"] != slot or native["resolved"] != address:
        raise ValueError("own-pool and native generic-bank resolution differ")
    # Audio roots have no universal runtime+14 token; that field is not tested.
    return dict(handle=handle, slot=slot, counter=counter, address=address,
                pool_root=pool["root"], pool_fields=f, native=native)


def active_voices(read, base, manager):
    header = manager + 0x1660
    relative_data, relative_links, stride, capacity_word = read.words(header, 4)
    capacity = capacity_word >> 16
    if not 1 <= capacity <= 4096 or not 4 <= stride <= 256 or stride % 4:
        raise ValueError("typed voice-list header differs")
    data = base.pointer((header + relative_data) & ABSENT, stride * capacity)
    links = base.pointer((header + 4 + relative_links) & ABSENT, 4 * capacity)
    result, seen = [], set()
    for cursor in (manager + 0x1980, manager + 0x1988):
        packed, count = read.words(cursor, 2)
        tail, current = packed >> 16, packed & 0xFFFF
        if count > MAX_VOICES or (count == 0) != (tail == 0xFFFF and current == 0xFFFF):
            raise ValueError("typed voice-list count/sentinel differs")
        previous = 0xFFFF
        for _ in range(count):
            if current == 0xFFFF or current >= capacity or current in seen:
                raise ValueError("typed voice-list cycle, overlap or extent differs")
            seen.add(current)
            edge = read.word(links + current * 4)
            newer, older = edge >> 16, edge & 0xFFFF
            if newer != previous:
                raise ValueError("typed voice-list reverse edge differs")
            payload = base.pointer(data + current * stride)
            result.append(dict(index=current, handle=read.word(payload), payload=payload,
                               cursor=cursor, edge_address=links + current * 4))
            previous, current = current, older
        if current != 0xFFFF or count and previous != tail:
            raise ValueError("typed voice-list tail/count differs")
    if len(result) > MAX_VOICES:
        raise ValueError("combined typed voice-list bound exceeded")
    return result



def coherent_listing(client, base, manager, deadline):
    """Bracket one valid traversal; native routing order is a sampled value."""
    read = base.Read(client)
    read.deadline = deadline
    started = time.time()
    members = active_voices(read, base, manager)
    if len({row["handle"] for row in members}) != len(members):
        raise ValueError("typed voice list contains duplicate full handles")
    read.recheck()
    # 10ac84 moves these exact links/cursors. Keep header and payload full
    # handles invariant; independently reacquire the complete valid member set.
    routing = {manager + offset for offset in (0x1980, 0x1984, 0x1988, 0x198C)}
    routing.update(row["edge_address"] for row in members)
    return dict(members=members, started_unix=started, finished_unix=time.time(),
                stable_words={a: v for a, v in read.retained.items() if a not in routing},
                bytes_read=read.bytes)


def retain_listing(read, listing):
    read.bytes += listing["bytes_read"]
    if read.bytes > 32768:
        raise ValueError("combined typed audio read byte bound exceeded")
    for address, value in listing["stable_words"].items():
        if address in read.retained and read.retained[address] != value:
            raise ValueError("typed voice-list header or payload changed")
        read.retained[address] = value


def registered_event(read, base):
    wrapper = base.pointer(read.word(0x0188A4C4), 0x64)
    table = base.pointer(read.word(wrapper + 0x60), 0xAB0)
    node = read.word(table + 0xAAC)
    seen = set()
    while node:
        node = base.pointer(node, 12)
        if node in seen or len(seen) >= 64:
            raise ValueError("SDK event bucket cycle or bound exceeded")
        seen.add(node)
        next_node, key = read.words(node + 4, 2)
        if key == EVENT:
            return dict(registered=True, wrapper=wrapper, table=table, node=node,
                        bucket=65, key=key)
        node = next_node
    return dict(registered=False, wrapper=wrapper, table=table, bucket=65)


def listener_position(read, base, address):
    # Listener pose is a measured moving value, not retained type metadata.
    # Manager/count/index and target lifetime guards still bracket the sample.
    base.pointer(address, 16)
    started = time.time()
    if time.monotonic() >= read.deadline or read.bytes + 16 > 32768:
        raise ValueError("listener sample deadline/byte bound exceeded")
    values = read.client.read_many([("read32", address + 4 * index) for index in range(4)])
    read.bytes += 16
    if len(values) != 4:
        raise ValueError("incomplete listener position sample")
    return dict(address=address, words=values, position=floats(values),
                started_unix=started, finished_unix=time.time(), atomic=False)


def snapshot(client, base):
    read = base.Read(client)
    read.deadline = time.monotonic() + 3
    manager = base.pointer(read.word(0x01ADBB4C), 0x1A10)
    descriptor = base.resource(read, DESCRIPTOR)
    if read.words(descriptor["resolved"], 3) != [92, EVENT, 0x811C9DC5]:
        raise ValueError("exact audio descriptor discriminator differs")
    radius_handle = read.word(descriptor["resolved"] + 0x1C)
    if radius_handle != 0x809D99CF:
        raise ValueError("exact audio radius reference differs")
    radius = base.resource(read, radius_handle)
    if read.words(radius["resolved"], 5) != [20, 0x00010000, 0x43C80000, 0x415EB296, 0x41657732]:
        raise ValueError("exact radius asset bytes differ")
    registration = registered_event(read, base)
    count = read.word(manager + 0x15D0)
    if count > 6:
        raise ValueError("audio listener count exceeds the bounded packed-position extent")
    advertised = read.words(manager + 0x15D4, 2)
    indices = b"".join(word.to_bytes(4, "big") for word in advertised)[:count]
    if len(set(indices)) != count or any(index >= 6 for index in indices):
        raise ValueError("audio listener advertised indices differ")
    listeners = [dict(index=index, **listener_position(read, base, manager + 0x1570 + 16 * index))
                 for index in indices]
    listing_before = coherent_listing(client, base, manager, read.deadline)
    retain_listing(read, listing_before)
    voices = listing_before["members"]
    voice_pool = owned_pool(read, base, manager + 0x15E0)
    record_pool = owned_pool(read, base, manager + 0x1990)
    matches = []
    for member in voices:
        voice = owned_object(read, base, voice_pool, member["handle"])
        address = base.pointer(voice["address"], 0x108)
        if read.word(address + 4) >> 24 not in range(1, 128):
            raise ValueError("current source/voice refcount is outside native positive range")
        if read.word(address + 8) >> 16 != member["index"]:
            raise ValueError("source/voice retained list index differs")
        handle = read.word(address + 0x104)
        seen = set()
        while handle != ABSENT:
            if handle in seen or len(seen) >= MAX_RECORDS:
                raise ValueError("source/voice record-chain cycle or bound exceeded")
            seen.add(handle)
            record = owned_object(read, base, record_pool, handle)
            words = read.words(base.pointer(record["address"], 0x2C), 11)
            if words[4] != member["handle"]:
                raise ValueError("audio record belongs to a different source/voice")
            if words[1] == EVENT and words[2] == DESCRIPTOR:
                vectors = read.words(address + 0x80, 8)
                values = floats(vectors)
                pack = read.words(address + 0x10, 26)
                matches.append(dict(record=record, record_words=words,
                    voice=voice, member=member, submission_id=words[5],
                    accepted_command=words[5] != 0, source_pack_words=pack,
                    retained_type2_direct_pack=(pack[0] >> 24 == 2 and pack[3] == ABSENT),
                    converted_vectors=vectors, converted_values=values,
                    listener_distances=[dict(index=x["index"], distance=math.dist(values[4:7], x["position"][:3]))
                                        for x in listeners],
                    limit="Nonzero ID is accepted command submission; no audible/media/completion inference."))
            handle = words[0]
    listing_after = coherent_listing(client, base, manager, read.deadline)
    before_members = {(row["index"], row["handle"]) for row in voices}
    after_members = {(row["index"], row["handle"]) for row in listing_after["members"]}
    if before_members != after_members:
        raise ValueError("typed voice membership changed across target sample")
    retain_listing(read, listing_after)
    read.recheck()
    return dict(manager=manager, descriptor=descriptor, radius=radius,
                listing_before=listing_before, listing_after=listing_after,
                registration=registration, listeners=listeners,
                voice_count=len(voices), matches=matches, bytes_read=read.bytes,
                retained_words=read.retained)


def verify_source_spans(read, utility, contract):
    # The inherited reader permits at most256 words per request. Verify every
    # original byte, including spans larger than one request, without widening it.
    for span in contract["raw_spans"]:
        expected = bytes.fromhex(span["raw_hex"])
        if len(expected) != span["bytes"] or len(expected) % 4:
            raise ValueError("unaligned or inconsistent frozen source span")
        start = int(span["start"], 16)
        for offset in range(0, len(expected), 1024):
            block = expected[offset:offset + 1024]
            if utility.raw(read, start + offset, len(block)) != block:
                raise ValueError("loaded audio dispatch/list source differs")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("ready-reader", "base-reader", "binding-reader", "utility-reader", "source", "gates", "list-source", "armed-output", "output"):
        parser.add_argument("--" + name, type=Path, required=True)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--guardian", type=lambda value: int(value, 0), required=True)
    parser.add_argument("--character", type=lambda value: int(value, 0), required=True)
    parser.add_argument("--seconds", type=float, default=20)
    args = parser.parse_args()
    if (args.output.exists() or args.armed_output.exists()
            or not math.isfinite(args.seconds) or not 0.1 <= args.seconds <= 20):
        parser.error("new output and finite0.1..20-second window required")
    result = dict(id="P39-submitted-audio-reader1380", qualified=False, read_only=True,
                  guest_calls=0, data_writes=0, started_unix=time.time(), polls=[], records=[])
    args.require_emitter = False
    try:
        ready = load(args.ready_reader, READY_SHA, "source_read923")
        base = ready.load(args.base_reader, ready.BASE_SHA, "base192")
        binding = ready.load(args.binding_reader, ready.BINDING_SHA, "binding060")
        utility = ready.load(args.utility_reader, ready.UTILITY_SHA, "utility399")
        if hashlib.sha256(args.source.read_bytes()).hexdigest() != ready.SOURCE_SHA:
            raise ValueError("frozen source readiness contract differs")
        source = json.loads(args.source.read_text())
        client = PineClient(28012, timeout=3)
        result["ready_before"] = {}
        ready.observe(client, args, base, binding, utility, source, result["ready_before"])
        code = base.Read(client)
        for path, expected in [(args.gates, GATES_SHA), (args.list_source, LIST_SHA)]:
            if hashlib.sha256(path.read_bytes()).hexdigest() != expected:
                raise ValueError("frozen audio source contract differs")
            verify_source_spans(code, utility, json.loads(path.read_text()))
        code.recheck()
        baseline = snapshot(client, base)
        result["baseline"] = baseline
        initial = {(v["record"]["handle"], v["submission_id"]) for v in baseline["matches"]}
        armed = {"id": "P39-audio-baseline-armed1322", "qualified_baseline": True,
                 "time_unix": time.time(), "pid": args.pid, "start_ticks": args.start_ticks,
                 "guardian": args.guardian, "character": args.character,
                 "manager": baseline["manager"], "registration": baseline["registration"],
                 "baseline_record_IDs": sorted(initial),
                 "limit": "Typed baseline ready only; registration/media/firing and Source effect remain separate."}
        with args.armed_output.open("x") as stream:
            json.dump(armed, stream, indent=2)
            stream.write("\n")
            stream.flush()
            os.fsync(stream.fileno())
        observed = set()
        deadline = time.monotonic() + args.seconds
        for _ in range(160):
            if time.monotonic() >= deadline:
                break
            poll = {"started_unix": time.time()}
            try:
                base.process_guard(args.pid, args.start_ticks)
                sample = snapshot(client, base)
                if sample["manager"] != baseline["manager"]:
                    result["manager_lifetime_changed"] = True
                    raise ValueError("audio manager lifetime changed")
                new = [v for v in sample["matches"] if v["accepted_command"]
                       and (v["record"]["handle"], v["submission_id"]) not in initial | observed]
                poll.update(qualified=True, voice_count=sample["voice_count"], registration=sample["registration"],
                            target_count=len(sample["matches"]), new_submission_count=len(new))
                for item in new:
                    observed.add((item["record"]["handle"], item["submission_id"]))
                    expected_position = result["ready_before"]["transform104"]["words"][4:7]
                    item["position_matches_Source104"] = item["converted_vectors"][4:7] == expected_position
                    result["records"].append(dict(time_unix=time.time(), record=item, sample=sample))
            except Exception as error:
                poll.update(qualified=False, error=f"{type(error).__name__}: {error}")
            poll["finished_unix"] = time.time()
            result["polls"].append(poll)
            time.sleep(min(0.1, max(0, deadline - time.monotonic())))
        result["ready_after"] = {}
        ready.observe(client, args, base, binding, utility, source, result["ready_after"])
        if (utility.identity(result["ready_before"]["owner_before"])
                != utility.identity(result["ready_after"]["owner_after"])):
            raise ValueError("selected owner changed across the observation window")
        if (result.get("manager_lifetime_changed")
                or client.read("read32", 0x01ADBB4C) != baseline["manager"]):
            raise ValueError("audio manager changed across the observation window")
        if (result["ready_before"]["source104"]["tuple_words"] != result["ready_after"]["source104"]["tuple_words"]
                or result["ready_before"]["transform104"]["words"] != result["ready_after"]["transform104"]["words"]):
            raise ValueError("selected Source104 changed across the observation window")
        if result["ready_after"]["authority_words"][6:] != [0x41D61614, 0x2C000068]:
            raise ValueError("the natural controller did not retain exact Source104")
        result["qualified"] = any(
            row["record"]["retained_type2_direct_pack"] and row["record"]["position_matches_Source104"]
            for row in result["records"])
        result["status"] = "qualified_queued_submission_observation" if result["qualified"] else "diagnostic_no_qualified_new_submission"
    except Exception as error:
        result.update(qualified=False, status="refused_or_incomplete", error=f"{type(error).__name__}: {error}")
    result["finished_unix"] = time.time()
    result["limit"] = "Read-only queued-command observation only; no Source treatment, audible playback, absence, media residence or effect grade. Caller capture must not depend on this exit code."
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    return 0 if result["qualified"] else 2


if __name__ == "__main__":
    raise SystemExit(main())
