#!/usr/bin/env python3
"""Seal the closed, source-bound Lair player-token prompt contrast."""
import copy
import hashlib
import json
from pathlib import Path
import shutil
import sys


ROOT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001")
PROBE = ROOT / "probe/player-tokens002"
CASE = PROBE / "case001"
OUT = ROOT / "bundles/f12-player-tokens002-final001"
sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/source/tools")
from analyze_story_sensors import frames, sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def load(path):
    return json.loads(path.read_text())


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def save(name, value):
    with (OUT / name).open("x") as output:
        json.dump(value, output, indent=2)
        output.write("\n")


def field(fields, offset):
    match, = [entry for entry in fields if entry["offset"] == offset]
    assert match["present"]
    return match["value"]


def token_values(fields):
    vector = field(field(fields, "3c"), "c")
    values = [field(entry, "4") for entry in field(vector, "4")]
    assert field(vector, "0") == len(values) <= 8
    return values


def without_tokens(fields):
    result = copy.deepcopy(fields)
    for entry in field(field(result, "3c"), "c"):
        if entry["offset"] == "0":
            entry["value"] = 0
        elif entry["offset"] == "4":
            entry["value"] = []
    return result


OUT.mkdir(exist_ok=False)
closure = load(PROBE / "closure.json")
assert closure["emulator_stopped"] and closure["server_stopped"] and closure["original_launchers_restored"]
assert not closure["assists_used"] and closure["token_list_restored"] and closure["full_player_authority_restored"]
completed = load(CASE / "completed.json")
assert completed["baseline"]["effective"] == completed["final"] and not (CASE / "failure.json").exists()
trace = Path(closure["source_trace"])
assert digest(trace) == closure["trace_sha256"]
shutil.copy2(trace, OUT / "trace-snapshot.jsonl")
shutil.copytree(CASE, OUT / "case")
for name in ("closure.json", "initial-context.json", "qualified-console.json", "qualified-tokens.json",
             "pre-control-capture.json", "pre-control-publish.json", "pre-control-native.json", "positive-oracle.json"):
    shutil.copy2(PROBE / name, OUT / name)
for source, destination in (("player-tokens002-ammo-before.png", "input-before.png"),
                            ("player-tokens002-ammo-after.png", "input-after.png"),
                            ("player-tokens002-control-positive.png", "pre-control-positive.png")):
    shutil.copy2(ROOT / "client" / source, OUT / destination)
for name in ("read_lair_player_tokens.py", "read_lair_filter_reference.py", "run_lair_player_tokens002.py"):
    shutil.copy2(ROOT / "tools" / name, OUT / name)
elf = Path("/home/nickgregory/d1-shared-runtime/current-ps3-1.24/config-lower/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf")
assert digest(elf) == "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c"
native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
target = ("4786c0e0", 12, 5)
receipt_paths = [PROBE / "pre-control-publish.json"]
receipt_paths += [CASE / name for name in ("TOKEN002-N-same-token-publish.json", "TOKEN002-B-remove-publish.json", "TOKEN002-C-restore-restore.json")]
wanted_sequences = {load(path)["result"]["sensor_sequence_after"] for path in receipt_paths}
publications, native_publications = [], []
for connection, frame in frames(OUT / "trace-snapshot.jsonl"):
    packet = bytes.fromhex(frame["payload_hex"])
    if (connection != 3 or frame["direction"] != "server_to_client" or frame["id"] != 9
            or len(packet) < 17 or int.from_bytes(packet[9:13], "big") != 5):
        continue
    selected = sensor_records(packet[17:], True)
    matching = [record for record in selected["records"]
                if (record["key"], record["variant"], record["index"]) == target]
    if not matching:
        continue
    record, = matching
    publications.append(dict(connection=connection, original_frame=frame, selected=selected, target_record=record))
    if selected["sequence"] not in wanted_sequences:
        continue
    bits = Bits(bytes.fromhex(record["payload_hex"]))
    reset, authority_present = bool(bits.u(1)), bool(bits.u(1))
    authority = native.read(bits, 0x808022A5) if authority_present else None
    sensed = bool(bits.u(1))
    assert not sensed and bits.pos == record["bits"]
    native_publications.append(dict(connection=connection, frame=frame["frame_order"], sequence=selected["sequence"],
                                    epoch=selected["epoch"], reset=reset, authority_present=authority_present,
                                    sensed_present=sensed, consumed_bits=bits.pos, native_fields=authority,
                                    tokens=token_values(authority) if authority_present else None))
save("all-original-player-publications.json", publications)
save("native-treatment-player-publications.json", dict(elf_sha256=digest(elf), records=native_publications,
    scope="Exact four successful receipt joins. Earlier non-treatment optional F12 records remain raw in all-original-player-publications.json."))
joins = []
for path in receipt_paths:
    receipt = load(path)
    assert receipt["status"] == "written"
    result = receipt["result"]
    publication, = [row for row in publications if row["selected"]["sequence"] == result["sensor_sequence_after"]
                     and row["selected"]["epoch"] == result["epoch"]]
    record = publication["target_record"]
    assert record["bits"] == result["committed_record_bits"] and record["payload_hex"] == result["committed_record_hex"]
    decoded, = [row for row in native_publications if row["frame"] == publication["original_frame"]["frame_order"]]
    assert decoded["reset"] and decoded["authority_present"] and not decoded["sensed_present"]
    expected = copy.deepcopy(result["before"]["effective"])
    expected["ObjectTokens"] = result["committed"]["ObjectTokens"]
    assert expected == result["committed"]
    joins.append(dict(case_id=receipt["case_id"], original_frame=publication["original_frame"],
                      connection=3, selected=publication["selected"], native=decoded,
                      receipt_sha256=digest(path), typed_before=result["before"], committed=result["committed"]))
assert len(joins) == 4
assert [join["native"]["tokens"] for join in joins] == [[0x1C450A3D], [0x1C450A3D], [], [0x1C450A3D]]
controls = [join["native"]["native_fields"] for join in joins]
assert controls[0] == controls[1] == controls[3]
assert without_tokens(controls[1]) == without_tokens(controls[2])
save("original-wire-native-joins.json", joins)
phases = []
held = None
for phase, tokens in (("Q-positive", [0x1C450A3D]), ("A-controlled", [0x1C450A3D]), ("B-removed", []), ("C-restored", [0x1C450A3D])):
    for boundary in ("before", "after"):
        player = load(CASE / phase / (boundary + "-tokens.json"))
        console = load(CASE / phase / (boundary + "-console.json"))
        assert player["qualified"] and console["qualified"] and player["native"]["tokens"] == tokens
        current = dict(guardian=player["guardian"], player_resource_handle=player["native"]["player_resource_handle"],
                       provider_handle=player["native"]["provider_handle"], provider_offset=player["native"]["provider_offset"],
                       player_index=player["native"]["player_index"], character_key=player["native"]["character_key"],
                       other_cache=player["native"]["non_token_authority_words"],
                       controller=console["controller"], filter=console["native_filter"], component_handle=console["component_handle"],
                       pose={key: player["player"][key] for key in ("position", "angles", "quaternion")})
        if held is None:
            held = current
        assert current == held
    phases.append(dict(phase=phase, tokens=tokens, image="case/" + phase + "/original.png",
                       image_sha256=digest(CASE / phase / "original.png")))
save("native-bracket-summary.json", dict(phases=phases, held=held, observations=16,
                                        inactive_token_storage="Unused vector slots are preserved raw but excluded from semantic equality."))
save("manifest.json", dict(id="actors::runtime.f12.object_token_console_prompt", source_id="sym_88a9574c3c6b125f80588d1a",
                           canonical_case="actors::go.bap.PlayerSensorState.ObjectTokens", status="awaiting independent root review",
                           claim="Removing the owned token from the held Lair Hash-filter context removes Deploy Ghost; exact list restoration restores it. Same-token controls leave it visible.",
                           context=completed["identity"], source_trace=closure["source_trace"], trace_sha256=closure["trace_sha256"],
                           binary_sha256="56e50d055ed2a7a2f652f4f2dcb7035f4a481adc959329cd4e6d76d6b2b4fea6",
                           actual_publications=[dict(case_id=row["case_id"], frame=row["native"]["frame"], sequence=row["native"]["sequence"],
                                                     bits=row["native"]["consumed_bits"], tokens=row["native"]["tokens"],
                                                     all_record_keys=[(r["key"], r["variant"], r["index"]) for r in row["selected"]["records"]]) for row in joins],
                           phases=phases, closure="closure.json", limits=[
                               "One owned player token and one Lair console. No arbitrary identifier, team, ownership-permission, carry, scan or completion claim.",
                               "Ordinary full-authority Reset=true held on every publication; sensed state absent. All other native F12 fields and received cache words held.",
                               "First qualification lifetime idle-expired without a token publication; wrong-receiver reads and refusal are preserved outside this measured bundle.",
                               "Fixed old level40/335 loadout is diagnostic, not retail item-level or Attack evidence."]))
ledger = [dict(path=str(path.relative_to(OUT)), bytes=path.stat().st_size, sha256=digest(path))
          for path in sorted(OUT.rglob("*")) if path.is_file()]
save("artifact-hashes.json", ledger)
print(json.dumps(dict(bundle=str(OUT), files=len(ledger), manifest_sha256=digest(OUT / "manifest.json"),
                      ledger_sha256=digest(OUT / "artifact-hashes.json"), frames=[row["native"]["frame"] for row in joins])))
