#!/usr/bin/env python3
"""Build compact independent capture constraints, without a candidate simulator."""
import hashlib
import json
from pathlib import Path

HERE = Path(__file__).resolve().parent
PRIOR = HERE.parent / "restoration"
rows = json.loads((HERE / "retail-rows-v3.json").read_text())
source = json.loads((PRIOR / "ambush-source-followup.json").read_text())
prior = json.loads((PRIOR / "ambush-followup.json").read_text())


def key(sensor):
    return f"{sensor['key']:08x}:{sensor['variant']}:{sensor['index']}"


def inputs(frame, sensor):
    return [dict(frame=row["frame"], context=row["context"],
                 original_payload_sha256=row["original_payload_sha256"],
                 body_hex=row["sense_body_hex"], **record)
            for row in rows if row["direction"] == "input" and row["frame"] == frame
            for record in row["records"] if key(record["record"]["sensor"]) == sensor]


bindings = []
for stem, squad, objective, monitor, timer, definition, monitor_config, timer_config in (
        ("comms01", 30, 31, 63, 62, "80ccab05", "80ccaa75", "80cca994"),
        ("cablehive01", 46, 47, 61, 60, "80ccab0e", "80ccaa74", "80cca993")):
    squad_source = next(x for x in source["definitions"] if x["tag"] == definition)
    volume = next(x for x in source["volumes"] if stem in x["name"])
    bindings.append(dict(
        name=f"amb_ambush_{stem}", catalog="patrol_world", registry="d7f68da0",
        map_bubble=7, state_index=0, source_scene="ae426d94", runtime_scene="15adf7d2", current_slice=56,
        squad=f"d7f68da0:1:{squad}", objective=f"d7f68da0:3:{objective}",
        monitor=f"d7f68da0:28:{monitor}", timer=f"d7f68da0:17:{timer}",
        source_definition=definition, definition_sha256=squad_source["sha256"],
        member_hashes=[x["name_hash"] for x in squad_source["members"]],
        monitor_config=monitor_config, timer_config=timer_config,
        volume=volume, requested_increment=[1, 2],
        limits="Counts come from four original demand changes, not candidate-array lengths. "
               "Volume/source reference establishes identity, not a recovered original server callback."))

constraints = []
for bracket in prior["activation_brackets"]:
    record = inputs(bracket["input"], bracket["monitor"])
    assert len(record) == 1 and record[0]["typed_valid"]
    monitor = record[0]["monitor_state"]
    assert monitor["AnyMatched"] and monitor["MatchedCount"] == 1
    constraints.append(dict(**bracket, original_input=record[0]))

negative = inputs(3120, "d7f68da0:28:63")
assert len(negative) == 1
assert not any(row["direction"] == "output" and 3120 <= row["frame"] < 3408
               and any(r.get("sensor", {}).get("variant") == 1
                       and r.get("sensor", {}).get("index") == 30
                       and "authority_fields" in r
                       and r["authority_fields"][3]["Present"]
                       for r in row["records"]) for row in rows)
spent = inputs(3213, "d7f68da0:1:30")
assert len(spent) == 1 and spent[0]["squad_state"]["ConsumedByTemplate"] == [1, 2]

fixture = dict(
    format_version=1, source_capture=prior["source_capture"],
    source_object=dict(tag="80cc2fbf", registry="d7f68da0",
                       sha256="0fc989ec3ecda502ba619acec4e41e7774183991f82efd0dc3d2763633ee0da7"),
    bindings=bindings, activation_brackets=constraints,
    suppressed_reentry=dict(input=negative[0], no_new_demand_before=3408,
                            retained_target=[1, 2], retained_consumed=[0, 0]),
    consumed_before_refill=spent[0], original_demand_changes=prior["original_demand_changes"],
    population_semantics=dict(
        consumed="Depleted spawn quota, including unsuccessful spawns and retired actors; not kills.",
        field3="Reference-matched actor count, not total living population.",
        repeated_quota="One demonstrated same-generation refill adds [1,2] after [1,2] consumed. "
                       "This does not establish an original global budget or unlimited cumulative target.",
        first_generation="Local first allocation must use existing world generation/seed machinery; "
                         "original sparse generation0 is a capture fact, not a required implementation constant."),
    timer_limits=dict(
        original_changes=prior["monitor_filter_and_timer_changes"],
        stop_brackets=[dict(alert_frame=2420, alert_state=2, stop_frame=2431,
                            start_sample=528, stop_sample=568),
                       dict(alert_frame=3156, alert_state=3, stop_frame=3158,
                            start_sample=1484, stop_sample=1574),
                       dict(alert_frame=3430, alert_state=2, stop_frame=3433,
                            start_sample=1979, stop_sample=2019)],
        counterexamples=["Second comms exit3103 and re-entry3120 precede stop3158.",
                         "Cable exit3345 does not stop its timer: full refresh3631 retains Running/sample1665."],
        interpretation="Stop correlates with alert changes, but its original producer is unresolved. "
                       "Neither 300-tick expiry nor exit is a proven spawn/cooldown callback. No F17 action proposed."))
if (HERE / "runtime-source-join-v2.json").exists():
    fixture["runtime_source_join"] = json.loads((HERE / "runtime-source-join-v2.json").read_text())
(HERE / "capture-source-constraints.json").write_text(json.dumps(fixture, indent=2) + "\n")

elf = Path(".d1/ps3-capture/EBOOT.1.24.ca.elf").read_bytes()
assert hashlib.sha256(elf).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
contract = dict(
    elf_sha256=hashlib.sha256(elf).hexdigest(),
    patch_manifest="progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json",
    method="Read-only/noanalysis Ghidra; temporary function/prologue normalization discarded. "
           "No emulator, runtime calls, game writes or saved project changes.",
    proofs=[dict(role=role, start=f"{start:08x}", end_exclusive=f"{end:08x}",
                 code_sha256=hashlib.sha256(elf[start-0x10000:end-0x10000]).hexdigest())
            for role, start, end in (("elapsed_ms_getter", 0xc15080, 0xc15198),
                                     ("remaining_ms_getter", 0xc15198, 0xc152ac),
                                     ("expiry_predicate", 0xc15510, 0xc15654))],
    state_contract="When stopped, sampled elapsed/remaining stay retained. When running, "
                   "advance is ceil((scene_now-SampleTick)*Rate), elapsed clamps to min/max, "
                   "remaining subtracts that elapsed advance. Expiry tests computed remaining milliseconds<1.",
    source_contract="F17 definition8080075c inherits68B80800489 without additional fields; "
                    "configs80cca993/994 declare authority80800725 and no sensed schema. "
                    "Neither declares300ticks or an expiry callback. d7f scoped controller roster "
                    "contains no event/expression component joining these monitor/timer/squad resources.",
    limits=["Getter semantics do not recover the original server producer.",
            "Nearby c100b0 full36B copy and c10078 initialization fit the timer shape but lack "
            "an independent constructor/type join; retained as research only, not proof.",
            "timer-type-join-initial.log contains a failed BSS read; it provides no initial-value evidence.",
            "Do not turn a captured initial300tick value into a server respawn deadline."])
(HERE / "timer-native-contract.json").write_text(json.dumps(contract, indent=2) + "\n")
print(f"{len(bindings)} bindings; {len(constraints)} positive brackets; one suppressed re-entry; native getter limits pinned")
