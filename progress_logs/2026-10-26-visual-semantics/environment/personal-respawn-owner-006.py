#!/usr/bin/env python3
"""One exact owned Tower receiver snapshot; reads only, no inputs or native calls."""

import argparse
import hashlib
import json
from pathlib import Path
import time

from rpcs3_assist_probe import process_identity
from rpcs3_memory import (
    actor_snapshot,
    discover_actor_address,
    referenced_player_transform,
)
from rpcs3ctl import PineClient


UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
CHARACTER_KEY = 0x200000000EF35EC8
CURRENT_SLICE = 56


def pointer(value, extent=4):
    if value % 4 or not 0x10000 <= value <= 0x70000000 - extent:
        raise RuntimeError("native pointer outside the readable guest range")
    return value


def owner_snapshot(client):
    started = time.time()
    process = process_identity()
    if (client.query_string("uuid") != UUID
            or client.query_string("id") != "NPUB31202"
            or client.query_string("game-version") != "01.24"
            or client.status()["status"] != "running"):
        raise RuntimeError("expected the qualified running custom Destiny build")
    actor = actor_snapshot(client, discover_actor_address(client))
    if (actor["camera"]["player_index"] != 0
            or actor["camera"]["camera_mode"] != 4):
        raise RuntimeError("the owned first-person Restoration player is required")
    pose_pool = pointer(client.read("read32", 0x01B28210), 0xA4C)
    if referenced_player_transform(client, pose_pool, social=False) != actor["address"]:
        raise RuntimeError("full local-player references disagree")
    owner = client.read("read32", actor["address"] - 0x90 + 0xC)
    if owner in (0, 0xFFFFFFFF):
        raise RuntimeError("invalid full actor generation")

    # The accepted P12/P07 join uses the native-player rows, not actor rows.
    roots = client.read_many([("read32", address) for address in
                              (0x01A1D714, 0x01A1D728, 0x01A1D72C)])
    owner_mapping, players, stride = roots
    pointer(owner_mapping, 8 + 20 * 4)
    if stride != 0x1B0 or not 0x60000000 <= players < 0x68000000:
        raise RuntimeError("native-player pool layout changed")
    handles = client.read_many([("read32", owner_mapping + 8 + index * 4)
                                for index in range(20)])
    matches = [index for index, handle in enumerate(handles) if handle == owner]
    if len(matches) != 1 or matches[0] >= 16:
        raise RuntimeError("no unique native-player row for the full owner")
    player = players + matches[0] * stride
    identity = client.read_many([("read8", player + 4), ("read64", player + 8),
                                ("read64", player + 0x18), ("read32", player + 0x4C)])
    datum = identity[3]
    if identity[2] != CHARACTER_KEY or datum == 0xFFFFFFFF or (datum & 0xFFFF) >= 16:
        raise RuntimeError("unexpected owned character or native-player datum")
    local_mapping = pointer(client.read("read32", 0x01B294F0), 0x10100)
    reverse = client.read("read32", local_mapping + 0xCC)
    membership = client.read("read8", local_mapping + 0xD4 + (datum & 0xFFFF))
    if reverse != datum or membership != 1:
        raise RuntimeError("full native-player datum does not map to local index zero")

    # Exact 0071d75c arithmetic; +580 is relative to its +50 return value.
    data_header = pointer(client.read("read32", 0x01B29450), 8)
    data_base = pointer(client.read("read32", data_header + 4), 16 * 0x2930)
    data = data_base + (datum & 0xFFFF) * 0x2930 + 0x50
    fallback = client.read("read32", data + 0x580)
    current_manager = pointer(client.read("read32", 0x01A1DC7C + 4), 0x1110)
    current = client.read("read32", current_manager + 0x110C)
    if current != CURRENT_SLICE:
        raise RuntimeError("native current slice is not the qualified Tower slice")

    # Recheck all identity and pointer edges; never adopt a replacement lifetime.
    if (process_identity() != process or client.query_string("uuid") != UUID
            or client.read("read32", 0x01B28210) != pose_pool
            or referenced_player_transform(client, pose_pool, social=False) != actor["address"]
            or client.read("read32", actor["address"] - 0x90 + 0xC) != owner
            or client.read_many([("read32", address) for address in
                                 (0x01A1D714, 0x01A1D728, 0x01A1D72C)]) != roots
            or client.read("read32", owner_mapping + 8 + matches[0] * 4) != owner
            or client.read_many([("read8", player + 4), ("read64", player + 8),
                                 ("read64", player + 0x18), ("read32", player + 0x4C)]) != identity
            or client.read("read32", 0x01B294F0) != local_mapping
            or client.read("read32", local_mapping + 0xCC) != datum
            or client.read("read8", local_mapping + 0xD4 + (datum & 0xFFFF)) != 1
            or client.read("read32", 0x01B29450) != data_header
            or client.read("read32", data_header + 4) != data_base
            or client.read("read32", 0x01A1DC7C + 4) != current_manager
            or client.read("read32", current_manager + 0x110C) != current
            or client.read("read32", data + 0x580) != fallback):
        raise RuntimeError("owner, datum, current, pointer or fallback changed during the read")
    return {
        "started_unix": started, "completed_unix": time.time(),
        "process": process, "uuid": UUID, "owner": owner, "actor": actor,
        "native_player_roots": roots, "native_player_index": matches[0],
        "native_player_row": player, "native_player_datum": datum,
        "character_key_hex": f"{identity[2]:016x}",
        "hardware_sha256": hashlib.sha256(identity[1].to_bytes(8, "big")).hexdigest(),
        "local_mapping": local_mapping, "local_membership": membership,
        "data_header": data_header, "data_base": data_base, "getter_result": data,
        "fallback_address": data + 0x580, "fallback_raw": fallback,
        "fallback_hex": f"{fallback:08x}", "current_manager": current_manager,
        "current_slice_raw": current,
    }


CODE_GUARDS = {
    0x0071C030: 0x3C8001B3,
    0x0071C038: 0x1C632930,
    0x0071C040: 0x80840004,
    0x00728C24: 0x80842624,
    0x00E923D8: 0x80830014,
    0x00C30754: 0x80BF0004,
    0x00C30770: 0x88FF0077,
    0x00C30794: 0xA07F0074,
    0x00C307AC: 0x83DF0044,
}


def runtime_resource(client, handle):
    # Reuse the positive native-datum domain qualified by the P03 reader.
    # A negative asset reference is recorded separately, never fed here.
    if not 0 <= handle < 0x80000000:
        raise RuntimeError("unsupported positive runtime datum")
    root = pointer(client.read("read32", 0x01896D50))
    tables = pointer(client.read("read32", root))
    table = pointer(tables + ((handle >> 13) & 0x3FF) * 64, 64)
    data, stride, mask = client.read_many([
        ("read32", table + offset) for offset in (0x10, 0x30, 0x34)
    ])
    if not 0 < stride <= 1 << 20:
        raise RuntimeError("native runtime slot stride outside the qualified bound")
    slot = pointer(data + (handle & 0x1FFF) * stride, 12)
    indirection = client.read("read32", slot + 8)
    resolved = pointer((slot - (indirection & mask)) & 0xFFFFFFFF, 0x78)
    if not 0x60000000 <= resolved <= 0x68000000 - 0x78:
        raise RuntimeError("resolved runtime instance outside the qualified arena")
    return dict(handle=handle, root=root, tables=tables, table=table,
                data=data, stride=stride, mask=mask, slot=slot,
                indirection=indirection, resolved=resolved)


def receiver_words(client, row):
    started = time.time()
    codes = client.read_many([("read32", address) for address in CODE_GUARDS])
    if codes != list(CODE_GUARDS.values()):
        raise RuntimeError("exact pristine receiver/getter words changed")
    type_pointer = client.read("read32", 0x018DF374)
    if type_pointer != 0x01AB39E0:
        raise RuntimeError("initialized type-slot pointer differs from the qualified ELF")
    type_word = client.read("read32", type_pointer)
    record = row["getter_result"] - 0x50
    offsets = (4, 0x2C, 0x30, 0x34, 0x2624)
    words = client.read_many([("read32", record + offset) for offset in offsets])
    cached = words[-1]
    result = dict(start_unix=started, type_pointer=type_pointer,
                  initialized_type_word=type_word, player_record=record,
                  player_record_offsets=list(offsets), player_record_words=words,
                  receiver=None, memory_writes=0, native_calls=0, inputs_sent=0)
    if cached == 0xFFFFFFFF:
        result["receiver_status"] = "empty cached datum"
    elif not 0 <= cached < 0x80000000:
        result["receiver_status"] = "unsupported cached datum domain; no follow"
    else:
        link = runtime_resource(client, cached)
        instance = link["resolved"]
        # Fixed fields actually read by00c30710, plus the selected resource
        # reference/definition pointer read by00c307c0. No object scan.
        fields = [("read32", offset) for offset in (0, 4, 0x14, 0x1C, 0x20, 0x44)]
        fields.extend([("read16", 0x74), ("read8", 0x77)])
        values = client.read_many([(kind, instance + offset) for kind, offset in fields])
        result["receiver"] = dict(link=link, fields=fields, words=values)
        source_datum, source_offset = values[:2]
        view = dict(source_datum=source_datum, source_offset=source_offset)
        if source_datum >= 0x80000000:
            view["status"] = "negative/empty source reference retained; positive resolver not applied"
        elif source_offset > 0x10000:
            view["status"] = "source offset exceeds bounded view read; no follow"
        else:
            source = runtime_resource(client, source_datum)
            address = pointer(source["resolved"] + source_offset, 0xB8)
            view.update(status="positive runtime source view sampled",
                        source_link=source, address=address,
                        word_B4=client.read("read32", address + 0xB4))
            if runtime_resource(client, source_datum) != source:
                raise RuntimeError("selected source view moved during the read")
        result["receiver"]["source_view"] = view
        after_values = client.read_many([(kind, instance + offset) for kind, offset in fields])
        result["receiver"]["after_words"] = after_values
        # +44 may age naturally. Preserve both words; source identity and the
        # selected eligibility fields must remain stable within this sample.
        fixed_indices = (0, 1, 2, 3, 4, 6, 7)
        if (any(values[index] != after_values[index] for index in fixed_indices)
                or runtime_resource(client, cached) != link):
            raise RuntimeError("cached receiver or fixed source fields changed during read")
        result["receiver_status"] = "sampled exact cached receiver; no widget meaning inferred"
    after_words = client.read_many([("read32", record + offset) for offset in offsets])
    result["player_record_after_words"] = after_words
    # The three counters can tick; record both observations without confusing
    # ordinary aging with a change of owned player or cached receiver.
    if (any(words[index] != after_words[index] for index in (0, 4))
            or client.read("read32", 0x018DF374) != type_pointer
            or client.read("read32", type_pointer) != type_word
            or client.read_many([("read32", address) for address in CODE_GUARDS]) != codes):
        raise RuntimeError("player/type/getter identity changed during read")
    result["end_unix"] = time.time()
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    with args.output.open("x") as stream:
        try:
            client = PineClient(28012)
            before = owner_snapshot(client)
            observed = receiver_words(client, before)
            after = owner_snapshot(client)
            keys = ("process", "uuid", "owner", "native_player_datum",
                    "native_player_row", "native_player_roots", "character_key_hex",
                    "hardware_sha256", "local_mapping", "data_header", "data_base",
                    "current_manager", "current_slice_raw")
            if any(before[key] != after[key] for key in keys):
                raise RuntimeError("full owner/player/current changed during snapshot")
            result = dict(status="bounded read-only snapshot", before=before,
                          observed=observed, after=after,
                          memory_writes=0, native_calls=0, inputs_sent=0)
            json.dump(result, stream, indent=2)
            stream.write("\n")
            print(json.dumps(dict(status=result["status"],
                                 receiver_status=observed["receiver_status"])))
        except BaseException as error:
            json.dump(dict(status="refused", error_type=type(error).__name__,
                           error=str(error), memory_writes=0, native_calls=0,
                           inputs_sent=0), stream, indent=2)
            stream.write("\n")
            raise


if __name__ == "__main__":
    main()
