#!/usr/bin/env python3
"""Seal the null-reference mode gate and conditional retain-state controls."""
import hashlib
import json
from pathlib import Path
import shutil
import sys


ROOT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001")
PROBE = ROOT / "probe/filter-modes001"
CASE = PROBE / "case001"
OUT = ROOT / "bundles/f4-filter-modes001"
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
    with (OUT / name).open("x") as output:
        json.dump(value, output, indent=2)
        output.write("\n")


class Bits(BitReader):
    def u(self, width):
        return self.read_uint(width)


OUT.mkdir(exist_ok=False)
closure = load(PROBE / "closure.json")
assert closure["emulator_stopped"] and closure["server_stopped"] and not closure["assists_used"]
assert (CASE / "completed.json").exists() and not (CASE / "failure.json").exists()
trace = Path(closure["source_trace"])
assert digest(trace) == closure["trace_sha256"]
shutil.copy2(trace, OUT / "trace-snapshot.jsonl")
save("closure.json", closure)
elf = Path("/home/nickgregory/d1-shared-runtime/current-ps3-1.24/config-lower/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf")
assert digest(elf) == "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c"
native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
all_frames = list(frames(OUT / "trace-snapshot.jsonl"))
publications, decoded = [], []
target = ("4c63792c", 4, 66)
for connection, frame in all_frames:
    packet = bytes.fromhex(frame["payload_hex"])
    if (frame["direction"] != "server_to_client" or frame["id"] != 9
            or len(packet) < 17 or int.from_bytes(packet[9:13], "big") != 5):
        continue
    selected = sensor_records(packet[17:], True)
    publication = dict(connection=connection, original_frame=frame, selected=selected)
    publications.append(publication)
    for record in selected["records"]:
        if (record["key"], record["variant"], record["index"]) != target:
            continue
        bits = Bits(bytes.fromhex(record["payload_hex"]))
        reset, present = bool(bits.u(1)), bool(bits.u(1))
        authority = native.read(bits, 0x808007D9) if present else None
        sensed = bool(bits.u(1))
        feedback = native.read(bits, 0x80800387) if sensed else None
        assert bits.nbit == record["bits"]
        decoded.append(dict(frame=frame["frame_order"], sequence=selected["sequence"],
                            record=record, reset=reset, authority=authority,
                            sensed_present=sensed, feedback=feedback, consumed_bits=bits.nbit))
save("all-original-console-publications.json", [p for p in publications if any(
    (r["key"], r["variant"], r["index"]) == target for r in p["selected"]["records"])])
save("native-original-s05-decode.json", dict(elf_sha256=digest(elf), records=decoded))

joined = []
receipts = [CASE / "FM001-null-setup-publish.json"]
receipts += [CASE / ("FM001-" + phase + "-publish.json") for phase in (
    "B-clear-mode2", "C-require-mode1", "D-keep-required-mode0", "E-clear-mode2", "F-keep-clear-mode0", "G-require-mode1")]
receipts += [CASE / "FM001-H-authored-restored-restore.json"]
for path in receipts:
    receipt = load(path)
    assert receipt["status"] == "written"
    result = receipt["result"]
    actual, = [p for p in publications if p["connection"] == 1
               and p["selected"]["epoch"] == result["epoch"]
               and p["selected"]["sequence"] == result["sensor_sequence_after"]]
    record, = [r for r in actual["selected"]["records"] if (r["key"], r["variant"], r["index"]) == target]
    assert record["bits"] == result["committed_record_bits"]
    assert record["payload_hex"] == result["committed_record_hex"]
    wanted = json.loads(json.dumps(result["before"]))
    if path == receipts[0]:
        wanted["arguments"][0]["filter"].pop("reference")
    elif path == receipts[-1]:
        wanted["arguments"][0]["filter"]["reference"] = dict(key=0x4C63792C, variant=33, index=67)
    else:
        wanted["arguments"][0]["filter"]["field0"] = receipt["request"]["value"]
    assert wanted == result["committed"]
    joined.append(dict(receipt_path=str(path), receipt=receipt, original=actual))
assert joined[-1]["receipt"]["result"]["committed"] == load(CASE / "FM001-original-capture.json")["result"]["baseline"]
save("joined-original-publications.json", joined)

context = load(PROBE / "qualified-native.json")
samples, times = [], []
for phase, required, reference in (("A-null-mode1", 1, "null"), ("B-clear-mode2", 0, "null"),
                                   ("C-require-mode1", 1, "null"), ("D-keep-required-mode0", 1, "null"),
                                   ("E-clear-mode2", 0, "null"), ("F-keep-clear-mode0", 0, "null"),
                                   ("G-require-mode1", 1, "null"), ("H-authored-restored", 1, "authored")):
    sample = load(CASE / phase / "sample.json")
    image = ROOT / sample["image"]
    assert digest(image) == sample["sha256"]
    for side in ("before", "after"):
        value = sample[side]
        times.append(value["time"])
        for key in ("pid", "start_ticks", "guardian", "current", "component_handle", "component_header", "controller"):
            assert value[key] == context[key], key
        assert value["target"]["entity_handle"] == context["target"]["entity_handle"]
        for key in ("position", "angles", "quaternion"):
            assert value["player"][key] == context["player"][key], key
        expected = dict(required=required, key="811c9dc5", family=255, index=65535)
        if reference == "authored":
            expected = dict(required=required, key="4c63792c", family=33, index=67)
        assert value["native_filter"] == expected
    shutil.copy2(image, OUT / (phase + ".png"))
    samples.append(sample)
save("all-image-brackets.json", samples)
save("all-original-s05-in-window.json", [p for p in publications if min(times) <= p["original_frame"]["frame_ts"] <= max(times)])
save("all-original-c06-in-window.json", [dict(connection=c, original_frame=f)
    for c, f in all_frames if c == 1 and min(times) <= f["frame_ts"] <= max(times)
    and f["direction"] == "client_to_server" and f["id"] == 8
    and int.from_bytes(bytes.fromhex(f["payload_hex"])[9:13], "big") == 6])
paths = {p for p in OUT.iterdir() if p.is_file()}
paths.update(p for p in PROBE.rglob("*") if p.is_file())
save("artifact-hashes.json", [dict(path=str(p), bytes=p.stat().st_size, sha256=digest(p)) for p in sorted(paths)])
manifest = dict(id="actors::runtime.f4.filter_modes_null_reference", status="pending root review",
    bundle=str(OUT), trace_sha256=closure["trace_sha256"], originals=8, native_brackets=16,
    claim="On the same source-qualified Lair console with null Reference held, mode 1 sets requirement 1 and rejects Deploy Ghost; mode 2 clears requirement 0 and restores it. Mode 0 retains each established requirement state. Full authored baseline is restored.",
    limits=["One exact GenericInteraction source and stationary owned player; no broad filter-class acceptance.",
            "The mode-2 nonnull-reference inversion is source-only and is not treated here.",
            "No Square, scan, Active/revision contrast, carry, collision, combat or mission completion.",
            "The fixed Level40/335 diagnostic loadout does not validate equipment semantics."])
save("manifest.json", manifest)
print(json.dumps(dict(bundle=str(OUT), manifest_sha256=digest(OUT / "manifest.json"), original_target_records=len(decoded))))
