#!/usr/bin/env python3
"""Seal original SABER Enabled/glyph evidence; keep prompt meaning unresolved."""
import hashlib
import json
from pathlib import Path
import shutil
import sys

ROOT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001")
PROBE = ROOT / "probe/f63-saber-enabled002"
SETUP = ROOT / "probe/f63-saber-enabled001"
OUT = ROOT / "bundles/f63-saber-enabled-glyph001"
sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/source/tools")
from analyze_story_sensors import frames, sensor_records
from decode_bap_schema_bits import BitReader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


def load(path):
    return json.loads(path.read_text())


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def save(name, value):
    with (OUT / name).open("x") as stream:
        json.dump(value, stream, indent=2)
        stream.write("\n")


class Bits(BitReader):
    def u(self, width):
        return self.read_uint(width)


OUT.mkdir(exist_ok=False)
closure = load(ROOT / "source/ghost-link-enabled001/closure.json")
assert closure["emulator_stopped"] and closure["server_stopped"] and not closure["assists_used"]
source_trace = Path(closure["source_trace"])
assert digest(source_trace) == closure["trace_sha256"]
shutil.copy2(source_trace, OUT / "trace-snapshot.jsonl")
save("closure.json", closure)
elf = Path("/home/nickgregory/d1-shared-runtime/current-ps3-1.24/config-lower/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf")
assert digest(elf) == "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c"
reader = NativeSchemaReader(ElfImageClient(elf, 0x10000))
publications = []
all_frames = list(frames(OUT / "trace-snapshot.jsonl"))
for connection, frame in all_frames:
    packet = bytes.fromhex(frame["payload_hex"])
    if (frame["direction"] != "server_to_client" or frame["id"] != 9
            or len(packet) < 17 or int.from_bytes(packet[9:13], "big") != 5):
        continue
    selected = sensor_records(packet[17:], True)
    publications.append({"connection": connection, "original_frame": frame,
                         "selected_response_body_hex": packet[17:].hex(), "selected": selected})
targets = [("cb4a0b0c", 63, 9), ("3e36929d", 22, 84)]
relevant = [p for p in publications if any((r["key"], r["variant"], r["index"]) in targets for r in p["selected"]["records"])]
save("all-original-target-publications.json", relevant)
decoded = []
for publication in relevant:
    assert publication["connection"] == 1 and publication["selected"]["epoch"] == 0
    for record in publication["selected"]["records"]:
        identity = (record["key"], record["variant"], record["index"])
        if identity not in targets:
            continue
        bits = Bits(bytes.fromhex(record["payload_hex"]))
        reset, present = bits.u(1), bits.u(1)
        assert present == 1
        schema = 0x808030CC if record["variant"] == 63 else 0x80803217
        fields = reader.read(bits, schema)
        sensed = bits.u(1)
        assert reset == 1 and sensed == 0 and bits.nbit == record["bits"]
        decoded.append({"frame": publication["original_frame"]["frame_order"],
                        "sequence": publication["selected"]["sequence"], "record": record,
                        "schema": f"{schema:08x}", "reset": reset, "sensed_present": sensed,
                        "fields": fields, "consumed_bits": bits.nbit})
ghost = [d for d in decoded if d["record"]["variant"] == 63]
assert len(ghost) == 3
for row, enabled in zip(ghost, (0, 1, 0)):
    assert row["fields"] == [{"offset": "0", "present": True, "value": 0x80000000},
                             {"offset": "4", "present": True, "value": enabled}]
assert ghost[0]["record"]["payload_hex"] == ghost[2]["record"]["payload_hex"]
save("native-s05-decode.json", {"elf_sha256": digest(elf), "records": decoded,
    "claim": "The three complete original 36-bit F63 records differ only at Enabled; restart revision and original reset/sensed framing match."})

joined = []
for path in (SETUP / "F63-HATCH-CLOSE-SETUP-001.json", PROBE / "F63R2-GHOST-ENABLED-001.json",
             PROBE / "F63R2-GHOST-RESTORED-001.json", PROBE / "F63R2-HATCH-PHYSICAL-RESTORE-001.json"):
    receipt = load(path)
    result = receipt["result"]
    assert receipt["status"] == "written"
    actual, = [p for p in publications if p["connection"] == 1
               and p["selected"]["epoch"] == result["epoch"]
               and p["selected"]["sequence"] == result["sensor_sequence_after"]]
    joined.append({"receipt_path": str(path), "receipt": receipt, "original": actual})
save("joined-publications.json", joined)
before = load(SETUP / "F63-AUTHORITY-BEFORE-001.json")["result"]
after = load(PROBE / "F63R2-AUTHORITY-AFTER-001.json")["result"]
for key in ("session_id", "current", "generation", "occurrence", "epoch", "catalog", "activity"):
    assert before[key] == after[key]
changes = sorted(k for k in set(before["states"]) | set(after["states"])
                 if before["states"].get(k) != after["states"].get(k))
assert changes == ["3e36929d:22:84", "f29221f5:15:0"]
normalized = json.loads(json.dumps(after["states"]["3e36929d:22:84"]))
normalized["Channels"][0]["Revision"] = 0
assert normalized == before["states"]["3e36929d:22:84"]
save("authority-diff.json", {"before": before, "after": after, "changed_keys": changes,
    "limit": "F63 and all actor/objective/other authority states are restored. F22 retains its disclosed monotonic revision 2; ordinary F15 state is preserved."})

signature = None
representatives = []
times = []
for phase, enabled, selected_index in (("A-disabled", 0, 0), ("B-enabled", 1, 3), ("C-restored-disabled", 0, 3)):
    samples = load(PROBE / phase / "samples.json")
    assert len(samples) == 4
    for sample in samples:
        assert digest(PROBE / phase / sample["image"]) == sample["sha256"]
        for side in ("before", "after"):
            bracket = sample[side]
            times.append(bracket["time"])
            held = {k: bracket[k] for k in ("process", "guardian", "player", "entry", "binding")}
            if signature is None:
                signature = held
            assert held == signature
            assert bracket["process"] == [230378, 463756543] and bracket["guardian"] == 452689930
            assert bracket["logical"] == {"revision": 0, "enabled": enabled, "scanning": 0,
                                          "progress": 0.0, "sensed_revision": 0}
            assert bracket["physical"] == {"revision": 0, "enabled": enabled, "scanning": 0,
                                           "progress": 0.0, "duration": 3.0, "owner": 788234738}
            hatch = bracket["hatch"]
            assert hatch["authority"] == [{"target": 1, "revision": 1, "immediate": False},
                                           {"target": 0, "revision": 0, "immediate": False},
                                           {"target": 0, "revision": 0, "immediate": False}]
            assert hatch["motion_applied_revision"] == 1 and hatch["clip_cursor"] == 1
            assert hatch["physical"]["motion_current"] == hatch["physical"]["motion_target"] == 1
            assert hatch["physical"]["owner"] == bracket["physical"]["owner"]
    sample = samples[selected_index]
    source = PROBE / phase / sample["image"]
    name = f"representative-{phase}.png"
    shutil.copy2(source, OUT / name)
    representatives.append({"phase": phase, "source_original": str(source), "bundle_original": name,
                            "sha256": digest(source), "sample": sample})
save("representative-brackets.json", representatives)
window = [p for p in publications if min(times) <= p["original_frame"]["frame_ts"] <= max(times)]
save("all-original-s05-during-measured-window.json", window)
save("original-c06-during-measured-window.json", [{"connection": c, "original_frame": f}
    for c, f in all_frames if c == 1 and min(times) <= f["frame_ts"] <= max(times)
    and f["direction"] == "client_to_server" and f["id"] == 8
    and int.from_bytes(bytes.fromhex(f["payload_hex"])[9:13], "big") == 6])
save("measured-publication-key-summary.json", [{"frame": p["original_frame"]["frame_order"],
    "sequence": p["selected"]["sequence"],
    "keys": [f'{r["key"]}:{r["variant"]}:{r["index"]}' for r in p["selected"]["records"]]} for p in window])
restoration = load(PROBE / "R-settled-confirmed/samples.json")
assert len(restoration) == 1
for side in ("before", "after"):
    r = restoration[0][side]
    assert r["logical"]["enabled"] == r["physical"]["enabled"] == 0
    assert r["physical"]["revision"] == 0 and r["physical"]["progress"] == 0
    assert r["hatch"]["physical"]["motion_current"] == r["hatch"]["physical"]["motion_target"] == 0
    assert r["hatch"]["motion_applied_revision"] == 2
save("settled-restoration.json", restoration)
paths = {p for p in OUT.iterdir() if p.is_file()}
paths.update(p for p in PROBE.rglob("*") if p.is_file())
paths.update(p for p in SETUP.rglob("*") if p.is_file())
paths.update(p for p in (ROOT / "source/ghost-link-enabled001").rglob("*") if p.is_file())
ledger = [{"path": str(p), "bytes": p.stat().st_size, "sha256": digest(p)} for p in sorted(paths)]
save("artifact-hashes.json", ledger)
manifest = {"case_id": "actors::runtime.f63.saber_enabled_ghost_glyph",
    "canonical_case_id": "actors::go.bap.GhostLinkState.Enabled",
    "replaces_proposed_runtime_case_id": "actors::runtime.f63.saber_scan_prompt_enabled",
    "source_ids": ["sym_f5b38c585931ec61600baa5d"], "status": "narrow visual response pending root review",
    "claim": "Selected original A00/B03/C03 show the upper-right Ghost glyph absent, visible and absent while source-bound F63 Enabled changes false -> true -> false at revision 0. Native generic interaction Enabled follows the same values; exact player pose, owner, scan progress, duration and F22 setup remain held.",
    "limits": ["No text Scan prompt was observed. Do not call this a completed prompt or interaction test.",
               "The native F63 receiver and generic interaction setter are independently source-bound. The specific upper-right HUD glyph consumer has not been joined; a normal objective/ambient Ghost indicator origin is not independently excluded. The unchanged objective caption/authority and full intervening publications remain available for review.",
               "No Square/scan action, scanning progress, restart behavior, duration, mission advancement, damage or broader glyph meaning is claimed.",
               "No F63 publication occurred in the failed initial tuple/list qualifier or early F22-close gate. Both original helpers/refusals are retained. The continuation established a fresh baseline after exact same-owner closed-endpoint qualification.",
               "Both runners exited at early F22 endpoint checks. Later exact settled reads and final authority inspection verify physical restoration; no successful runner completion is invented.",
               "Disclosed unearned level40/Light335 fixture; no assist or valid equipment-stat claim. Original DB/source DB and launcher are restored/unchanged."],
    "session": before["session_id"], "current": 120, "epoch": 0, "occurrence": before["occurrence"],
    "process": [230378, 463756543], "guardian": 452689930, "physical_owner": 788234738,
    "measured_images": 12, "measured_native_brackets": 24, "measured_signature": signature,
    "ghost_original_frames": [r["frame"] for r in ghost], "ghost_original_sequences": [r["sequence"] for r in ghost],
    "supporting_f22_frames": [r["frame"] for r in decoded if r["record"]["variant"] == 22],
    "representative_originals": [{k: r[k] for k in ("phase", "source_original", "bundle_original", "sha256")} for r in representatives],
    "source_trace": str(source_trace), "trace_sha256": closure["trace_sha256"],
    "artifact_ledger_sha256": digest(OUT / "artifact-hashes.json"), "closure": closure}
save("manifest.json", manifest)
print(json.dumps({"output": str(OUT), "ghost_frames": manifest["ghost_original_frames"],
                  "supporting_f22_frames": manifest["supporting_f22_frames"], "artifacts": len(ledger),
                  "manifest_sha256": digest(OUT / "manifest.json"), "ledger_sha256": manifest["artifact_ledger_sha256"]}))
