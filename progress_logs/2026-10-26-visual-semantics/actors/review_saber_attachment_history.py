#!/usr/bin/env python3
"""Join the closed SABER charge-parent evidence without runtime access."""
import base64
import hashlib
import json
from pathlib import Path
import shlex
import subprocess
import sys


REPO = Path(__file__).resolve().parents[3]
HERE = Path(__file__).resolve().parent
EVIDENCE = REPO / "captures/rpcs3/analysis/20261010-saber-carry-native"
BUNDLE = "/mnt/srv/tmp/d1-visual-semantics-20261026/actors/trial-001/bundles/historical-saber-attachment001"
TRACE_SHA = "decaca9105eac6fdf6b9f83756b24e0ad63d134c82f9c5b889f0e7b61cd77da8"
MANIFEST = REPO / "captures/rpcs3/analysis/20261010-saber-carry-terminal-continuation-build/admission-latch/source-manifest.json"


def digest(data):
    return hashlib.sha256(data).hexdigest()


def remote(host, code):
    return subprocess.check_output(["ssh", host, "python3 -c " + shlex.quote(code)], timeout=90)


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


def main():
    sys.path.insert(0, str(REPO / "tools"))
    from analyze_story_sensors import sensor_records
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits

    trace = remote("epyc2", f"from pathlib import Path;import sys;sys.stdout.buffer.write(Path({BUNDLE + '/trace.jsonl'!r}).read_bytes())")
    assert digest(trace) == TRACE_SHA
    canonical = (REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf").read_bytes()
    assert digest(canonical) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf", 0x10000))
    catalog_path = REPO / "v2/internal/bap/content/fallen-saber_sensor_catalog.json"
    catalog = json.loads(catalog_path.read_text())
    schemas = {}
    for scene in catalog["scenario"]["scenes"]:
        for sensor in scene["sensors"]:
            if sensor.get("sense_schema"):
                schema = int(sensor["sense_schema"], 16)
                assert schemas.setdefault(sensor["variant"], schema) == schema

    s05, c06, complete = [], [], 0
    for line in trace.splitlines():
        frame = json.loads(line)
        if frame.get("kind") != "bap_frame" or frame.get("conn_index") != 1:
            continue
        packet = bytes.fromhex(frame["payload_hex"])
        kind = int.from_bytes(packet[9:13], "big") if len(packet) >= 17 else None
        if frame["id"] == 9 and kind == 5:
            parsed = sensor_records(packet[17:], True)
            for record in parsed["records"]:
                if (record["key"], record["variant"], record["index"]) != ("31978f1d", 4, 110):
                    continue
                bits = Bits(bytes.fromhex(record["payload_hex"]))
                reset, authority = bool(bits.u(1)), bool(bits.u(1))
                values = native.read(bits, 0x808007d9) if authority else None
                sensed = bool(bits.u(1))
                sensed_values = native.read(bits, 0x80800387) if sensed else None
                assert bits.pos == record["bits"]
                s05.append(dict(original_frame=frame, sensor_sequence=parsed["sequence"], record=record,
                                reset=reset, authority_present=authority, native_authority_fields=values,
                                sensed_present=sensed, native_sensed_fields=sensed_values,
                                report_bound_entity_requested=bool(dynamic(values, "8080063a")),
                                consumed_bits=bits.pos))
        if frame["id"] != 8 or kind != 6 or not 1791664750 <= frame["frame_ts"] <= 1791666060:
            continue
        assert packet[17:21] == bytes(4)
        body = packet[21:]
        bits = Bits(body)
        prefix, records = bits.u(10), []
        while bits.u(1):
            key, family, index = f"{bits.u(32):08x}", bits.u(7) - 1, bits.u(16) - 32768
            assert bits.u(1)
            start = bits.pos
            values = native.read(bits, schemas[family])
            end, sequence = bits.pos, bits.u(32)
            item = dict(key=key, family=family, index=index, native_schema=f"{schemas[family]:08x}",
                        state_start_bit=start, state_end_bit=end, native_fields=values, sequence=sequence)
            if (key, family, index) == ("31978f1d", 4, 110):
                parents = dynamic(values, "80800478")
                assert len(parents) <= 1
                item["bound_entity_value_present"] = bool(parents)
                item["generation"] = field(values, "0") - 0x80000000
                item["has_live_entity"] = bool(field(values, "4"))
                if parents:
                    item["has_parent"] = bool(field(parents[0], "0"))
                    item["parent_character_key"] = f"{field(parents[0], '1'):016x}"
            records.append(item)
        remaining = len(body) * 8 - bits.pos
        assert remaining <= 7 and not bits.u(remaining)
        complete += 1
        if any("bound_entity_value_present" in item for item in records):
            c06.append(dict(original_frame=frame, body_hex=body.hex(), body_sha256=digest(body),
                            prefix=prefix, records=records, all_bits_consumed=True))
    assert complete == 1241 and len(s05) == 6 and len(c06) == 3
    targets = [next(item for item in row["records"] if "bound_entity_value_present" in item) for row in c06]
    assert [row["original_frame"]["frame_order"] for row in c06] == [286, 1752, 2729]
    assert targets[0]["has_parent"] is False and targets[0]["parent_character_key"] == "0000000000000000"
    assert targets[1]["has_parent"] is True and targets[1]["parent_character_key"] == "2000000011f35ec8"
    assert targets[2]["bound_entity_value_present"] is False
    controller = json.loads((EVIDENCE / "pickup-controller-evidence.json").read_text())
    assert controller["action"]["started_at"] < c06[1]["original_frame"]["frame_ts"] < controller["action"]["ended_at"]

    source_code = """from pathlib import Path
import base64,json
root=Path('/home/nickgregory/d1-saber-carry-terminal-continuation-20261010-sol/source')
print(json.dumps({name:base64.b64encode((root/name).read_bytes()).decode() for name in ['v2/internal/bap/object_sense_state.go','v2/internal/bap/sensor_object_initialization.go']}))
"""
    old_files = json.loads(remote("a3950x", source_code))
    manifest_bytes = MANIFEST.read_bytes()
    assert digest(manifest_bytes) == "96f39ddff6bd11886eb09e0840b33d559231416b548428d16f820f3eea897c04"
    manifest = json.loads(manifest_bytes)
    source_identity = []
    for path, encoded in old_files.items():
        old_bytes = base64.b64decode(encoded)
        pinned = next(row for row in manifest["files"] if row["path"] == path)
        assert digest(old_bytes) == pinned["sha256"]
        old, current = old_bytes.decode(), (REPO / path).read_text()
        if path.endswith("object_sense_state.go"):
            start, end = "type ObjectBoundEntitySenseState struct {", "// ObjectInteractionSenseState"
            previous, present = old[old.index(start):old.index(end)], current[current.index(start):current.index(end)]
            assert previous == present
            equality = "BoundEntity declaration and complete getter are byte-identical."
        else:
            start = "\t\tif argument.ReportBoundEntity {\n\t\t\tw.WriteUint(0x8080063a, 32)"
            a = old.index(start)
            previous = old[a:old.index("\n\t\t}", a) + len("\n\t\t}")]
            assert previous in current
            present = previous
            equality = "Complete empty 8080063a request branch is byte-identical."
        source_identity.append(dict(path=path, historical_file=pinned, current_sha256=digest(current.encode()),
                                    historical_span_sha256=digest(previous.encode()), current_span_sha256=digest(present.encode()), equality=equality))

    ranges = []
    for start, end, purpose in [(0x21546c, 0x2157c0, "Object sensed producer and direct parent report"),
                                (0x136e58, 0x136f18, "Direct-parent player lookup"),
                                (0x4d4fdc, 0x4d50a4, "Carry component direct-parent getter")]:
        ranges.append(dict(start=f"{start:08x}", end_exclusive=f"{end:08x}", purpose=purpose,
                           sha256=digest(canonical[start-0x10000:end-0x10000])))
    code = f"""from pathlib import Path
import hashlib,json
p=Path('/home/nickgregory/d1-shared-runtime/current-ps3-1.24/config-lower/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf')
b=p.read_bytes()
for r in {ranges!r}:
 a,z=int(r['start'],16),int(r['end_exclusive'],16)
 assert hashlib.sha256(b[a-0x10000:z-0x10000]).hexdigest()==r['sha256']
print(json.dumps({{'boot_elf_sha256':hashlib.sha256(b).hexdigest(),'matched_windows':3}}))
"""
    native_identity = json.loads(remote("a3950x", code))
    assert native_identity["boot_elf_sha256"] == "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c"
    native_identity.update(pristine_elf_sha256=digest(canonical), windows=ranges)
    output = dict(id="actors::source.saber_attachment_historical_join001", status="pending root review",
                  trace=dict(path="epyc2:" + BUNDLE + "/trace.jsonl", bytes=len(trace), sha256=TRACE_SHA),
                  connection=1, bounded_complete_c06_count=complete,
                  bounded_c06_interval=[1791664750, 1791666060], s05=s05, c06=c06,
                  ordinary_pickup_controller=controller, source_identity=source_identity,
                  native_identity=native_identity, old_source_manifest=str(MANIFEST.relative_to(REPO)),
                  old_source_manifest_sha256=digest(manifest_bytes),
                  limits=["Historical source/wire association; no new runtime.",
                          "The carried-orb Place Relic image is a later carrying witness, not an image of the pickup transition.",
                          "The third parent value is omitted. It is not an explicit detached report and must not be treated as drop/deposit cleanup.",
                          "Attachment does not establish orientation, permission, ancestry, general ownership or all-object carrying semantics.",
                          "Native reads and images are sequential observations; the known guarded carrying relocation is disclosed separately."])
    with (HERE / "saber-attachment-historical-native-join.json").open("x") as stream:
        json.dump(output, stream, indent=2)
        stream.write("\n")
    print(json.dumps(dict(s05=len(s05), bounded_complete_c06=complete, target_c06=len(c06), source_spans=len(source_identity), native_windows=3)))


if __name__ == "__main__":
    main()
