"""P12 observational shield-maximum comparison with measured native current.

Ordinary damage/regen may change current. Coalesced source/cache observations
qualify that variation; no isolated maximum pixel causality is asserted.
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


READER_SHA256 = "cb4d5c38103c4608cef87a2ed0ac5f9f9b85f93a1958dd3871e36f31a30b73f4"
PHASES = ("inspect", "shield-A-notified", "shield-B", "shield-A2", "restore")
OFFSETS = (0x20, 0x24, 0x98, 0x9C)
ABSENT = 0xFFFFFFFF
BASELINES = ((65.0, 65.0, 85.0, 85.0), (82.5, 82.5, 85.0, 85.0))
PREVIOUS_PHASES = {
    "shield-A-notified": ("inspect", "restore"),
    "shield-B": ("shield-A-notified",),
    "shield-A2": ("shield-B",),
}


def float_word(value):
    if not math.isfinite(value):
        raise ValueError("nonfinite float")
    return struct.unpack(">I", struct.pack(">f", value))[0]


def word_float(value):
    return struct.unpack(">f", struct.pack(">I", value))[0]


def load_reader(path):
    if hashlib.sha256(path.read_bytes()).hexdigest() != READER_SHA256:
        raise ValueError("unqualified wrapper reader")
    spec = importlib.util.spec_from_file_location("p12_wrapper192", path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def typed_array(reader, root, field, schema, stride):
    count, relative = reader.words(root + field, 2)
    if count != 4:
        raise ValueError("expected exact four-element array")
    header = (root + field + 4 + relative) & ABSENT
    if reader.words(header - 4, 5) != [0x80800184, 4, schema, 0, 0]:
        raise ValueError("typed array header changed")
    return [header + 16 + index * stride for index in range(4)]


def observe(client, args, module):
    wrapper = module.snapshot(client, args, {})
    if (wrapper["entry"] != 0x00437078 or wrapper["opd"] != 0x01857F88
            or wrapper["adjustment"] != 0 or not wrapper["receiver_equals_owned_vitality"]):
        raise ValueError("owned provider dispatch differs")
    component = wrapper["receiver"]
    reader = module.Read(client)
    definition_handle, definition_view, schema = reader.words(component, 3)
    if [definition_handle, definition_view, schema] != [0x80A6A11F, 0x784, 0x80AABD40]:
        raise ValueError("owned component template differs")
    if reader.word(component + 0x45C) != ABSENT:
        raise ValueError("additional linked damage component")
    resource = module.resource(reader, definition_handle)
    definition = resource["resolved"] + definition_view
    if reader.word(definition - 4) != schema:
        raise ValueError("definition schema differs")
    sections = typed_array(reader, definition, 0x110, 0x808029BC, 0x8C)
    section_pairs = [reader.words(row + 0x6C, 2) for row in sections]
    if section_pairs != [[0x01000000, 0], [0, 1], [0x03000000, 2], [0x03000000, 3]]:
        raise ValueError("health/shield section routing differs")
    pools = typed_array(reader, definition, 0x1CC, 0x808029CC, 0x3C)
    expected_flags = [5, 3, 3, 0]
    for index, row in enumerate(pools):
        words = reader.words(row, 15)
        if words[0] != index or words[3] != expected_flags[index] << 24:
            raise ValueError("pool identity/maximum flags differ")
    scalar_rows = typed_array(reader, component, 0x28C, 0x808028DF, 4)
    scalar_words = client.read_many([("read32", row) for row in scalar_rows])
    scalars = [word_float(word) for word in scalar_words]
    if not all(math.isfinite(value) and 0 <= value <= 1 for value in scalars):
        raise ValueError("pool scalar outside native fraction range")
    limits = wrapper["owned_vitality"]["limits"]
    reader.recheck()
    module.process_guard(args.pid, args.start_ticks)
    character_words = client.read_many([("read32", wrapper["player_row"] + offset) for offset in (0x18, 0x1C)])
    if (not module.component_is_current(client, component)
            or client.read("read32", component + 0x1C) != args.owner
            or ((character_words[0] << 32) | character_words[1]) != args.character):
        raise ValueError("owned component retired")
    return {"wrapper": wrapper, "component": component,
            "resource_handle": client.read("read32", component + 0x14),
            "definition_resource": resource, "scalar_rows": scalar_rows,
            "limits": limits, "scalar_words": scalar_words,
            "scalars": scalars, "metadata_words": reader.retained}


def target_for(original, phase, before=None):
    limits = list(original["limits"])
    scalars = list(original["scalars"])
    if phase.startswith("shield-"):
        scalars[0], scalars[1] = 0.5, 1.0
        if before is not None and phase in ("shield-B", "shield-A2"):
            # Preserve the immediately observed absolute shield current at write.
            # Later ordinary damage/regen and health current are sampled.
            scalars[1] = before["scalars"][1]
            factor = 0.5 if phase == "shield-B" else 2.0
            scalars[0] = before["scalars"][0] * factor
            if not 0 <= scalars[0] <= 1:
                raise ValueError("observed current cannot fit the requested maximum")
        if phase == "shield-B":
            limits[0], limits[1] = limits[0] * 2, limits[1] * 2
            if before is None:
                scalars[0] = 0.25
    return {"limits": limits, "scalars": scalars}


def cache_sample(client):
    addresses = [0x01AB6B30 + offset for offset in (0, 4, 12, 16)]
    words = client.read_many([("read32", address) for address in addresses])
    return {"time_unix": time.time(), "words": words, "values": [word_float(word) for word in words]}


def coherent_cache(sample, state):
    health_max, shield_max = state["limits"][3], state["limits"][1]
    expected = [health_max * state["scalars"][1], health_max,
                shield_max * state["scalars"][0], shield_max]
    return all(math.isfinite(actual) and abs(actual - wanted) <= max(0.002, abs(wanted) * 0.00002)
               for actual, wanted in zip(sample["values"], expected))


def observed_cache_sample(client, state, diagnostic):
    """Bracket cache reads with duplicate source words in one ordered PINE batch."""
    component = state["component"]
    limits = [component + offset for offset in OFFSETS]
    scalars = state["scalar_rows"][:2]
    caches = [0x01AB6B30 + offset for offset in (0, 4, 12, 16)]
    addresses = limits + scalars + caches + scalars + limits
    started = time.time()
    words = client.read_many([("read32", address) for address in addresses])
    finished = time.time()
    diagnostic["observed_tuple_raw"] = {
        "started_unix": started, "finished_unix": finished,
        "addresses": addresses, "words": words, "atomic": False,
    }
    if len(words) != 16:
        raise ValueError("incomplete coalesced current/maximum observation")
    values = [word_float(word) for word in words]
    if values[:4] != state["limits"] or values[12:] != state["limits"]:
        raise ValueError("maximum changed inside current/cache observation")
    before, cache, after = values[4:6], values[6:10], values[10:12]
    if not all(math.isfinite(value) and 0 <= value <= 1 for value in before + after):
        raise ValueError("invalid observed pool fractions")
    hmax, smax = state["limits"][3], state["limits"][1]
    if cache[1] != hmax or cache[3] != smax:
        coherent = False
    else:
        coherent = True
        for current, maximum, index in ((cache[0], hmax, 1), (cache[2], smax, 0)):
            low, high = sorted((before[index] * maximum, after[index] * maximum))
            if not math.isfinite(current) or not low - 0.002 <= current <= high + 0.002:
                coherent = False
    return {"started_unix": started, "finished_unix": finished,
            "addresses": addresses, "words": words, "source_fractions_before": before,
            "source_fractions_after": after, "cache_values": cache,
            "normalized_cache": [cache[0] / hmax, cache[2] / smax],
            "coherent_source_cache_bracket": coherent, "atomic": False}


def observed_endpoint(client, args, module, result, expected, require_coherent=True):
    state = observe(client, args, module)
    if (state["resource_handle"] != result["original"]["resource_handle"]
            or state["limits"] != expected["limits"]
            or state["scalars"][2:] != result["original"]["scalars"][2:]):
        raise ValueError("observational source limits/lifetime or excluded pools changed")
    result["observed_before"] = state
    sample = observed_cache_sample(client, state, result)
    final = observe(client, args, module)
    result["observed_sample"] = sample
    result["endpoint_after"] = final
    if (final["resource_handle"] != state["resource_handle"]
            or final["wrapper"]["hud"]["handle"] != state["wrapper"]["hud"]["handle"]
            or final["limits"] != expected["limits"]
            or final["scalars"][2:] != result["original"]["scalars"][2:]):
        raise ValueError("observational endpoint owner/source changed")
    if require_coherent and not sample["coherent_source_cache_bracket"]:
        raise ValueError("observed current/cache equation differs")
    result["endpoint_guard_finished_unix"] = time.time()
    return final


def bracket_endpoint(client, args, module, result, expected):
    final = observe(client, args, module)
    result["endpoint_after"] = final
    if (final["resource_handle"] != result["original"]["resource_handle"]
            or final["limits"] != expected["limits"] or final["scalars"] != expected["scalars"]):
        raise ValueError("source changed during cache observation")
    result["endpoint_guard_finished_unix"] = time.time()


def notification_flags(client, state):
    # Exact2e05a8 branch and2dd648 setter, retained in source304. Read only.
    code = client.read_many([("read32", address) for address in (0x002E05A8, 0x002DD658)])
    if code != [0x887E0303, 0x98830303]:
        raise ValueError("normal refresh source instructions differ")
    hud = state["wrapper"]["hud"]["address"]
    words = client.read_many([("read32", hud + offset) for offset in (0x300, 0x304)])
    return {"hud": hud, "words": words, "byte303": words[0] & 255,
            "byte307": words[1] & 255, "time_unix": time.time()}


def await_notified_state(client, args, module, result, original):
    """Wait read-only; perform no write until one complete live endpoint qualifies."""
    deadline = time.monotonic() + args.notifier_timeout
    samples = result["normal_change_samples"] = []
    while True:
        state = observe(client, args, module)
        if (state["resource_handle"] != original["resource_handle"]
                or state["limits"] != original["limits"]
                or state["scalars"][2:] != original["scalars"][2:]):
            raise ValueError("original source limits/lifetime or excluded pools changed")
        flags = notification_flags(client, state)
        cache = cache_sample(client)
        expected = {key: state[key] for key in ("limits", "scalars")}
        changed = 0 < state["scalars"][0] < original["scalars"][0]
        full_health = state["scalars"][1] == original["scalars"][1] == 1.0
        coherent = coherent_cache(cache, expected)
        samples.append({"flags": flags, "cache": cache, "scalars": state["scalars"],
                        "changed_partial_shield": changed, "full_health": full_health, "coherent": coherent})
        if flags["byte303"] == flags["byte307"] == 1 and changed and full_health and coherent:
            final = observe(client, args, module)
            final_flags = notification_flags(client, final)
            if (final["resource_handle"] != state["resource_handle"]
                    or final["limits"] != state["limits"] or final["scalars"] != state["scalars"]
                    or final_flags["hud"] != flags["hud"]
                    or final_flags["byte303"] != 1 or final_flags["byte307"] != 1):
                raise ValueError("normal refresh endpoint changed during its bracket")
            result["normal_change_bracket"] = final
            result["normal_change_flags_after"] = final_flags
            return final, cache
        if time.monotonic() >= deadline:
            raise ValueError("normal changed-current refresh not observed; no setup write")
        time.sleep(0.04)


def run(client, args, module, result):
    before = observe(client, args, module)
    result["before"] = before
    result["lifetime"] = {key: getattr(args, key) for key in ("pid", "start_ticks", "owner", "character")}
    if args.phase == "inspect":
        if (tuple(before["limits"]) not in BASELINES
                or before["scalars"] != [1.0] * 4):
            raise ValueError("unassisted full original required")
        result["original"] = {key: before[key] for key in ("limits", "scalars", "resource_handle")}
        result["expected"] = target_for(result["original"], "restore")
        sample = cache_sample(client)
        result["cache_samples"] = [sample]
        if not coherent_cache(sample, result["expected"]):
            raise ValueError("actual original cache/max/current equation differs")
        bracket_endpoint(client, args, module, result, result["expected"])
        result["status"] = "qualified_original"
        return
    previous = json.loads(args.receipt.read_text())
    if previous["lifetime"] != result["lifetime"]:
        raise ValueError("receipt belongs to another lifetime")
    original = previous["original"]
    result["original"] = original
    if tuple(original["limits"]) not in BASELINES or original["scalars"] != [1.0] * 4:
        raise ValueError("receipt original is outside qualified baselines")
    if before["resource_handle"] != original["resource_handle"]:
        raise ValueError("receipt component generation differs")
    if args.phase != "restore":
        if (previous["phase"] not in PREVIOUS_PHASES[args.phase]
                or previous["status"] not in (
                    "qualified_original", "applied_coherent_endpoint", "observed_coherent_endpoint")):
            raise ValueError("previous phase was not qualified")
        expected = previous["expected"]
        if args.phase == "shield-A-notified":
            if expected != {key: original[key] for key in ("limits", "scalars")}:
                raise ValueError("normal notification requires the full original receipt")
            before, sample = await_notified_state(client, args, module, result, original)
            result["before"] = before
        else:
            before = observed_endpoint(client, args, module, result, expected)
            sample = result.pop("observed_sample")
            result["observed_prewrite_sample"] = sample
            result["before"] = before
        result["cache_before"] = sample
    else:
        allowed_limits = [target_for(original, phase)["limits"] for phase in ("restore", "shield-B")]
        if before["limits"] not in allowed_limits:
            raise ValueError("foreign limit intervention prevents restoration")
    target = target_for(original, args.phase, before)
    result["expected"] = target
    component = before["component"]
    addresses = [component + offset for offset in OFFSETS] + before["scalar_rows"][:2]
    current = before["limits"] + before["scalars"][:2]
    wanted = target["limits"] + target["scalars"][:2]
    writes = [("write32", address, float_word(value))
              for address, value, old in zip(addresses, wanted, current) if value != old]
    module.process_guard(args.pid, args.start_ticks)
    if (not module.component_is_current(client, component)
            or client.read("read32", component + 0x1C) != args.owner):
        raise ValueError("last prewrite ownership guard refused")
    last_words = client.read_many([("read32", address) for address in addresses])
    expected_words = [float_word(value) for value in current]
    if last_words[:4] != expected_words[:4]:
        raise ValueError("limits changed immediately before write")
    if args.phase != "restore" and last_words[4:] != expected_words[4:]:
        raise ValueError("source changed immediately before write")
    if args.phase == "shield-A-notified":
        flags = notification_flags(client, before)
        result["last_normal_change_flags"] = flags
        if flags["byte303"] != 1 or flags["byte307"] != 1:
            raise ValueError("normal refresh ended immediately before setup")
    result["writes"] = writes
    result["write_started_unix"] = time.time()
    # The journal is durable before the non-atomic PINE write batch.
    with args.output.open("x") as stream:
        result["journal_created"] = True
        json.dump(result, stream, indent=2)
        stream.write("\n")
        stream.flush()
        os.fsync(stream.fileno())
    result["write_attempted"] = True
    client.write_many(writes)
    result["write_finished_unix"] = time.time()
    after = observe(client, args, module)
    result["after"] = after
    if after["limits"] != target["limits"]:
        raise ValueError("native target did not retain exact limit values")
    if args.phase != "restore":
        samples = result["observed_cache_samples"] = []
        for _ in range(8):
            observed_endpoint(client, args, module, result, target, require_coherent=False)
            samples.append(result["observed_sample"])
            if samples[-1]["coherent_source_cache_bracket"]:
                result["status"] = "observed_coherent_endpoint"
                return
            time.sleep(0.04)
        raise ValueError("observed current/cache endpoint unqualified; restore original")
    if after["scalars"] != target["scalars"]:
        raise ValueError("original scalar restoration did not retain exact values")
    samples = []
    result["cache_samples"] = samples
    for _ in range(8):
        samples.append(cache_sample(client))
        if coherent_cache(samples[-1], target):
            bracket_endpoint(client, args, module, result, target)
            result["status"] = "applied_coherent_endpoint"
            return
        time.sleep(0.04)
    raise ValueError("actual cache endpoint unqualified; restore original")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--reader", type=Path, required=True)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--owner", type=lambda text: int(text, 0), required=True)
    parser.add_argument("--character", type=lambda text: int(text, 16), required=True)
    parser.add_argument("--phase", choices=PHASES, required=True)
    parser.add_argument("--notifier-timeout", type=float, default=6.0)
    parser.add_argument("--receipt", type=Path)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if not math.isfinite(args.notifier_timeout) or not 0 < args.notifier_timeout <= 8:
        parser.error("notifier timeout must be finite and within0..8 seconds")
    if args.output.exists() or (args.phase != "inspect" and not args.receipt):
        parser.error("new output and previous receipt required")
    result = {"id": "P12-observed-shield452", "phase": args.phase,
              "started_unix": time.time(), "status": "planned", "write_attempted": False}
    try:
        module = load_reader(args.reader)
        run(PineClient(28012, timeout=3), args, module, result)
    except Exception as error:
        result.update(status="refused_or_incomplete", error=f"{type(error).__name__}: {error}")
    result["finished_unix"] = time.time()
    # An already-created file is this invocation's prewrite journal only.
    with args.output.open("w" if result.get("journal_created") else "x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps({key: result[key] for key in ("id", "phase", "status", "write_attempted")}))
    return 0 if result["status"] in ("qualified_original", "applied_coherent_endpoint", "observed_coherent_endpoint") else 2


if __name__ == "__main__":
    raise SystemExit(main())
