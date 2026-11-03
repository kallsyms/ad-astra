"""Inspect the actual passenger list and resolved first-carrier squad witness."""
from pathlib import Path
import hashlib
import json
import struct
import sys

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[3]
ACTORS = HERE.parent
sys.path.insert(0, str(REPO / "tools"))
from analyze_story_sensors import sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def field(rows, offset):
    row, = [row for row in rows if row["offset"] == offset]
    assert row["present"]
    return row["value"]


def main():
    elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    code = elf.read_bytes()
    assert hashlib.sha256(code).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    original = json.loads((ACTORS / "carrier-historical-original-wire-joins.json").read_text())
    wire = []
    for item in original:
        frame = item["original_frame"]
        packet = bytes.fromhex(frame["payload_hex"])
        assert frame["id"] == 9 and frame["conn_index"] == 1
        assert int.from_bytes(packet[9:13], "big") == 5
        assert len(packet) == 17 + int.from_bytes(packet[13:17], "big")
        body = sensor_records(packet[17:], True)
        retained = item["record"]
        record, = [r for r in body["records"]
                   if (r["key"], r["variant"], r["index"])
                   == (retained["key"], retained["variant"], retained["index"])]
        assert all(record[k] == retained[k] for k in ("bits", "payload_hex"))
        bits = Bits(bytes.fromhex(record["payload_hex"]))
        assert bits.u(1) == 0 and bits.u(1) == 1
        authority = native.read(bits, 0x80800868)
        assert bits.u(1) == 0 and bits.pos == record["bits"]
        pad = len(bytes.fromhex(record["payload_hex"])) * 8 - bits.pos
        assert 0 <= pad < 8 and bits.u(pad) == 0
        passenger_field, = [r for r in authority if r["offset"] == "8c0"]
        refs, generation = None, None
        if passenger_field["present"]:
            passengers = passenger_field["value"]
            vector = field(passengers, "0")
            count = field(vector, "0")
            refs = []
            for row in field(vector, "4"):
                reference = field(row, "8")
                refs.append(dict(registry=f"{field(reference, '0'):08x}",
                                 family=field(reference, "4") - 1,
                                 index=field(reference, "6") - 32768))
            assert len(refs) == count
            generation = field(passengers, "44")
        wire.append(dict(frame=frame["frame_order"], time=frame["frame_ts"],
                         target=f"{record['key']}:{record['variant']}:{record['index']}",
                         bits=record["bits"], packet_sha256=hashlib.sha256(packet).hexdigest(),
                         passenger_field_present=passenger_field["present"], references=refs,
                         passenger_generation=generation, fields=authority))
    assert wire[0]["references"] is None
    assert wire[1]["references"] == [dict(registry="9243dffb", family=1, index=14)]
    assert wire[2]["references"] == [dict(registry="9243dffb", family=1, index=16),
                                      dict(registry="9243dffb", family=1, index=15)]
    assert wire[1]["passenger_generation"] == wire[2]["passenger_generation"] == 1
    raw_lines = (HERE / "retained/selected-original-lines281.jsonl").read_bytes().splitlines()
    rows = [json.loads(line) for line in raw_lines]
    assert len(rows) == 9
    bound, = [row for row in rows if row["status"] == "bound"]
    squad, = [row for row in bound["entries"] if row["variant"] == 1 and row["index"] == 14]
    assert squad["key"] == "9243dffb" and squad["resource_handle"] == 469377251
    epochs = [row for row in rows if row["status"] == "storage-epoch"]
    assert [row["epoch"] for row in epochs] == [1, 2, 3]
    assert all(row["binding"]["identity"] == bound["binding"]["identity"] for row in epochs)
    samples = [row for row in rows if row["status"] == "sample"]
    old_join = json.loads((ACTORS / "carrier-historical-native-join.json").read_text())
    assert samples == old_join["selected_original_samples"]
    first, accepted, first_member, settled, later_clear = samples
    assert first["cohort_count"] == [0] and first["cohort_generation"] == [0]
    assert first["cohort_refs"] == [0x811C9DC5, 0xFF00FFFF] * 2
    for sample in samples:
        assert sample["epoch"] == 3
        assert sample["carrier_actor_identity"] == [0x46F58014, 0x14FB833F]
        assert sample["carrier_entity_identity"] == [0x14FB833F]
        assert sample["carrier_component_header"] == first["carrier_component_header"]
    for sample in (accepted, first_member, settled):
        assert sample["cohort_count"] == [1] and sample["cohort_generation"] == [1]
        assert sample["cohort_refs"][:2] == [0x9243DFFB, 0x0100000E]
        assert sample["carrier_squads"][1:3] == [squad["resource_handle"], 0]
        assert sample["squad_auth_count"] == [2]
        assert sample["squad_auth_demand"][:2] == [3, 1]
        assert sample["squad_demand"][:2] == [3, 1]
        assert sample["carrier_members"][0] == 4
    assert [row["squad_members"][0] for row in (accepted, first_member, settled)] == [0, 1, 4]
    assert accepted["carrier_phases"] == [3, 1] and settled["carrier_phases"] == [5, 5]
    assert first["time"] < wire[1]["time"] < accepted["time"] < settled["time"]
    assert later_clear["cohort_count"] == [0]
    # The consumed vector's count is zero even though the resource pair remains
    # in storage. Never turn those stale backing words into an active list count.
    assert all(sample["carrier_squads"][0] == 0 for sample in samples)
    historical = (HERE / "retained/historical_actor_sensor_state.go.txt").read_text()
    current = (REPO / "v2/internal/bap/actor_sensor_state.go").read_text()
    begin = "\tw.WriteBit(s.Passengers != nil)"
    finish = "\t\tw.WriteUint(uint64(p.Generation), 31)\n\t}"

    def tail(text):
        start = text.index(begin)
        return text[start:text.index(finish, start) + len(finish)]

    old_tail = tail(historical).replace("return initialSensorRecord{}, ", "return ").replace("(&w", "(w")
    assert old_tail == tail(current)
    declaration = current[current.index("type ActorPassengerState struct {"):current.index("type ActorPassengerState struct {") + 200]
    assert "Squads     []SensorReference" in declaration
    proof = json.loads((ACTORS / "passenger-squads080/native-source080.json").read_text())
    phoff = struct.unpack_from(">Q", code, 32)[0]
    size, count = struct.unpack_from(">HH", code, 54)
    headers = [struct.unpack_from(">IIQQQQQQ", code, phoff + i * size) for i in range(count)]
    spans = []
    for span in proof["reverified_spans"]:
        start, end = int(span["first"], 16), int(span["end_exclusive"], 16)
        matches = [(i, h) for i, h in enumerate(headers)
                   if h[0] == 1 and h[1] & 1 and h[3] <= start < end <= h[3] + h[5]]
        assert len(matches) == 1
        index, header = matches[0]
        offset = header[2] + start - header[3]
        actual = code[offset:offset + end - start]
        assert actual.hex() == span["raw_hex"] and hashlib.sha256(actual).hexdigest() == span["sha256"]
        spans.append(dict(role=span["role"], start=span["first"], end_exclusive=span["end_exclusive"],
                          PT_LOAD=index, file_offset=offset, sha256=span["sha256"]))
    result = dict(status="PASS", original_whole_S05=wire, original_native_lines=len(rows),
                  first_carrier_squad_resource=squad, original_native_samples=samples,
                  current_and_historical_passenger_writer_tail_equal=True,
                  writer_tail_sha256=hashlib.sha256(tail(current).encode()).hexdigest(),
                  pristine_source_spans=spans,
                  limits=["First carrier's exact F1:14 reference/current authority and resolved resource pair only.",
                          "Carrier vector count is zero after consumption; resource backing words are not an active-list echo.",
                          "Four carrier member requests precede actual squad0→1→4 allocation. No immediate demand=actual claim.",
                          "Second carrier's two references are exact wire context; no new two-list native claim.",
                          "Route, generation1 and demand cochange; no isolated attachment, order, clear, capacity or rearm grade."])
    path = HERE / "native281.json"
    path.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(status="PASS", whole_S05=len(wire), original_native_lines=len(rows),
                          sampled_native_states=len(samples), pristine_spans=len(spans),
                          sha256=hashlib.sha256(path.read_bytes()).hexdigest())))


if __name__ == "__main__":
    main()
