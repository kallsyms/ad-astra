"""Replay the original001 warm-retention corpus without borrowing007's result."""
from pathlib import Path
import hashlib
import json
import struct
import sys

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[3]
sys.path.insert(0, str(REPO / "tools"))
from analyze_story_sensors import sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def digest(raw):
    return hashlib.sha256(raw).hexdigest()


def end(bits, raw):
    pad = len(raw) * 8 - bits.pos
    assert 0 <= pad < 8 and bits.u(pad) == 0


def main():
    manifest = json.loads((HERE.parent / "f2-enabled-negative-manifest.json").read_text())
    elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    raw_elf = elf.read_bytes()
    assert digest(raw_elf) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    phoff = struct.unpack_from(">Q", raw_elf, 32)[0]
    size, count = struct.unpack_from(">HH", raw_elf, 54)
    headers = [struct.unpack_from(">IIQQQQQQ", raw_elf, phoff + i * size) for i in range(count)]
    header, = [h for h in headers if h[0] == 1 and h[1] & 1
               and h[3] <= 0x256E30 < 0x25730C <= h[3] + h[5]]
    offset = header[2] + 0x256E30 - header[3]
    source_hash = digest(raw_elf[offset:offset + 0x25730C - 0x256E30])
    assert source_hash == "c66f170a9617b2584cfb0bfd67084098964ff3720158f942d2ba47054511eb59"
    publications = json.loads((HERE / "retained/joined-publications.json").read_text())
    authority = []
    for publication in publications:
        selected = [x for x in publication["original_records"]
                    if (x["record"]["key"], x["record"]["variant"], x["record"]["index"])
                    == ("4c63792c", 2, 28)]
        assert len(selected) == 1
        item = selected[0]
        frame = item["original_frame"]
        raw = bytes.fromhex(frame["payload_hex"])
        assert frame["id"] == 9 and frame["conn_index"] == 1
        assert len(raw) == 17 + int.from_bytes(raw[13:17], "big")
        assert int.from_bytes(raw[9:13], "big") == 5
        body = sensor_records(raw[17:], True)
        record, = [r for r in body["records"]
                   if (r["key"], r["variant"], r["index"]) == ("4c63792c", 2, 28)]
        assert all(record[k] == item["record"][k] for k in ("bits", "payload_hex"))
        bits = Bits(bytes.fromhex(record["payload_hex"]))
        reset = bool(bits.u(1))
        assert bits.u(1) == 1
        fields = native.read(bits, 0x80800868)
        assert bits.u(1) == 0 and bits.pos == record["bits"]
        end(bits, bytes.fromhex(record["payload_hex"]))
        authority.append(dict(frame=frame["frame_order"], time=frame["frame_ts"],
                              case_id=publication["case_id"], reset=reset,
                              original_packet_sha256=digest(raw), record_bits=record["bits"], fields=fields))
    assert [x["record_bits"] for x in authority] == [45, 14, 14]
    indexed = [{x["offset"]: x for x in item["fields"]} for item in authority]
    assert indexed[0]["0"]["value"] == 1 and indexed[0]["0"]["present"]
    assert all(not x["0"]["present"] for x in indexed[1:])
    assert [x["6"]["value"] for x in indexed] == [1, 0, 1]
    assert [x["4"]["value"] for x in indexed] == [1, 1, 1]
    assert [x["5"]["value"] for x in indexed] == [1, 1, 1]
    assert all(not x[k]["present"] for x in indexed for k in ("8", "2c", "b0", "8c0"))
    assert [x for x, y in zip(authority[1]["fields"], authority[2]["fields"]) if x != y] == [indexed[1]["6"]]
    samples = []
    for label, phase in zip(("A", "B", "A2"), manifest["phases"]):
        raw = (HERE / "retained" / f"{label}-samples.json").read_bytes()
        assert digest(raw) == phase["samples_sha256"]
        rows = json.loads(raw)
        assert len(rows) == 8
        for row in rows:
            assert row["screenshot_sha256"] == phase["image_hashes"][row["index"]]["sha256"]
            for bracket in ("before", "after"):
                sample = row[bracket]
                assert sample["qualified"] and sample["writes"] == sample["inputs_sent"] == 0
                assert sample["before"]["current"] == sample["after"]["current"] == 152
                assert sample["before"]["guardian"] == sample["after"]["guardian"] == 1912308442
                read = sample["native"]
                sensor = read["sensor"]
                assert read["pid"] == 131231 and read["bound"]
                assert (sensor["key"], sensor["variant"], sensor["index"]) == ("4c63792c", 2, 28)
                assert sensor["auth_schema"] == "80800868" and sensor["sense_schema"] == "808005d9"
                assert read["bound_actor_handle"] == "0ef58007" and read["entity_owner"] == "77fb804f"
                assert sample["before"]["timestamp"] < read["sample_unix"] < sample["after"]["timestamp"]
                if bracket == "before":
                    assert sample["after"]["timestamp"] <= row["screenshot_started"]
                else:
                    assert row["screenshot_finished"] <= sample["before"]["timestamp"]
                samples.append(dict(phase=label, index=row["index"], bracket=bracket,
                                    time=read["sample_unix"], actor=read["bound_actor_handle"],
                                    owner=read["entity_owner"], actor_address=read["actor_address"],
                                    entity_address=read["entity_address"], resource=sensor["resource_handle"],
                                    header=read["resource_header_words"], flags=read["entity_flags_raw"]))
        assert digest((HERE / "retained" / f"{label}-00.png").read_bytes()) == phase["image_hashes"][0]["sha256"]
    assert len({(x["actor_address"], x["entity_address"], x["resource"], tuple(x["header"])) for x in samples}) == 1
    assert authority[0]["time"] < min(x["time"] for x in samples if x["phase"] == "A")
    assert max(x["time"] for x in samples if x["phase"] == "A") < authority[1]["time"]
    assert authority[1]["time"] < min(x["time"] for x in samples if x["phase"] == "B")
    assert max(x["time"] for x in samples if x["phase"] == "B") < authority[2]["time"]
    assert authority[2]["time"] < min(x["time"] for x in samples if x["phase"] == "A2")
    catalog = json.loads((REPO / "v2/internal/bap/content/devils-lair_sensor_catalog.json").read_text())
    schemas = {s["variant"]: int(s["sense_schema"], 16)
               for scene in catalog["scenario"]["scenes"] for s in scene["sensors"] if s.get("sense_schema")}
    original_c06 = json.loads((HERE / "retained/original-C06.json").read_text())
    feedback = []
    for frame in original_c06["selected_original_frames"]:
        raw = bytes.fromhex(frame["payload_hex"])
        assert frame["id"] == 8 and frame["conn_index"] == 1
        assert len(raw) == 21 + int.from_bytes(raw[13:17], "big")
        assert int.from_bytes(raw[9:13], "big") == 6 and raw[17:21] == bytes(4)
        bits = Bits(raw[21:])
        prefix = bits.u(10)
        count, selected = 0, []
        while bits.u(1):
            key, family, index = f"{bits.u(32):08x}", bits.u(7) - 1, bits.u(16) - 32768
            present = bool(bits.u(1))
            fields = native.read(bits, schemas[family]) if present else None
            sequence = bits.u(32)
            count += 1
            if (key, family, index) == ("4c63792c", 2, 28):
                selected.append(dict(present=present, fields=fields, sequence=sequence))
        end(bits, raw[21:])
        assert len(selected) == 1
        feedback.append(dict(frame=frame["frame_order"], time=frame["frame_ts"],
                             packet_sha256=digest(raw), prefix=prefix, complete_records=count,
                             selected=selected[0]))
    assert len(feedback) == 49
    images = json.loads((HERE / "retained/original-images276.json").read_text())
    assert images["status"] == "PASS" and len(images["files"]) == 24
    result = dict(status="PASS", original_case="actors::runtime.f2.enabled_same_generation_retention",
                  original_whole_S05=authority, native_brackets=samples, original_complete_C06=feedback,
                  native_source_sha256=source_hash, original_image_hashes_verified=24,
                  locally_viewed_originals=["retained/A-00.png", "retained/B-00.png", "retained/A2-00.png"],
                  limits=["Old001 actor0ef58007/owner77fb804f only; no borrowing007 actor17f58007 or root113/114/464 grades.",
                          "The screenshots show a Shank cohort in the region, not independently identified rendered actor0ef58007.",
                          "Native brackets retain the exact binding after sparse Enabled changes. They do not independently read the authority Enabled scalar or cache Generation.",
                          "Generation1 is explicit in setup and absent in both14-bit updates. Absence is not generation0.",
                          "No AI-disable/visibility/destruction/allocation-only/other-enum/Generation or universal lifecycle conclusion."])
    path = HERE / "native276.json"
    path.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(status="PASS", whole_S05=3, whole_C06=len(feedback),
                          complete_C06_records=sum(x["complete_records"] for x in feedback),
                          native_brackets=len(samples), original_images=24,
                          output_sha256=digest(path.read_bytes()))))


if __name__ == "__main__":
    main()
