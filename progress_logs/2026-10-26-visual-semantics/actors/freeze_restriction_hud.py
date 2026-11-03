#!/usr/bin/env python3
"""Seal the stopped living restriction contrast from original wire and frames."""
import hashlib
import json
from pathlib import Path
import shutil
import sys

ROOT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001")
PROBE = ROOT / "probe/b9-restriction-hud002"
OUT = ROOT / "bundles/restriction-hud001"
TOOLS = Path("/tmp/d1-visual-semantics-20261026/source/tools")
ELF = Path("/home/nickgregory/d1-shared-runtime/current-ps3-1.24/config-lower/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf")
sys.path.insert(0, str(TOOLS))
from analyze_story_sensors import frames, sensor_records
from decode_bap_schema_bits import BitReader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def load(path):
    return json.loads(path.read_text())


def save(name, value):
    with (OUT / name).open("x") as stream:
        json.dump(value, stream, indent=2)
        stream.write("\n")


class Bits(BitReader):
    def u(self, width):
        return self.read_uint(width)


OUT.mkdir(exist_ok=False)
closure = load(ROOT / "source/private-build9/closure.json")
source_trace = Path(closure["trace"])
assert digest(source_trace) == closure["trace_sha256"]
assert closure["server_inspect"]["Running"] is False
assert closure["assist_restoration"]["status"] == "restored"
assert closure["assist_restoration"]["owner"] == 2130411529
assert closure["assist_restoration"]["requested"] == [65, 65, 85, 85]
shutil.copy2(source_trace, OUT / "trace-snapshot.jsonl")
save("closure.json", closure)
assert digest(ELF) == "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c"
native_reader = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
publications = []
for connection, frame in frames(OUT / "trace-snapshot.jsonl"):
    packet = bytes.fromhex(frame["payload_hex"])
    if (frame["id"] != 9 or frame["direction"] != "server_to_client"
            or len(packet) < 17 or int.from_bytes(packet[9:13], "big") != 5):
        continue
    selected = sensor_records(packet[17:], True)
    target = [r for r in selected["records"]
              if (r["key"], r["variant"], r["index"]) == ("4786c0e0", 34, 1)]
    if target:
        assert len(target) == 1 and connection == 1
        publications.append({"connection": connection, "original_frame": frame,
                             "selected_response_body_hex": packet[17:].hex(), "selected": selected})
save("all-original-f34-publications.json", publications)

joined = []
for phase, expected in (("A-false", False), ("B-true", True),
                        ("C-false", False), ("D-policy-restored", True)):
    receipt = load(PROBE / f"B9R2-{phase}-WRITE-001.json")
    result = receipt["result"]
    assert receipt["status"] == "written"
    assert result["committed"]["RespawnRestricted"] is expected
    assert result["held_lifetime"] == result["lifetime_after"]
    matches = [r for r in publications if r["selected"]["epoch"] == result["epoch"]
               and r["selected"]["sequence"] == result["sensor_sequence_after"]]
    assert len(matches) == 1
    joined.append({"phase": phase, "receipt": receipt, "original": matches[0]})
first_time = load(PROBE / "S-policy-true/samples.json")[0]["before"]["time"]
baseline = max((r for r in publications if r["original_frame"]["frame_ts"] < first_time),
               key=lambda r: r["original_frame"]["frame_order"])
measured = [{"phase": "S-policy-true", "original": baseline}] + joined
save("joined-publications.json", measured)

decoded = []
held_lifetime = None
held_restriction_tail = None
for row in measured:
    records = row["original"]["selected"]["records"]
    item = {"phase": row["phase"], "frame": row["original"]["original_frame"]["frame_order"],
            "sequence": row["original"]["selected"]["sequence"], "records": []}
    for family, index, schema in ((34, 1, 0x808004A4), (16, 3, 0x808008A3)):
        record, = [r for r in records if (r["key"], r["variant"], r["index"]) == ("4786c0e0", family, index)]
        bits = Bits(bytes.fromhex(record["payload_hex"]))
        reset, present = bits.u(1), bits.u(1)
        assert present == 1
        fields = native_reader.read(bits, schema)
        assert bits.nbit == record["bits"]
        assert reset == 0
        item["records"].append({"record": record, "schema": f"{schema:08x}", "reset": reset,
                                "authority_present": present, "fields": fields, "consumed_bits": bits.nbit})
        if family == 34:
            expected = row["phase"] not in ("A-false", "C-false")
            assert fields[0] == {"offset": "0", "present": True, "value": int(expected)}
            if held_restriction_tail is None:
                held_restriction_tail = fields[1:]
            assert fields[1:] == held_restriction_tail
        else:
            if held_lifetime is None:
                held_lifetime = fields
            assert fields == held_lifetime
    decoded.append(item)
save("native-s05-decode.json", {"elf_sha256": digest(ELF), "records": decoded,
    "claim": "All five actual F34 records differ only at authority offset 0; F16 authority fields are equal. Native descriptors consume each entire original record."})

before = load(PROBE / "B9R2-AUTHORITY-BEFORE-001.json")["result"]
after = load(PROBE / "B9R2-AUTHORITY-AFTER-001.json")["result"]
for key in ("session_id", "current", "epoch", "occurrence", "generation", "catalog", "activity"):
    assert before[key] == after[key]
changes = [key for key in set(before["states"]) | set(after["states"])
           if before["states"].get(key) != after["states"].get(key)]
assert set(changes) <= {"4786c0e0:15:0"}
save("authority-diff.json", {"before": before, "after": after, "changed_keys": sorted(changes),
    "claim": "F34, F16 and all actor/device authority states are restored exactly; any normal F15 update is preserved."})

pose = None
binding = None
representatives = []
phases = (("S-policy-true", True, 2), ("A-false", False, 4), ("B-true", True, 4),
          ("C-false", False, 4), ("D-policy-restored", True, 2))
for phase, expected, count in phases:
    samples = load(PROBE / phase / "samples.json")
    assert len(samples) == count
    for sample in samples:
        assert digest(PROBE / phase / sample["image"]) == sample["sha256"]
        for side in ("before", "after"):
            bracket = sample[side]
            current_pose = {k: bracket["player"][k] for k in ("position", "head_position", "quaternion", "angles", "camera")}
            if pose is None:
                pose, binding = current_pose, bracket["entries"]
            assert current_pose == pose and bracket["entries"] == binding
            assert bracket["process"] == [215689, 463335782] and bracket["guardian"] == 2130411529
            assert bracket["current"] == 152
            assert bracket["native"] == {"lifetime_phase": 3, "lifetime_map": 19, "restriction": int(expected),
                                          "unknown01": 1, "unknown02_raw": 0, "timer_running": 0}
            cache = bracket["cache"]
            assert cache["restricted"] is expected and cache["timer_boolean0"] is expected
            assert cache["outside_map_status"] is False and cache["timer_running"] is False
            assert cache["timer_remaining"] == 0 and cache["timer_total"] == 4
    sample = samples[0]
    source = PROBE / phase / sample["image"]
    name = f"representative-{phase}.png"
    shutil.copy2(source, OUT / name)
    representatives.append({"phase": phase, "source_original": str(source), "bundle_original": name,
                            "sha256": digest(source), "sample": sample})
save("representative-brackets.json", representatives)
for source in (ROOT / "source/private-build9/reader-preflight-refusal001/refusal.json",
               ROOT / "source/private-build9/controller-definition-layouts.json",
               ROOT / "source/private-build9/build-receipt.json", PROBE / "completed.json"):
    shutil.copy2(source, OUT / source.name)
ledger_paths = set(p for p in OUT.iterdir() if p.is_file())
ledger_paths.update(p for p in PROBE.rglob("*") if p.is_file())
ledger_paths.update(p for p in (ROOT / "source/private-build9").iterdir() if p.is_file())
for name in ("b9-player-limit-scale001.json", "b9-player-limit-restored001.json"):
    ledger_paths.add(ROOT / "assist" / name)
ledger = [{"path": str(p), "bytes": p.stat().st_size, "sha256": digest(p)} for p in sorted(ledger_paths)]
save("artifact-hashes.json", ledger)
manifest = {"case_id": "actors::runtime.f34.living_restriction_skull_hud",
    "canonical_case_id": "presentation::HardWipeState.RespawnRestricted",
    "source_ids": ["sym_6ddc68a1bc23f746b760d69f"], "status": "scoped causal result pending root review",
    "claim": "With the same living player, camera, timer and matched Lair lifetime, false removes the skull beside the top bar; true restores it. Repeated false and explicit clearing to the ordinary true policy reproduce both endpoints.",
    "limits": ["Living skull indicator only; no death, revive delay, wipe countdown, timer visibility or party behavior claim.",
               "The normal publisher reasserts unchanged F16 with F34. All other F34 fields and all decoded F16 fields match across the five actual original publications.",
               "The cached native Boolean is supporting evidence. Actual original screenshots establish the visible effect. Broad lighting and shield-bar brightness changes are not attributed to this field.",
               "A disclosed unearned level/loadout fixture and fixed 100x player-limit assist were held during the contrast; assist restoration succeeded on the same player lifetime.",
               "The initial read-only preflight refused a runtime-class/definition-header mismatch before any capture/set. Its originals and exact tagged-source correction are retained. No game restart or guard weakening was used."],
    "session": before["session_id"], "current": 152, "epoch": 0, "occurrence": 2,
    "guardian": 2130411529, "process": [215689, 463335782], "image_count": 16, "bracket_count": 32,
    "s05_frames": [r["frame"] for r in decoded], "s05_sequences": [r["sequence"] for r in decoded],
    "source_trace": str(source_trace), "trace_sha256": closure["trace_sha256"],
    "camera_and_player_pose_held": pose, "sensor_bindings_held": binding,
    "representative_originals": [{k: r[k] for k in ("phase", "source_original", "bundle_original", "sha256")} for r in representatives],
    "authority_changed_keys_after_restoration": sorted(changes), "closure": closure,
    "artifact_ledger_sha256": digest(OUT / "artifact-hashes.json")}
save("manifest.json", manifest)
print(json.dumps({"output": str(OUT), "s05_frames": manifest["s05_frames"],
                  "s05_sequences": manifest["s05_sequences"], "artifacts": len(ledger),
                  "manifest_sha256": digest(OUT / "manifest.json"), "ledger_sha256": manifest["artifact_ledger_sha256"]}))
