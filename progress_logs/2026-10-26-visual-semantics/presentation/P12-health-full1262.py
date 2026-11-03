"""P12 observational health-maximum comparison with measured native current.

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
PHASES = ("inspect", "health-A-prepare", "health-A-observe", "health-A-full-observe", "health-B", "health-A2", "restore")
OFFSETS = (0x20, 0x24, 0x98, 0x9C)
ABSENT = 0xFFFFFFFF
HEALTH_BASELINE_SCALE = 100.0
HEALTH_BASELINE_FRACTION = 0.75
# Conservative observation gates, not a claimed native regeneration rate.
PREPARATION_MAX_SECONDS = 0.25
PREPARATION_MAX_RECOVERY = 0.05
FRACTION_TOLERANCE = 0.00002
BASELINES = ((65.0, 65.0, 85.0, 85.0), (82.5, 82.5, 85.0, 85.0))
PREVIOUS_PHASES = {
    "health-A-prepare": ("inspect", "restore"),
    "health-A-observe": ("health-A-prepare",),
    "health-A-full-observe": ("health-A-observe",),
    "health-B": ("health-A-observe", "health-A-full-observe"),
    "health-A2": ("health-B",),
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
    recovery_rows = typed_array(reader, component, 0x2B4, 0x80802C31, 0x28)
    recovery_addresses = [row + 0x24 for row in recovery_rows]
    recovery_words = client.read_many([("read32", address) for address in recovery_addresses])
    recovery_fractions = [word_float(word) for word in recovery_words]
    if not all(math.isfinite(value) and 0 <= value <= 1 for value in recovery_fractions):
        raise ValueError("recovery fraction outside native range")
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
            "recovery_addresses": recovery_addresses, "recovery_fractions": recovery_fractions,
            "recovery_words": recovery_words,
            "limits": limits, "scalar_words": scalar_words,
            "scalars": scalars, "metadata_words": reader.retained}


def target_for(original, phase, before=None):
    limits = list(original["limits"])
    scalars = list(original["scalars"])
    recovery = list(original["recovery_fractions"])
    if phase.startswith("health-"):
        limits[2], limits[3] = limits[2] * HEALTH_BASELINE_SCALE, limits[3] * HEALTH_BASELINE_SCALE
        scalars[0], scalars[1] = 0.0, HEALTH_BASELINE_FRACTION
        # Seed both copies used by the normal recovery producer; HUD cache
        # still requires an ordinary notification and a fresh coherent sample.
        recovery[0], recovery[1] = scalars[0], scalars[1]
        if before is not None and phase in ("health-B", "health-A2"):
            # Preserve the immediately observed absolute current at the write.
            # Subsequent ordinary damage/regen is measured, not claimed held.
            scalars[0] = before["scalars"][0]
            factor = 0.5 if phase == "health-B" else 2.0
            scalars[1] = before["scalars"][1] * factor
            recovery[0], recovery[1] = before["recovery_fractions"][0], scalars[1]
            if not 0 <= scalars[1] <= 1:
                raise ValueError("observed current cannot fit the requested maximum")
        if phase == "health-B":
            limits[2], limits[3] = limits[2] * 2, limits[3] * 2
            if before is None:
                scalars[1] = 0.375
                recovery[0], recovery[1] = 0.0, 0.375
    return {"limits": limits, "scalars": scalars, "recovery_fractions": recovery}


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
    """Bracket cache with both native fraction representations in one batch."""
    component = state["component"]
    limits = [component + offset for offset in OFFSETS]
    scalars = state["scalar_rows"][:2]
    recovery = state["recovery_addresses"][:2]
    caches = [0x01AB6B30 + offset for offset in (0, 4, 12, 16)]
    addresses = limits + scalars + recovery + caches + recovery + scalars + limits
    started = time.time()
    words = client.read_many([("read32", address) for address in addresses])
    finished = time.time()
    diagnostic["observed_tuple_raw"] = {
        "started_unix": started, "finished_unix": finished,
        "addresses": addresses, "words": words, "atomic": False,
    }
    if len(words) != 20:
        raise ValueError("incomplete dual-fraction/cache observation")
    values = [word_float(word) for word in words]
    if values[:4] != state["limits"] or values[16:] != state["limits"]:
        raise ValueError("maximum changed inside current/cache observation")
    before, recovery_before = values[4:6], values[6:8]
    cache = values[8:12]
    recovery_after, after = values[12:14], values[14:16]
    if not all(math.isfinite(value) and 0 <= value <= 1
               for value in before + after + recovery_before + recovery_after):
        raise ValueError("invalid observed fraction representation")
    copies_coherent = all(abs(a - b) <= 0.00002
                          for a, b in zip(before + after, recovery_before + recovery_after))
    hmax, smax = state["limits"][3], state["limits"][1]
    coherent = cache[1] == hmax and cache[3] == smax and copies_coherent
    for current, maximum, index in ((cache[0], hmax, 1), (cache[2], smax, 0)):
        low, high = sorted((before[index] * maximum, after[index] * maximum))
        if not math.isfinite(current) or not low - 0.002 <= current <= high + 0.002:
            coherent = False
    return {"started_unix": started, "finished_unix": finished,
            "addresses": addresses, "words": words, "source_fractions_before": before,
            "source_fractions_after": after, "recovery_fractions_before": recovery_before,
            "recovery_fractions_after": recovery_after, "fraction_copies_coherent": copies_coherent,
            "cache_values": cache, "normalized_cache": [cache[0] / hmax, cache[2] / smax],
            "coherent_source_cache_bracket": coherent, "atomic": False}


def observed_endpoint(client, args, module, result, expected, require_coherent=True):
    state = observe(client, args, module)
    if (state["resource_handle"] != result["original"]["resource_handle"]
            or state["limits"] != expected["limits"]
            or state["scalars"][2:] != result["original"]["scalars"][2:]
            or state["recovery_fractions"][2:] != result["original"]["recovery_fractions"][2:]):
        raise ValueError("observational source limits/lifetime or excluded pools changed")
    result["observed_before"] = state
    sample = observed_cache_sample(client, state, result)
    final = observe(client, args, module)
    result["observed_sample"] = sample
    result["endpoint_after"] = final
    if (final["resource_handle"] != state["resource_handle"]
            or final["wrapper"]["hud"]["handle"] != state["wrapper"]["hud"]["handle"]
            or final["limits"] != expected["limits"]
            or final["scalars"][2:] != result["original"]["scalars"][2:]
            or final["recovery_fractions"][2:] != result["original"]["recovery_fractions"][2:]):
        raise ValueError("observational endpoint owner/source changed")
    sample["final_fraction_copies_coherent"] = all(
        abs(a - b) <= 0.00002 for a, b in zip(final["scalars"][:2], final["recovery_fractions"][:2]))
    sample["coherent_source_cache_bracket"] &= sample["final_fraction_copies_coherent"]
    if require_coherent and not sample["coherent_source_cache_bracket"]:
        raise ValueError("observed current/cache equation differs")
    result["endpoint_guard_finished_unix"] = time.time()
    return final


def bracket_endpoint(client, args, module, result, expected):
    final = observe(client, args, module)
    result["endpoint_after"] = final
    if (final["resource_handle"] != result["original"]["resource_handle"]
            or final["limits"] != expected["limits"] or final["scalars"] != expected["scalars"]
            or final["recovery_fractions"] != expected["recovery_fractions"]):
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


def full_health_baseline(client, state, sample):
    """Require the explicit notified full-health/zero-shield A recipient."""
    cache = sample["cache_values"]
    if (not sample["coherent_source_cache_bracket"]
            or abs(sample["normalized_cache"][0] - 1.0) > FRACTION_TOLERANCE
            or abs(state["scalars"][1] - 1.0) > FRACTION_TOLERANCE
            or abs(cache[2]) > 0.002
            or abs(state["limits"][1] * state["scalars"][0]) > 0.002):
        raise ValueError("full-health baseline requires coherent full health and zero shield")
    flags = notification_flags(client, state)
    if flags["byte303"] != 1 or flags["byte307"] != 1:
        raise ValueError("full-health baseline requires the retained normal refresh state")
    return {"cache_values": cache, "source_fractions": state["scalars"][:2],
            "normal_notification_flags": flags, "qualified_unix": time.time()}


def journal_supports_partial_limits(previous, current, original, allowed_limits):
    """A failed own batch may leave only a journal-supported prefix applied."""
    if (not previous.get("journal_created") or not previous.get("write_started_unix")
            or previous.get("phase") not in ("health-A-prepare", "health-B", "health-A2", "restore")):
        return False
    prior = previous.get("before", {})
    if (prior.get("component") != current["component"]
            or prior.get("resource_handle") != original["resource_handle"]
            or prior.get("scalar_rows") != current["scalar_rows"]
            or prior.get("recovery_addresses") != current["recovery_addresses"]
            or prior.get("limits") not in allowed_limits):
        return False
    if not all(math.isfinite(value) and 0 <= value <= 1
               for value in prior.get("scalars", []) + prior.get("recovery_fractions", [])):
        return False
    target = target_for(original, previous["phase"], prior)
    if previous.get("expected") != target or target["limits"] not in allowed_limits:
        return False
    addresses = ([current["component"] + offset for offset in OFFSETS]
                 + current["scalar_rows"][:2] + current["recovery_addresses"][:2])
    prior_values = prior["limits"] + prior["scalars"][:2] + prior["recovery_fractions"][:2]
    target_values = target["limits"] + target["scalars"][:2] + target["recovery_fractions"][:2]
    writes = [["write32", address, float_word(value)]
              for address, value, old in zip(addresses, target_values, prior_values) if value != old]
    if previous.get("writes") != writes:
        return False
    planned = {address: word for _, address, word in writes}
    for address, value, old in zip(addresses[:4], current["limits"], prior["limits"]):
        word = float_word(value)
        if word != float_word(old) and planned.get(address) != word:
            return False
    return True


def run(client, args, module, result):
    before = observe(client, args, module)
    result["before"] = before
    result["lifetime"] = {key: getattr(args, key) for key in ("pid", "start_ticks", "owner", "character")}
    if args.phase == "inspect":
        if (tuple(before["limits"]) not in BASELINES
                or before["scalars"] != [1.0] * 4
                or before["recovery_fractions"][:2] != [1.0, 1.0]):
            raise ValueError("unassisted full original required")
        result["original"] = {key: before[key] for key in ("limits", "scalars", "resource_handle", "recovery_fractions")}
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
    if (tuple(original["limits"]) not in BASELINES or original["scalars"] != [1.0] * 4
            or original["recovery_fractions"][:2] != [1.0, 1.0]):
        raise ValueError("receipt original is outside qualified baselines")
    if before["resource_handle"] != original["resource_handle"]:
        raise ValueError("receipt component generation differs")
    if args.phase != "restore":
        if (previous["phase"] not in PREVIOUS_PHASES[args.phase]
                or previous["status"] not in (
                    "qualified_original", "applied_coherent_endpoint", "observed_coherent_endpoint",
                    "prepared_source_pending_notification")):
            raise ValueError("previous phase was not qualified")
        expected = previous["expected"]
        if args.phase == "health-A-prepare":
            if expected != {key: original[key] for key in ("limits", "scalars", "recovery_fractions")}:
                raise ValueError("normal notification requires the full original receipt")
            before = observed_endpoint(client, args, module, result, expected)
            sample = result.pop("observed_sample")
            result["before"] = before
        else:
            deadline = time.monotonic() + args.notifier_timeout
            while True:
                before = observed_endpoint(client, args, module, result, expected,
                                           require_coherent=args.phase not in ("health-A-observe", "health-A-full-observe"))
                sample = result.pop("observed_sample")
                if sample["coherent_source_cache_bracket"]:
                    break
                if time.monotonic() >= deadline:
                    raise ValueError("ordinary notification did not produce a coherent A cache; no field action")
                time.sleep(0.04)
            result["observed_prewrite_sample"] = sample
            result["before"] = before
        result["cache_before"] = sample
        if args.phase in ("health-A-observe", "health-A-full-observe"):
            # Read only after the caller's ordinary notifier. Source setup is
            # not a HUD endpoint until its current/max equation qualifies.
            result["expected"] = expected
            result["normal_notification_flags"] = notification_flags(client, before)
            if sample["cache_values"][0] <= 0 or abs(sample["cache_values"][2]) > 0.002:
                raise ValueError("health recipient requires zero shield and positive health")
            if args.phase == "health-A-full-observe":
                result["full_health_baseline"] = full_health_baseline(client, before, sample)
            elif not 0.5 <= sample["normalized_cache"][0] <= 0.85:
                raise ValueError("natural A is not a sensitive partial-health endpoint")
            result["observed_sample"] = sample
            result["status"] = "observed_coherent_endpoint"
            return
    else:
        allowed_limits = [target_for(original, phase)["limits"] for phase in ("restore", "health-A-prepare", "health-B")]
        if before["limits"] not in allowed_limits:
            if not journal_supports_partial_limits(previous, before, original, allowed_limits):
                raise ValueError("foreign or unjournaled partial limits prevent restoration")
            result["partial_restore_authority"] = {
                "phase": previous["phase"], "observed_limits": before["limits"],
                "prior_limits": previous["before"]["limits"], "target_limits": previous["expected"]["limits"],
            }
    if args.phase in ("health-B", "health-A2"):
        # A prior A receipt cannot authorize treatment after natural recovery.
        # Both the fresh cache bracket and final source must expose health.
        cache = sample["cache_values"]
        if args.phase == "health-B" and previous["phase"] == "health-A-full-observe":
            if not previous.get("full_health_baseline"):
                raise ValueError("explicit full-A observation receipt required")
            result["fresh_full_health_baseline"] = full_health_baseline(client, before, sample)
        elif (not 0 < cache[0] < cache[1] or abs(cache[2]) > 0.002
                or not 0 < before["scalars"][1] < 1
                or abs(before["limits"][1] * before["scalars"][0]) > 0.002):
            raise ValueError("fresh prewrite partial health requires zero shield")
        result["prewrite_health_sensitivity"] = {
            "cache_values": cache,
            "final_source_fractions": before["scalars"][:2],
            "qualified_unix": time.time(),
        }
    target = target_for(original, args.phase, before)
    result["expected"] = target
    component = before["component"]
    addresses = ([component + offset for offset in OFFSETS] + before["scalar_rows"][:2]
                 + before["recovery_addresses"][:2])
    current = before["limits"] + before["scalars"][:2] + before["recovery_fractions"][:2]
    wanted = target["limits"] + target["scalars"][:2] + target["recovery_fractions"][:2]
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
    if args.phase == "restore" and not all(
            math.isfinite(word_float(word)) and 0 <= word_float(word) <= 1 for word in last_words[4:]):
        raise ValueError("invalid fraction changed immediately before restoration")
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
    write_finished_monotonic = time.monotonic()
    after = observe(client, args, module)
    result["after"] = after
    if after["limits"] != target["limits"]:
        raise ValueError("native target did not retain exact limit values")
    if args.phase == "health-A-prepare":
        elapsed = time.monotonic() - write_finished_monotonic
        requested = target["scalars"][1]
        measured = after["scalars"][1]
        recovery = after["recovery_fractions"][1]
        result["preparation_recovery_observation"] = {
            "requested_health_fraction": requested,
            "measured_health_fraction": measured,
            "measured_recovery_fraction": recovery,
            "seconds_since_write_return": elapsed,
            "maximum_seconds": PREPARATION_MAX_SECONDS,
            "maximum_fraction_increase": PREPARATION_MAX_RECOVERY,
            "scope": "Fresh sampled recovery within conservative gates; no continuous bound or unchanged requested fraction.",
        }
        lower = requested - FRACTION_TOLERANCE
        upper = requested + PREPARATION_MAX_RECOVERY + FRACTION_TOLERANCE
        if (not 0 <= elapsed <= PREPARATION_MAX_SECONDS
                or not lower <= measured <= upper
                or abs(measured - recovery) > FRACTION_TOLERANCE
                or after["scalars"][0] != target["scalars"][0]
                or after["recovery_fractions"][0] != target["recovery_fractions"][0]
                or after["scalars"][2:] != target["scalars"][2:]
                or after["recovery_fractions"][2:] != target["recovery_fractions"][2:]):
            raise ValueError("prepared source exceeds bounded coherent recovery observation")
        # The prepared source deliberately precedes the ordinary notifier.
        # This is not a visible/coherent HUD result and cannot authorize B.
        result.pop("endpoint_after", None)
        result["preparation_guard_after"] = after
        result["status"] = "prepared_source_pending_notification"
        result["cache_not_yet_qualified"] = cache_sample(client)
        return
    if args.phase != "restore":
        samples = result["observed_cache_samples"] = []
        for _ in range(8):
            observed_endpoint(client, args, module, result, target, require_coherent=False)
            samples.append(result["observed_sample"])
            if samples[-1]["coherent_source_cache_bracket"]:
                if abs(samples[-1]["cache_values"][2]) > 0.002:
                    raise ValueError("shield recovery obscures the health-only recipient")
                result["status"] = "observed_coherent_endpoint"
                return
            time.sleep(0.04)
        raise ValueError("observed current/cache endpoint unqualified; restore original")
    if (after["scalars"] != target["scalars"]
            or after["recovery_fractions"] != target["recovery_fractions"]):
        raise ValueError("original fraction restoration did not retain exact values")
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
    result = {"id": "P12-health-dual1006", "phase": args.phase,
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
    return 0 if result["status"] in ("qualified_original", "applied_coherent_endpoint", "observed_coherent_endpoint", "prepared_source_pending_notification") else 2


if __name__ == "__main__":
    raise SystemExit(main())
