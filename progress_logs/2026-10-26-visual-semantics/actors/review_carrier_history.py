#!/usr/bin/env python3
"""Join the preserved carrier trial without starting an emulator or server."""
import base64
import hashlib
import json
from pathlib import Path
import shlex
import subprocess
import sys


REPO = Path(__file__).resolve().parents[3]
HERE = Path(__file__).resolve().parent
EVIDENCE = REPO / "captures/rpcs3/analysis/20260927-spawn-stages"
REMOTE_BUNDLE = "/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001/bundles/carrier-historical-source-review001"
RANGES = [(0x256144, 0x25668C), (0x256788, 0x25697C),
          (0xC94638, 0xC94AF0), (0xC962F0, 0xC963F0),
          (0x2587B0, 0x2587D0)]


def digest(data):
    return hashlib.sha256(data).hexdigest()


def save(path, value):
    with path.open("x") as stream:
        json.dump(value, stream, indent=2)
        stream.write("\n")


def main():
    sys.path.insert(0, str(REPO / "tools"))
    from analyze_story_sensors import sensor_records
    from decode_bap_schema_bits import BitReader
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient

    remote_code = f"""
import base64,hashlib,json,pathlib,tarfile
root=pathlib.Path('/home/nickgregory/d1-generated-acceptance-20260926')
manifest=(root/'source-mission-stages-checked-manifest.json').read_bytes()
archive=root/'source-mission-stages-checked.tar.gz'
with tarfile.open(archive) as tar:
    source=tar.extractfile('v2/internal/bap/actor_sensor_state.go').read()
entry=next(x for x in json.loads(manifest)['files'] if x['path']=='v2/internal/bap/actor_sensor_state.go')
assert hashlib.sha256(source).hexdigest()==entry['sha256']
elf=pathlib.Path('/home/nickgregory/d1-shared-runtime/current-ps3-1.24/config-lower/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf').read_bytes()
ranges=[{{'start':f'{{a:08x}}','end_exclusive':f'{{b:08x}}','bytes':b-a,'sha256':hashlib.sha256(elf[a-0x10000:b-0x10000]).hexdigest()}} for a,b in {RANGES!r}]
original=json.loads(pathlib.Path({REMOTE_BUNDLE!r}+'/original-s05-frames.json').read_text())
print(json.dumps({{'source_base64':base64.b64encode(source).decode(),'source_manifest_sha256':hashlib.sha256(manifest).hexdigest(),'source_archive_sha256':hashlib.sha256(archive.read_bytes()).hexdigest(),'source_entry':entry,'current_elf_sha256':hashlib.sha256(elf).hexdigest(),'ranges':ranges,'original_s05':original}}))
"""
    remote = json.loads(subprocess.check_output(
        ["ssh", "a3950x", "python3 -c " + shlex.quote(remote_code)],
        text=True, timeout=90))
    assert remote["source_manifest_sha256"] == "0542c6ddb2b00fed1474dfc77ea9ef197ae4f316a7cbfe9a253b04e4fcab7b5c"
    assert remote["current_elf_sha256"] == "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c"
    canonical = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    canonical_bytes = canonical.read_bytes()
    assert digest(canonical_bytes) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    for row, (a, b) in zip(remote["ranges"], RANGES):
        assert row["sha256"] == digest(canonical_bytes[a-0x10000:b-0x10000])
        row["canonical_and_current_bytes_equal"] = True

    old = base64.b64decode(remote.pop("source_base64")).decode()
    current_path = REPO / "v2/internal/bap/actor_sensor_state.go"
    current = current_path.read_text()
    start = "\tw.WriteBit(s.Generation != nil)"
    end = "\t\tw.WriteUint(uint64(p.Generation), 31)\n\t}"

    def authority_span(text):
        begin = text.index(start)
        return text[begin:text.index(end, begin) + len(end)]

    old_span, current_span = authority_span(old), authority_span(current)
    normalized = old_span.replace("return initialSensorRecord{}, ", "return ").replace("(&w", "(w")
    assert normalized == current_span
    source_identity = {
        "historical_file": remote["source_entry"],
        "current_file_sha256": digest(current_path.read_bytes()),
        "historical_authority_span_sha256": digest(old_span.encode()),
        "current_authority_span_sha256": digest(current_span.encode()),
        "normalized_payload_writer_equal": True,
        "normalization": "Only remove the historical initialSensorRecord error-return value and change local-writer &w to the current pointer w. Reset/auth/sensed framing moved outside write; authority field order, conditions, widths and values are equal.",
    }
    reader = NativeSchemaReader(ElfImageClient(canonical, 0x10000))

    class Bits(BitReader):
        def u(self, width):
            return self.read_uint(width)

    index = json.loads((EVIDENCE / "wire-stage-neighborhoods.json").read_text())
    indexed = {row["frame"]: row for row in index["stages"]}
    joins = []
    for frame in remote["original_s05"]["frames"]:
        original = bytes.fromhex(frame["payload_hex"])
        expected = indexed[frame["frame_order"]]
        assert digest(original) == expected["payload_sha256"]
        parsed = sensor_records(original[17:], True)
        for record in parsed["records"]:
            match = next(x for x in expected["decoded"]["records"]
                         if (x["key"], x["variant"], x["index"]) ==
                         (record["key"], record["variant"], record["index"]))
            assert record["payload_hex"] == match["payload_hex"]
            assert record["bits"] == match["bits"]
            # The historical tool hashes the right-aligned integer. Its
            # payload_hex is left aligned for decoding non-byte-sized bodies.
            assert record["sha256"] == match["sha256"]
            if record["variant"] != 2:
                continue
            bits = Bits(bytes.fromhex(record["payload_hex"]))
            reset, authority_present = bits.u(1), bits.u(1)
            authority = reader.read(bits, 0x80800868) if authority_present else None
            sensed_present = bits.u(1)
            assert bits.nbit == record["bits"] and not reset and not sensed_present
            joins.append({"original_frame": frame, "sensor_sequence": parsed["sequence"],
                          "record": record, "native_schema": "80800868",
                          "left_aligned_payload_sha256": digest(bytes.fromhex(record["payload_hex"])),
                          "reset": reset, "authority_present": authority_present,
                          "native_authority_fields": authority,
                          "sensed_present": sensed_present, "consumed_bits": bits.nbit})
    save(HERE / "carrier-historical-original-wire-joins.json", joins)

    artifacts = {}
    for name in ["first-drop-ground-enemies.png", "second-drop-ground-enemies.png",
                 "first-drop-dreg-before.png", "first-drop-dreg-killed.png",
                 "first-drop-native-summary.json", "divide-squads-before-kill.json",
                 "second-drop-aim-identity.json", "divide-sense-milestones.json",
                 "carrier_watch.py", "wire-stage-neighborhoods.json", "acceptance.json"]:
        path = EVIDENCE / name
        artifacts[str(path.relative_to(REPO))] = {"bytes": path.stat().st_size,
                                                 "sha256": digest(path.read_bytes())}
    receipt = {
        "id": "actors::source.carrier_passenger_joint_historical",
        "status": "historical joint observation; pending root review",
        "source_ids": ["sym_5c596ae5e2914e25d7289d13", "sym_9d4a2e9809e00c3344428b7f"],
        "supporting_route_source_ids": ["sym_3933a73c9a9cb47d2396ce1c", "sym_683ce1af8cbda14d1f026d74"],
        "claim": "The source-authored Guardian carrier published a referenced passenger squad and cohort generation 1 together with its demand. Guarded native samples resolved that exact squad into the carrier, observed phase 3 and four allocated members, and later original images show attacking ground passengers. The second carrier used two referenced squads, resolved as two and three members, with rendered attackers. This is a joint authored passenger-allocation observation.",
        "limits": [
            "Route, cohort generation and squad demand changed as an authored sequence. This does not isolate Squads, Generation, Operation, route Reference or named arguments.",
            "Original images show ground attackers; they do not establish the carrier flight path or each release animation.",
            "A generation-1 observation alone does not validate equal-generation suppression, clearing, rearming or all possible generations.",
            "First-drop observer sampling ended at carrier lifetime retirement. Storage relocation was guarded; the exact failed earlier transient was not observed.",
            "This historical result used guarded travel, camera assistance and 100x player vitality assistance, restored on teardown. No earned full-mission claim is made."
        ],
        "source_identity": source_identity,
        "historical_source_manifest_sha256": remote["source_manifest_sha256"],
        "historical_source_archive": "a3950x:/home/nickgregory/d1-generated-acceptance-20260926/source-mission-stages-checked.tar.gz",
        "historical_source_archive_sha256": remote["source_archive_sha256"],
        "historical_server_binary_sha256": "ecb17303564aa5f34dae9666f1b1cd31d0e3dbe15050f8107bde901204b29ecc",
        "original_trace": remote["original_s05"]["source"],
        "original_trace_sha256": remote["original_s05"]["source_sha256"],
        "original_wire_joins": "progress_logs/2026-10-26-visual-semantics/actors/carrier-historical-original-wire-joins.json",
        "original_wire_joins_sha256": digest((HERE / "carrier-historical-original-wire-joins.json").read_bytes()),
        "native_analysis_elf_sha256": digest(canonical_bytes),
        "current_runtime_elf_sha256": remote["current_elf_sha256"],
        "patch_manifest": "progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json",
        "unchanged_native_consumer_windows": remote["ranges"],
        "native_source": "captures/rpcs3/analysis/20260927-spawn-lifecycle/native-excerpts.json",
        "native_source_sha256": digest((REPO / "captures/rpcs3/analysis/20260927-spawn-lifecycle/native-excerpts.json").read_bytes()),
        "nas_bundle": "a3950x:" + REMOTE_BUNDLE,
        "artifacts": artifacts,
    }
    save(HERE / "carrier-historical-review.json", receipt)
    print("Verified three original S05 joins, exact native schema consumption, unchanged payload writer and five native consumer windows.")


if __name__ == "__main__":
    main()
