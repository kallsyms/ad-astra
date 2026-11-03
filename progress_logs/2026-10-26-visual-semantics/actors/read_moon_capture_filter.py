#!/usr/bin/env python3
"""Read the exact Moon Capture.Filter A/B recipient; never call or write state."""
import argparse
import json
from pathlib import Path
import sys
import time

from moon_capture_filter_context import map_applies, SOURCE_HEADERS

sys.path.insert(0, "/run/tools")
from rpcs3_assist_probe import player_snapshot, process_identity, resolve_component
from rpcs3_interaction_target import UUID, read_target
from rpcs3_memory import pose_snapshot
from rpcs3_transition_state import verify_peer
from rpcs3ctl import PineClient


def words(client, address, count):
    return client.read_many([("read32", address + 4 * index) for index in range(count)])


def asset_root(client, handle):
    """Native signed asset bank; distinct from positive component handles."""
    signed = handle if handle < 0x80000000 else handle - 0x100000000
    shifted = signed >> 13
    bank = shifted & (((shifted & 0xFFFFFFFF) >> 18) | 0x3FF)
    manager = client.read("read32", 0x01896D50)
    pools = client.read("read32", manager)
    row = pools + 64 * bank
    data, stride, mask = client.read_many([("read32", row + offset) for offset in (0x10, 0x30, 0x34)])
    if not 0x10000 <= data < 0x80000000 or not 0 < stride < 0x100000:
        raise RuntimeError("unsupported source-asset resource bank")
    slot = data + (handle & 0x1FFF) * stride
    if not 0x10000 <= slot < 0x80000000 - 12:
        raise RuntimeError("source-asset slot outside native address bounds")
    root = (slot - (client.read("read32", slot + 8) & mask)) & 0xFFFFFFFF
    if not 0x10000 <= root < 0x80000000 - 0x250:
        raise RuntimeError("source-asset root outside native address bounds")
    return root, dict(manager=manager, pools=pools, bank=bank, descriptor=row,
                      data=data, stride=stride, mask=mask, slot=slot)


class CaptureObservationUnready(RuntimeError):
    """Stable identity/source, but no coherent native application sample yet."""

    def __init__(self, reason, sample):
        super().__init__(reason)
        self.sample = sample


class CaptureObservationRejected(RuntimeError):
    """Terminal rejection with available raw values; never a retry signal."""

    def __init__(self, reason, sample):
        super().__init__(reason)
        self.sample = sample


class CaptureReadRace(CaptureObservationRejected):
    """Discarded component-storage sample; only a complete fresh read may retry."""


def capture_latch_tick(client, component):
    return client.read_many([("read32", component + 0x38),
                             ("read8", component + 0x31),
                             ("read32", component + 0x28)])


def capture_native_words(values, configured_fixed, ticks_per_second):
    remaining = values[2]
    return dict(remaining_fixed=remaining, remaining_ticks=remaining // 20,
                configured_fixed=configured_fixed, configured_ticks=configured_fixed // 20,
                elapsed_seconds=(configured_fixed - remaining) / (20 * ticks_per_second),
                percent=100 * (1 - remaining / configured_fixed), rate_selector=values[3] >> 24,
                effective_contact_mask=values[1], raw_contact_mask=values[11],
                owner_team=values[0] >> 24, capturing_team=(values[0] >> 16) & 255,
                contested=values[4] >> 24, hold_reset=(values[4] >> 16) & 255,
                owner_reset=values[5], reset_revision=values[6], revision=values[7],
                filter=[values[8], values[9] >> 24, values[9] & 65535])


def read_capture(client, entry, component_handle, owner, generation, configured_fixed,
                 expected_reset=None, expected_held=None, require_contact=True,
                 expected_filter=222, expected_revision=None):
    """Read-only observation; identity/source failures never become retryable."""
    if expected_reset is None or expected_revision is None or expected_revision <= 0 or expected_held is not False or not require_contact or expected_filter not in (222, 226):
        raise ValueError("Filter observation requires held reset/false and exact A222 or B226")
    if (entry["key"], entry["variant"], entry["index"], entry["activity"],
            entry["auth_schema"], entry["sense_schema"]) != (
            "25211add", 4, 41, 1, "808007d9", "80800387"):
        raise RuntimeError("wrong Moon source controller namespace")
    target = read_target(client, entry, 0x80D5E3BC)
    if int(target["entity_handle"], 16) != owner or target["sensed_generation"] != generation or not target["sensed_has_live_entity"]:
        raise CaptureObservationRejected("capture target owner/allocation changed", dict(target=target, expected_owner=owner, expected_generation=generation))
    resource, sensor = entry["resource_address"], entry["sensor_address"]
    controller_header = words(client, resource, 3)
    controller = dict(generation=client.read("read32", resource + 0x110),
                      enabled=client.read("read8", resource + 0x114),
                      sensor_handle=client.read("read32", resource + 0x104))
    if controller["generation"] != generation or controller["enabled"] != 1:
        raise RuntimeError("capture controller authority changed generation/enable")
    dispatch_before = client.read_many([("read8", sensor + 0x15), ("read8", sensor + 0x42)])
    component = resolve_component(client, component_handle)
    header = client.read_many([("read32", component + offset) for offset in (0, 4, 8, 0x14, 0x1C)])
    if header != [0x80AA856A, 0x200, 0x808028FB, component_handle, owner]:
        raise CaptureObservationRejected("wrong capture receiver class/definition/full owner", dict(component=component, component_header=header, expected_owner=owner))
    asset, asset_bank = asset_root(client, 0x80AA856A)
    definition = asset + 0x200
    duration_word = client.read("read32", definition + 0x40)
    selectors = client.read_many([("read8", definition + 0x44 + index) for index in range(7)])
    if duration_word != 0x43340000 or selectors != [5, 6, 7, 7, 7, 7, 0]:
        raise RuntimeError("capture source duration/rate definition changed")
    rate_words = words(client, 0x012E58C8, 10)
    if rate_words != [0, 0x3DCCCCCD, 0x3E800000, 0x3F000000, 0x3F400000,
                      0x3F800000, 0x3FA00000, 0x3FC00000, 0x3FE00000, 0x40000000]:
        raise RuntimeError("capture native rate table changed")
    scene_clock = client.read("read32", 0x01AB6710)
    if not 0x10000 <= scene_clock < 0x80000000 - 8:
        raise RuntimeError("invalid native scene conversion object")
    ticks_per_second = client.read("read32", scene_clock + 4)
    if ticks_per_second != 30 or configured_fixed != 180 * ticks_per_second * 20:
        raise RuntimeError("effective held duration/scene conversion differs from baseline")

    # Coalesce the changing receiver fields. Only this compact snapshot needs
    # tick coherence; ordinary countdown movement during later source checks is
    # permitted. The caller supplies the exact allowed application states.
    compact_before = capture_latch_tick(client, component)
    compact_words = words(client, component + 0x20, 12)
    compact_after = capture_latch_tick(client, component)
    native = capture_native_words(compact_words, configured_fixed, ticks_per_second)
    dispatch_after = client.read_many([("read8", sensor + 0x15), ("read8", sensor + 0x42)])
    late_words = words(client, component + 0x20, 12)
    late = capture_native_words(late_words, configured_fixed, ticks_per_second)

    after = read_target(client, entry, 0x80D5E3BC)
    component_after = resolve_component(client, component_handle)
    header_after = client.read_many([("read32", component_after + offset) for offset in (0, 4, 8, 0x14, 0x1C)])
    original_header_after = (header_after if component_after == component else
        client.read_many([("read32", component + offset) for offset in (0, 4, 8, 0x14, 0x1C)]))
    identity_after = dict(component=component_after, component_header=header_after,
        component_before=component, original_component_header_after=original_header_after,
        controller_header=words(client, resource, 3),
        sensor_handle=client.read("read32", resource + 0x104),
        generation=client.read("read32", resource + 0x110), enabled=client.read("read8", resource + 0x114))
    source_after = dict(scene_clock=client.read("read32", 0x01AB6710),
        ticks_per_second=client.read("read32", scene_clock + 4),
        asset=asset_root(client, 0x80AA856A), duration_word=client.read("read32", definition + 0x40),
        selectors=client.read_many([("read8", definition + 0x44 + index) for index in range(7)]),
        rate_words=words(client, 0x012E58C8, 10))
    if (after["entity_handle"] != target["entity_handle"] or after["sensed_generation"] != generation or
            not after["sensed_has_live_entity"] or identity_after["controller_header"] != controller_header or
            identity_after["sensor_handle"] != controller["sensor_handle"] or
            identity_after["generation"] != generation or identity_after["enabled"] != 1 or
            source_after["scene_clock"] != scene_clock or source_after["ticks_per_second"] != ticks_per_second or
            source_after["asset"] != (asset, asset_bank) or source_after["duration_word"] != duration_word or
            source_after["selectors"] != selectors or source_after["rate_words"] != rate_words):
        raise CaptureObservationRejected("capture identity or source changed during observation", dict(target=target, target_after=after, component=component, component_handle=component_handle, component_header=header, identity_after=identity_after, source_after=source_after, native=native, compact_words=compact_words, late=late, late_words=late_words))
    discarded = dict(target=target, target_after=after, component=component,
        component_handle=component_handle, expected_owner=owner, component_header=header,
        identity_after=identity_after, controller=controller, controller_header=controller_header,
        source_after=source_after, native=native, compact_words=compact_words, late=late,
        late_words=late_words, ready=False)
    cleared_header = [0, 0, 0, 0, 0xFFFFFFFF]
    if header_after != header and header_after != cleared_header:
        raise CaptureObservationRejected("fresh capture receiver type/full owner changed", discarded)
    if component_after != component or original_header_after != header or header_after == cleared_header:
        raise CaptureReadRace("capture component storage changed; whole sample discarded", discarded)
    native["remaining_fixed_end"] = late["remaining_fixed"]
    observation = dict(time=time.time(), target=target, target_after=after,
                       identity_after=identity_after, source_after=source_after,
                       controller=controller, controller_header=controller_header,
                       component=component, component_handle=component_handle, component_header=header,
                       definition=definition, source_asset=asset, source_asset_bank=asset_bank,
                       duration_seconds=180, rate_selectors=selectors, rate_words=rate_words,
                       scene_conversion_object=scene_clock, ticks_per_second=ticks_per_second, native=native,
                       coherence=dict(compact_before=compact_before, compact_words=compact_words,
                                      compact_after=compact_after, late_words=late_words,
                                      dispatch_before=dispatch_before, dispatch_after=dispatch_after,
                                      catalog_pending=[entry.get("initial_pending", False), entry.get("update_pending", False)]))
    for value in (native, late):
        if not 0 <= value["remaining_fixed"] <= configured_fixed or value["elapsed_seconds"] >= 18:
            raise CaptureObservationRejected("capture exceeded the bounded native elapsed interval", observation)
        if value["owner_team"] != 254 or value["contested"] != 0 or value["owner_reset"] != 0 or value["revision"] <= 0:
            raise CaptureObservationRejected("capture owner/team/notification state changed", observation)
        if value["filter"] not in ([0x25211ADD, 33, 222], [0x25211ADD, 33, 226]) or value["hold_reset"] != 0:
            raise CaptureObservationRejected("capture filter or latch is unsupported", observation)
        if value["raw_contact_mask"] != 1 or value["effective_contact_mask"] not in (0, 1):
            raise CaptureObservationRejected("capture lost raw contact1 or the permitted eligibility domain", observation)
        if value["rate_selector"] not in (0, 5) or value["capturing_team"] != 0:
            raise CaptureObservationRejected("capture selected another rate or capturing team", observation)
        if value["reset_revision"] != expected_reset or value["revision"] != expected_revision:
            raise CaptureObservationRejected("held capture revision or reset revision changed", observation)
    for revision, held, remaining in (compact_before, compact_after):
        if revision != expected_reset or held != 0 or not 0 <= remaining <= configured_fixed or (configured_fixed - remaining) / (20 * ticks_per_second) >= 18:
            raise CaptureObservationRejected("compact capture bracket exceeded its supported state/time domain", observation)

    bulk_latch_tick = [native["reset_revision"], native["hold_reset"], native["remaining_fixed"]]
    late_latch = [late["reset_revision"], late["hold_reset"]]
    observation["observed_latch_pairs"] = [compact_before[:2], bulk_latch_tick[:2], compact_after[:2], late_latch]
    pending = any(dispatch_before) or any(dispatch_after)
    crossed = (compact_before != bulk_latch_tick or compact_after != bulk_latch_tick or
               late_latch != bulk_latch_tick[:2] or
               any(late[key] != native[key] for key in
                   ("filter", "effective_contact_mask", "rate_selector", "capturing_team")))
    expected_mask, expected_rate = (1, 5) if expected_filter == 222 else (0, 0)
    rate_pending = any(value["filter"] != [0x25211ADD, 33, expected_filter] or
                       value["effective_contact_mask"] != expected_mask or
                       value["rate_selector"] != expected_rate for value in (native, late))
    time_pending = False
    if pending or crossed or rate_pending or time_pending:
        if pending:
            reason = "dispatch pending"
        elif crossed:
            reason = "native update crossed compact snapshot"
        else:
            reason = "latch and recalculated fields not yet coherent"
        observation.update(ready=False, reason=reason)
        raise CaptureObservationUnready(reason, observation)
    if late["remaining_fixed"] > native["remaining_fixed"]:
        raise CaptureObservationRejected("same-latch native time unexpectedly reset", observation)
    if expected_reset is not None and native["reset_revision"] != expected_reset:
        raise CaptureObservationRejected("native accepted reset revision differs from phase", observation)
    if expected_held is not None and bool(native["hold_reset"]) != expected_held:
        raise CaptureObservationRejected("native applied HoldReset latch differs from phase", observation)
    observation["ready"] = True
    observation["expected_filter_index"] = expected_filter
    return observation


def read_filter_pair(client, entries, resource_resolver):
    """Full fixed predicate caches, not a fictitious persistent final-set cache."""
    result = {}
    for index, count in ((222, 1), (226, 2)):
        entry, = [entry for entry in entries if
                  (entry["key"], entry["variant"], entry["index"]) == ("25211add", 33, index)]
        if (entry["auth_schema"], entry["sense_schema"]) != ("80800750", None) or not map_applies(entry["activity"]):
            raise CaptureObservationRejected("F33 pair has a different source/schema/map", dict(entry=entry))
        resource, sensor = entry["resource_address"], entry["sensor_address"]
        if any(address % 4 or not 0x10000 <= address < 0x80000000 - 0x180 for address in (resource, sensor)):
            raise CaptureObservationRejected("F33 pair addresses outside bounded native domain", dict(entry=entry))
        header = words(client, resource, 3)
        sensor_header = words(client, sensor, 4)
        link = client.read("read32", resource + 0x104)
        linked = resource_resolver(client, link)
        if linked["address"] != sensor:
            raise CaptureObservationRejected("F33 pair resource does not resolve its controller", dict(entry=entry, linked=linked))
        if header != list(SOURCE_HEADERS[index]) or sensor_header != [0x25211ADD, (33 << 24) | index, 0xFFFFFFFF, 0x80800750]:
            raise CaptureObservationRejected("F33 pair source descriptor/key/schema differs", dict(entry=entry, header=header, sensor_header=sensor_header))
        before = client.read_many([("read8", sensor + 0x15), ("read8", sensor + 0x42)])
        cache = words(client, resource + 0x110, 28)
        after = client.read_many([("read8", sensor + 0x15), ("read8", sensor + 0x42)])
        tail = dict(header=words(client, resource, 3), sensor_header=words(client, sensor, 4),
                    link=client.read("read32", resource + 0x104), map=client.read("read32", sensor + 0x3C),
                    cache=words(client, resource + 0x110, 28), linked=resource_resolver(client, link),
                    pending=client.read_many([("read8", sensor + 0x15), ("read8", sensor + 0x42)]))
        sample = dict(entry=entry, header=header, sensor_header=sensor_header, link=link,
                      linked=linked, cache_words=cache, pending_before=before, pending_after=after, tail=tail)
        result[str(index)] = sample
        if tail["header"] != header or tail["sensor_header"] != sensor_header or tail["link"] != link or tail["map"] != entry["activity"] or tail["linked"] != linked:
            raise CaptureObservationRejected("F33 pair identity changed within read", dict(filters=result))
        if any(value not in (0, 1) for value in before + after + tail["pending"]):
            raise CaptureObservationRejected("F33 pending flag outside Boolean domain", dict(filters=result))
        if any(before + after + tail["pending"]) or cache != tail["cache"] or entry.get("initial_pending") or entry.get("update_pending"):
            raise CaptureObservationUnready("F33 setup or cache read is not coherent", dict(filters=result))
        if cache[0] != count or cache[4] != 0x808008F2 or cache[8] >> 24 != 0 or (
                count == 2 and (cache[16] != 0x808008F2 or cache[20] >> 24 != 1)):
            raise CaptureObservationRejected("F33 pair differs from fixed Include / Include-Exclude fixture", dict(filters=result))
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--qualification", type=Path, required=True)
    parser.add_argument("--binding", type=Path, required=True)
    parser.add_argument("--component-handle", type=lambda value: int(value, 0), required=True)
    parser.add_argument("--owner", type=lambda value: int(value, 0), required=True)
    parser.add_argument("--generation", type=int, required=True)
    parser.add_argument("--configured-fixed", type=int, required=True)
    parser.add_argument("--expected-reset", type=int, required=True)
    parser.add_argument("--expected-revision", type=int, required=True)
    parser.add_argument("--expected-held", type=int, choices=(0,), default=0)
    parser.add_argument("--expected-filter", type=int, choices=(222, 226), required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    qualification = json.loads(args.qualification.read_text())
    identity = tuple(qualification["process"])
    if process_identity() != identity:
        raise RuntimeError("owned emulator lifetime changed")
    verify_peer(28012, identity[0])
    client = PineClient(28012)
    if client.query_string("uuid") != UUID:
        raise RuntimeError("wrong gameplay executable")
    player, guardian = player_snapshot(client, qualification["guardian"])
    pose = pose_snapshot(client)
    director = client.read("read32", 0x01ABC8AC)
    if client.read("read32", director + 0x90) != 8:
        raise RuntimeError("not the owned Moon Current 8")
    entry = json.loads(args.binding.read_text())["entry"]
    try:
        result = read_capture(client, entry, args.component_handle, args.owner, args.generation,
                              args.configured_fixed, args.expected_reset, False,
                              expected_filter=args.expected_filter, expected_revision=args.expected_revision)
    except (CaptureObservationUnready, CaptureObservationRejected) as error:
        result = dict(error.sample, process=identity, guardian=guardian, qualified=False,
                      status="unready" if isinstance(error, CaptureObservationUnready) else "rejected",
                      refusal=str(error))
        with args.output.open("x") as out:
            json.dump(result, out, indent=2)
            out.write("\n")
        raise
    after_player, after_guardian = player_snapshot(client, qualification["guardian"])
    if process_identity() != identity or guardian != after_guardian or client.read("read32", director + 0x90) != 8:
        raise RuntimeError("owned player/scene changed within observation")
    result.update(process=identity, guardian=guardian, player=player, player_after=after_player, pose=pose,
                  qualified=True,
                  limit="Read-only exact source/latch/clock observation; received authority and visuals remain separate witnesses.")
    with args.output.open("x") as out:
        json.dump(result, out, indent=2)
        out.write("\n")
    print(json.dumps(dict(output=str(args.output), qualified=True)))


if __name__ == "__main__":
    main()
