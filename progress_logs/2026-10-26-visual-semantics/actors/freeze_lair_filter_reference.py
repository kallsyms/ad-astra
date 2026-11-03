#!/usr/bin/env python3
"""Seal the one-console Reference prompt contrast and its failed safeguards."""
import hashlib
import json
from pathlib import Path
import shutil
import sys


ROOT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001")
PROBE = ROOT / "probe/filter-reference001"
CASE = PROBE / "case001"
OUT = ROOT / "bundles/f4-filter-reference001"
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
assert closure["emulator_stopped"] and closure["server_stopped"]
assert not closure["assists_used"]
trace = Path(closure["source_trace"])
assert digest(trace) == closure["trace_sha256"]
shutil.copy2(trace, OUT / "trace-snapshot.jsonl")
save("closure.json", closure)
elf = Path("/home/nickgregory/d1-shared-runtime/current-ps3-1.24/config-lower/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf")
assert digest(elf) == "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c"
reader = NativeSchemaReader(ElfImageClient(elf, 0x10000))
publications = []
all_frames = list(frames(OUT / "trace-snapshot.jsonl"))
target = ("4c63792c", 4, 66)
for connection, frame in all_frames:
    packet = bytes.fromhex(frame["payload_hex"])
    if (frame["direction"] != "server_to_client" or frame["id"] != 9
            or len(packet) < 17 or int.from_bytes(packet[9:13], "big") != 5):
        continue
    selected = sensor_records(packet[17:], True)
    publications.append(dict(connection=connection, original_frame=frame, selected=selected,
                             selected_response_body_hex=packet[17:].hex()))

relevant = [p for p in publications if any(
    (r["key"], r["variant"], r["index"]) == target for r in p["selected"]["records"])]
save("all-original-console-publications.json", relevant)
decoded = []
for publication in relevant:
    for record in publication["selected"]["records"]:
        if (record["key"], record["variant"], record["index"]) != target:
            continue
        bits = Bits(bytes.fromhex(record["payload_hex"]))
        reset, present = bool(bits.u(1)), bool(bits.u(1))
        authority = reader.read(bits, 0x808007D9) if present else None
        sensed = bool(bits.u(1))
        feedback = reader.read(bits, 0x80800387) if sensed else None
        assert bits.nbit == record["bits"]
        decoded.append(dict(frame=publication["original_frame"]["frame_order"],
                            connection=publication["connection"],
                            sequence=publication["selected"]["sequence"], record=record,
                            reset=reset, authority_present=present, authority=authority,
                            sensed_present=sensed, feedback=feedback, consumed_bits=bits.nbit))
save("native-original-s05-decode.json", dict(elf_sha256=digest(elf), records=decoded))

joined = []
for name in ("REF001-N-same-reference-publish.json", "REF001-B-null-publish.json",
             "REF001-C-authority-restore.json"):
    receipt = load(CASE / name)
    result = receipt["result"]
    assert receipt["status"] == "written"
    actual, = [p for p in publications if p["connection"] == 1
               and p["selected"]["epoch"] == result["epoch"]
               and p["selected"]["sequence"] == result["sensor_sequence_after"]]
    record, = [r for r in actual["selected"]["records"]
               if (r["key"], r["variant"], r["index"]) == target]
    assert record["bits"] == result["committed_record_bits"]
    assert record["payload_hex"] == result["committed_record_hex"]
    joined.append(dict(receipt_path=str(CASE / name), receipt=receipt, original=actual))
save("joined-original-publications.json", joined)

original = load(CASE / "REF001-A-capture.json")["result"]["baseline"]
null = load(CASE / "REF001-B-null-publish.json")["result"]["committed"]
restoration = load(CASE / "REF001-C-authority-restore.json")
assert restoration["result"]["before"] == null
assert restoration["result"]["committed"] == original
restored = json.loads(json.dumps(null))
restored["arguments"][0]["filter"]["reference"] = dict(key=0x4C63792C, variant=33, index=67)
assert restored == original
refusal = load(CASE / "REF001-C-restored-publish.json")
assert refusal["status"] == "rejected" and refusal["result"] is None
save("authority-and-refusal.json", dict(original=original, null=null,
    restored=restoration["result"]["committed"], failed_leaf_restore=refusal,
    claim="Only the nullable Reference differs; Field0, Field2, Field3, all other arguments, Enabled and Generation are held.",
    limit="The omitted-key leaf restore refused before a planned write. Existing captured-A restore supplied the reverse contrast; no retry of the rejected request."))

context = load(PROBE / "qualified-native-success001.json")
times = []
representatives = []
for phase, reference in (("A-authored", "authored"), ("N-same-reference", "authored"), ("B-null", "null")):
    samples = load(CASE / phase / "samples.json")
    assert len(samples) == 3
    for sample in samples:
        assert digest(ROOT / sample["image"]) == sample["sha256"]
        for side in ("before", "after"):
            value = sample[side]
            times.append(value["time"])
            for key in ("pid", "start_ticks", "guardian", "current", "component_handle", "component_header", "controller"):
                assert value[key] == context[key], key
            assert value["target"]["entity_handle"] == context["target"]["entity_handle"]
            for key in ("position", "angles", "quaternion"):
                assert value["player"][key] == context["player"][key], key
            expected = dict(required=1, key="4c63792c", family=33, index=67)
            if reference == "null":
                expected = dict(required=1, key="811c9dc5", family=255, index=65535)
            assert value["native_filter"] == expected
    source = ROOT / samples[0]["image"]
    name = "representative-" + phase + ".png"
    shutil.copy2(source, OUT / name)
    representatives.append(dict(phase=phase, original=str(source), bundle_original=name,
                                sha256=digest(source), sample=samples[0]))

before = load(PROBE / "C-restore-native-before001.json")
after = load(PROBE / "C-restore-native-after001.json")
for value in (before, after):
    times.append(value["time"])
    for key in ("pid", "start_ticks", "guardian", "current", "component_handle", "component_header", "controller", "native_filter"):
        assert value[key] == context[key], key
    assert value["target"]["entity_handle"] == context["target"]["entity_handle"]
    for key in ("position", "angles", "quaternion"):
        assert value["player"][key] == context["player"][key], key
source = ROOT / "client/filter-reference001-C-restored001.png"
shutil.copy2(source, OUT / "representative-C-restored.png")
representatives.append(dict(phase="C-restored", original=str(source),
    bundle_original="representative-C-restored.png", sha256=digest(source), before=before, after=after))
save("representative-brackets.json", representatives)
window = [p for p in publications if min(times) <= p["original_frame"]["frame_ts"] <= max(times)]
save("all-original-s05-in-window.json", window)
save("all-original-c06-in-window.json", [dict(connection=c, original_frame=f)
    for c, f in all_frames if c == 1 and min(times) <= f["frame_ts"] <= max(times)
    and f["direction"] == "client_to_server" and f["id"] == 8
    and int.from_bytes(bytes.fromhex(f["payload_hex"])[9:13], "big") == 6])
save("measured-window.json", dict(first=min(times), last=max(times),
    full_brackets=20, images=10, no_console_action=True,
    limit="The nine A/N/B images have immediate before/after samples. Restored C has one original PNG between the separately preserved native before/after reads; timestamps bound the read interval, not the renderer's simulation time."))
paths = {p for p in OUT.iterdir() if p.is_file()}
paths.update(p for p in PROBE.rglob("*") if p.is_file())
paths.update(ROOT / sample["image"] for phase in ("A-authored", "N-same-reference", "B-null")
             for sample in load(CASE / phase / "samples.json"))
ledger = [dict(path=str(p), bytes=p.stat().st_size, sha256=digest(p)) for p in sorted(paths)]
save("artifact-hashes.json", ledger)
manifest = dict(id="actors::runtime.f4.filter_reference_prompt", status="pending root review",
    bundle=str(OUT), trace_sha256=closure["trace_sha256"], artifact_count=len(ledger),
    selected_originals=representatives, actual_source="devils-lair 4c63792c:F4:66, config80cb9304, entity80ccb628, GenericInteraction80aad784/808028db/8080298a",
    claim="With RequireExternal 1, held inactive revision 0 and a stationary owned player, the authored Reference displays Deploy Ghost; a same-reference publication retains it; null removes it; captured-A restoration restores it.",
    limits=["One ordinary Lair console and one positive external token; no claim about every object/filter class.",
            "No Square, interaction activation, mode change, revision change, carry, collision, scan or completion.",
            "The first wrong-component read refused; the leaf restore of an omitted JSON key refused. Neither is semantic evidence.",
            "The old Level40/335 diagnostic fixture is fixed and is not evidence for equipment creation or power semantics."])
save("manifest.json", manifest)
print(json.dumps(dict(bundle=str(OUT), manifest_sha256=digest(OUT / "manifest.json"),
                      artifacts=len(ledger), original_target_records=len(decoded))))
