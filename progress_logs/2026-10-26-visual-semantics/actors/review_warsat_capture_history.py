#!/usr/bin/env python3
"""Join preserved Warsat capture originals without starting a game or server."""
import hashlib
import json
from pathlib import Path
import shlex
import subprocess
import sys


REPO = Path(__file__).resolve().parents[3]
HERE = Path(__file__).resolve().parent
BUNDLE = "/mnt/srv/tmp/d1-visual-semantics-20261026/actors/trial-001/bundles/historical-warsat-capture001"
TRACE_SHA = "fc62b2619249827be8680ad86ad9568737f0fac9c6ddeb0f7a8988f5ec074b74"
ELF_SHA = "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
BOOT_SHA = "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c"
EVIDENCE = REPO / "captures/rpcs3/analysis/20261015-warsat-progress"
SOURCE = REPO / "captures/ps3/analysis/20261015-warsat-progress"
PROGRESS = REPO / "captures/ps3/analysis/20261015-guardians-linked"


def digest(data):
    return hashlib.sha256(data).hexdigest()


def remote(host, code):
    return subprocess.check_output(
        ["ssh", host, "python3 -c " + shlex.quote(code)], timeout=90)


def dynamic(value, handle):
    found = []
    if isinstance(value, dict):
        if value.get("handle") == handle:
            found.append(value["fields"])
        for child in value.values():
            found.extend(dynamic(child, handle))
    elif isinstance(value, list):
        for child in value:
            found.extend(dynamic(child, handle))
    return found


def field(values, offset):
    row, = [row for row in values if row["offset"] == offset]
    return row["value"] if row["present"] else None


def reference(values):
    return dict(key=f"{field(values, '0'):08x}",
                family=field(values, "4") - 1, index=field(values, "6") - 32768)


def capture_authority(values):
    capture, = dynamic(values, "808029fe")
    return dict(revision=field(capture, "0") - 0x80000000,
                reset_revision=field(capture, "4") - 0x80000000,
                hold_reset=bool(field(capture, "8")),
                unknown_0c=field(capture, "c") - 0x80000000,
                filter=reference(field(capture, "10")))


def capture_sense(values):
    capture, = dynamic(values, "8080244d")
    return dict(owner_team=field(capture, "0") - 3,
                hold_reset=bool(field(capture, "1")),
                reset_revision=field(capture, "4") - 0x80000000,
                owner_reset_revision=field(capture, "8") - 0x80000000,
                fraction_code=field(capture, "c"))


def main():
    sys.path.insert(0, str(REPO / "tools"))
    from analyze_story_sensors import sensor_records
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits

    original = remote("epyc2", f"from pathlib import Path;import sys;sys.stdout.buffer.write(Path({BUNDLE + '/trace.jsonl'!r}).read_bytes())")
    assert digest(original) == TRACE_SHA
    frames = [json.loads(line) for line in original.splitlines()]
    frames = {row["frame_order"]: row for row in frames
              if row.get("kind") == "bap_frame" and row.get("conn_index") == 2}
    reader = NativeSchemaReader(ElfImageClient(REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf", 0x10000))
    canonical = (REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf").read_bytes()
    assert digest(canonical) == ELF_SHA
    catalog_path = REPO / "v2/internal/bap/content/moon_world_sensor_catalog.json"
    catalog = json.loads(catalog_path.read_text())
    schemas = {}
    for scene in catalog["scenario"]["scenes"]:
        for sensor in scene["sensors"]:
            if sensor.get("sense_schema"):
                schema = int(sensor["sense_schema"], 16)
                assert schemas.setdefault(sensor["variant"], schema) == schema

    s05, objective_records = [], {}
    for row in frames.values():
        packet = bytes.fromhex(row["payload_hex"])
        if row["id"] != 9 or int.from_bytes(packet[9:13], "big") != 5:
            continue
        parsed = sensor_records(packet[17:], True)
        for record in parsed["records"]:
            objective_records[(row["frame_order"], record["sha256"])] = record
            if (record["key"], record["variant"], record["index"]) != ("25211add", 4, 41):
                continue
            bits = Bits(bytes.fromhex(record["payload_hex"]))
            reset, authority = bool(bits.u(1)), bool(bits.u(1))
            values = reader.read(bits, 0x808007d9) if authority else None
            sensed = bool(bits.u(1))
            sensed_values = reader.read(bits, 0x80800387) if sensed else None
            assert bits.pos == record["bits"]
            item = dict(original_frame=row, sensor_sequence=parsed["sequence"],
                        record=record, reset=reset, authority_present=authority,
                        native_authority_fields=values, sensed_present=sensed,
                        native_sensed_fields=sensed_values, consumed_bits=bits.pos)
            if authority:
                item["capture"] = capture_authority(values)
            s05.append(item)
    assert len(s05) == 13

    feedback = json.loads((EVIDENCE / "capture-feedback.json").read_text())
    c06 = []
    for expected in feedback["changes"]:
        row = frames[expected["frame_order"]]
        packet = bytes.fromhex(row["payload_hex"])
        assert row["id"] == 8 and int.from_bytes(packet[9:13], "big") == 6
        assert packet[17:21] == bytes(4)
        body = packet[21:]
        assert body.hex() == expected["body_hex"]
        assert digest(body) == expected["body_sha256"]
        bits = Bits(body)
        prefix, entries = bits.u(10), []
        while bits.u(1):
            key, family, index = f"{bits.u(32):08x}", bits.u(7) - 1, bits.u(16) - 32768
            assert bits.u(1)
            start = bits.pos
            values = reader.read(bits, schemas[family])
            end, sequence = bits.pos, bits.u(32)
            item = dict(key=key, family=family, index=index, schema=f"{schemas[family]:08x}",
                        state_start_bit=start, state_end_bit=end, native_fields=values, sequence=sequence)
            if (key, family, index) == ("25211add", 4, 41):
                if expected["record"]["values"] is None:
                    assert not dynamic(values, "8080244d")
                    item["capture_absent"] = True
                else:
                    item["capture"] = capture_sense(values)
                    old, = [value for value in expected["record"]["values"] if value["schema"] == 0x8080244d]
                    assert item["capture"] == dict(owner_team=old["integers"][0],
                        hold_reset=old.get("bool", False), reset_revision=old["integers"][1],
                        owner_reset_revision=old["integers"][2], fraction_code=old.get("unknown0c_quantized"))
            entries.append(item)
        remaining = len(body) * 8 - bits.pos
        assert remaining <= 7 and bits.u(remaining) == 0
        assert sum("capture" in item or "capture_absent" in item for item in entries) == 1
        c06.append(dict(original_frame=row, body_hex=body.hex(), body_sha256=digest(body),
                        prefix=prefix, records=entries, all_bits_consumed=True))

    positive = json.loads((EVIDENCE / "native-progress-positive.json").read_text())
    samples = []
    for sample in positive["samples"]:
        native = sample["native"]
        assert native["mode"] == "read-only"
        assert native["component_handle"] == "19facb82"
        assert native["component_header"] == ["80aa856a", "00000200", "808028fb", "19facb82", "6afb8002"]
        assert native["source"]["definition"] == "80d5e3bc"
        assert native["source"]["sensed_generation"] == 1
        assert native["filter_reference"] == ["25211add", 553648350]
        assert native["configured_ticks"] == 5400 and native["ticks_per_second"] == 30
        assert native["remaining_ticks"] == native["remaining_fixed_units"] // 20
        assert abs(native["fraction"] - (1 - native["remaining_ticks"] / 5400)) < 1e-12
        objective = sample["before"]["objective"]
        # sensor_records hashes the right-aligned integer; the older screenshot
        # helper hashes the left-aligned payload bytes. Compare those exact bytes.
        matches = [record for (frame, _), record in objective_records.items()
                   if frame == objective["frame"] and record["payload_hex"] == objective["payload_hex"]]
        record, = matches
        assert digest(bytes.fromhex(record["payload_hex"])) == objective["payload_sha256"]
        samples.append(dict(label=sample["label"], native=native,
                            capture_start=sample["capture_start"], capture_end=sample["capture_end"],
                            visible=sample["visible"], objective_before=objective,
                            objective_after=sample["after"]["objective"],
                            historical_image=sample["image"], historical_image_sha256=sample["image_sha256"],
                            original_png=f"{BUNDLE}/{sample['label']}.png"))

    contract = json.loads((SOURCE / "native-contract.json").read_text())
    progress = json.loads((PROGRESS / "progress-source-native.json").read_text())
    ranges = []
    for row in progress["instruction_ranges"]:
        start, end = int(row["start"], 16), int(row["end_exclusive"], 16)
        assert digest(canonical[start-0x10000:end-0x10000]) == row["bytes_sha256"]
        ranges.append(dict(start=row["start"], end_exclusive=row["end_exclusive"],
                           sha256=row["bytes_sha256"], purpose=row["purpose"]))
    for row in contract["quantized_fraction"]["original_ppc_ranges"]:
        start, end = int(row["start"], 16), int(row["end_exclusive"], 16)
        assert digest(canonical[start-0x10000:end-0x10000]) == row["bytes_sha256"]
        ranges.append(dict(start=row["start"], end_exclusive=row["end_exclusive"],
                           sha256=row["bytes_sha256"], purpose=row.get("purpose", "Quantized fraction codec")))
    # These complete bounded consumers have retained decompilation in the
    # contract. Equality here establishes current boot-byte identity only.
    for start, end, purpose in [(0x397fa4, 0x398248, "Capture argument receiver"),
                                (0x39729c, 0x3979b4, "Held capture reset and contact rate"),
                                (0x396668, 0x3967d4, "Configured duration getter")]:
        ranges.append(dict(start=f"{start:08x}", end_exclusive=f"{end:08x}",
                           sha256=digest(canonical[start-0x10000:end-0x10000]), purpose=purpose))
    code = f"""import hashlib,json
from pathlib import Path
p=Path('/home/nickgregory/d1-shared-runtime/current-ps3-1.24/config-lower/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf')
b=p.read_bytes()
rows={ranges!r}
for r in rows:
 a,z=int(r['start'],16),int(r['end_exclusive'],16)
 assert hashlib.sha256(b[a-0x10000:z-0x10000]).hexdigest()==r['sha256']
print(json.dumps({{'boot_elf_sha256':hashlib.sha256(b).hexdigest(),'matched_ranges':len(rows)}}))
"""
    native_identity = json.loads(remote("a3950x", code))
    assert native_identity["boot_elf_sha256"] == BOOT_SHA
    native_identity.update(pristine_elf_sha256=ELF_SHA, ranges=ranges)

    files = [EVIDENCE / "native-progress-positive.json", EVIDENCE / "capture-feedback.json",
             SOURCE / "native-contract.json", SOURCE / "native-contract.txt",
             PROGRESS / "progress-source-native.json", PROGRESS / "progress-source-native.txt",
             PROGRESS / "warsat-progress-source.json", catalog_path,
             REPO / "v2/internal/bap/sensor_object_initialization.go",
             REPO / "v2/internal/bap/object_capture_sense.go", Path(__file__),
             REPO / "tools/offline_schema_record.py", REPO / "tools/analyze_story_sensors.py",
             REPO / "tools/resolve_bap7b_descriptors.py", REPO / "tools/decode_bap_schema_bits.py"]
    output = dict(id="actors::source.warsat_capture_historical_join001", status="pending root review",
                  trace=dict(path="epyc2:" + BUNDLE + "/trace.jsonl", bytes=len(original), sha256=TRACE_SHA),
                  source_hashes={str(p.relative_to(REPO)): dict(bytes=p.stat().st_size, sha256=digest(p.read_bytes())) for p in files},
                  native_identity=native_identity, s05=s05, c06=c06, samples=samples,
                  live_filter=dict(key="25211add", family=33, index=222),
                  limits=["Historical original observation; no new runtime or current-build replay.",
                          "The installed native consumer and current codec are checked. Whole historical server-source equality is not established.",
                          "Ghost start jointly changes HoldReset, ResetRevision, interaction argument and source policy; no isolated Boolean or revision-gate contrast.",
                          "The HUD reads the native clock. FractionCode is a quantized report of it and is not itself the HUD input.",
                          "Capture-time reads and original screenshots are bounded sequential observations, not atomic samples.",
                          "The constructed contract vector's filter index 17 is not the live filter index 222."])
    path = HERE / "warsat-capture-historical-native-join.json"
    with path.open("x") as stream:
        json.dump(output, stream, indent=2)
        stream.write("\n")
    print(json.dumps(dict(output=str(path), s05=len(s05), c06=len(c06), samples=len(samples), native_ranges=len(ranges))))


if __name__ == "__main__":
    main()
