#!/usr/bin/env python3
"""Inspect the real SABER deposit feedback before subsequent authority."""
import hashlib
import json
from pathlib import Path
import struct
import sys

from review_saber_attachment_history import dynamic, field, remote


REPO = Path(__file__).resolve().parents[3]
HERE = Path(__file__).resolve().parent
EVIDENCE = REPO / "captures/rpcs3/analysis/20261010-saber-carry-native"
TRACE = "/mnt/srv/tmp/d1-visual-semantics-20261026/actors/trial-001/bundles/historical-saber-attachment001/trace.jsonl"
TRACE_SHA = "decaca9105eac6fdf6b9f83756b24e0ad63d134c82f9c5b889f0e7b61cd77da8"


def digest(data):
    return hashlib.sha256(data).hexdigest()


def main():
    sys.path.insert(0, str(REPO / "tools"))
    from analyze_collection_trial import incident
    from analyze_story_sensors import sensor_records
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits

    trace = remote("epyc2", f"from pathlib import Path;import sys;sys.stdout.buffer.write(Path({TRACE!r}).read_bytes())")
    assert digest(trace) == TRACE_SHA
    elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    canonical = elf.read_bytes()
    assert digest(canonical) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    catalog = json.loads((REPO / "v2/internal/bap/content/fallen-saber_sensor_catalog.json").read_text())
    schemas = {s["variant"]: int(s["sense_schema"], 16) for scene in catalog["scenario"]["scenes"]
               for s in scene["sensors"] if s.get("sense_schema")}
    frames = [json.loads(line) for line in trace.splitlines()]
    frames = [frame for frame in frames if frame.get("kind") == "bap_frame" and frame.get("conn_index") == 1]
    s05, c06, complete, c12 = [], [], 0, None
    for frame in frames:
        packet = bytes.fromhex(frame["payload_hex"])
        kind = int.from_bytes(packet[9:13], "big") if len(packet) >= 17 else None
        if frame["id"] == 9 and kind == 5:
            stream = sensor_records(packet[17:], True)
            for record in stream["records"]:
                if (record["key"], record["variant"], record["index"]) != ("31978f1d", 4, 111):
                    continue
                bits = Bits(bytes.fromhex(record["payload_hex"]))
                reset, authority = bool(bits.u(1)), bool(bits.u(1))
                values = native.read(bits, 0x808007d9) if authority else None
                sensed = bool(bits.u(1))
                sensed_values = native.read(bits, 0x80800387) if sensed else None
                assert bits.pos == record["bits"]
                argument, = dynamic(values, "80802140")
                s05.append(dict(original_frame=frame, record=record, sensor_sequence=stream["sequence"],
                                reset=reset, native_authority_fields=values, native_sensed_fields=sensed_values,
                                generation=field(values, "0") - 0x80000000, enabled=bool(field(values, "4")),
                                interaction_revision=field(argument, "c") - 0x80000000,
                                interaction_active=bool(field(argument, "10")), consumed_bits=bits.pos))
        if frame["id"] == 8 and kind == 6 and 1791664750 <= frame["frame_ts"] <= 1791666060:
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
                if (key, family, index) == ("31978f1d", 4, 111):
                    interaction, = dynamic(values, "80802021")
                    item.update(interaction_active=bool(field(interaction, "0")),
                                interaction_revision=field(interaction, "4") - 0x80000000,
                                generation=field(values, "0") - 0x80000000,
                                has_live_entity=bool(field(values, "4")))
                records.append(item)
            remaining = len(body) * 8 - bits.pos
            assert remaining <= 7 and not bits.u(remaining)
            complete += 1
            if any("interaction_active" in item for item in records):
                c06.append(dict(original_frame=frame, body_hex=body.hex(), body_sha256=digest(body),
                                prefix=prefix, records=records, all_bits_consumed=True))
        if frame["frame_order"] == 2724:
            assert frame["id"] == 8 and kind == 0x12 and packet[17:21] == bytes(4)
            event = incident(packet[21:])
            assert event["events"] == [2805] and event["arguments"] == []
            payload = bytes.fromhex(event["payload_hex"])
            bits = Bits(payload)
            values = native.read(bits, 0x80802f35)
            used, remaining = bits.pos, len(payload) * 8 - bits.pos
            assert remaining <= 7 and not bits.u(remaining)
            header, player = field(values, "0"), field(values, "18")
            subject = field(header, "8")
            assert field(subject, "8") == field(player, "0") == 0x2000000011f35ec8
            c12 = dict(original_frame=frame, incident=event, native_schema="80802f35", native_fields=values,
                       consumed_payload_bits=used, all_bits_consumed=True, subject_character_key="2000000011f35ec8",
                       player_character_key="2000000011f35ec8", interaction_token=f"{field(values, '40'):08x}",
                       position=struct.unpack(">fff", field(values, "50").to_bytes(12, "big")))
    assert complete == 1241 and len(s05) == 9 and len(c06) == 3 and c12 is not None
    assert [row["original_frame"]["frame_order"] for row in c06] == [1754, 2725, 2729]
    target = [next(item for item in row["records"] if "interaction_active" in item) for row in c06]
    assert [(row["interaction_active"], row["interaction_revision"]) for row in target] == [(False, 2), (True, 2), (False, 3)]
    assert target[0]["generation"] == target[1]["generation"] == 1
    assert all(not row["interaction_active"] for row in s05)
    last_before = [row for row in s05 if row["original_frame"]["frame_order"] < 2725][-1]
    assert last_before["original_frame"]["frame_order"] == 1753
    assert last_before["interaction_revision"] == 2 and not last_before["reset"]
    first_after = [row for row in s05 if row["original_frame"]["frame_order"] > 2725][0]
    assert first_after["original_frame"]["frame_order"] == 2726
    assert c12["original_frame"]["frame_ts"] < c06[1]["original_frame"]["frame_ts"] < first_after["original_frame"]["frame_ts"]
    controller = json.loads((EVIDENCE / "deposit-square-control.json").read_text())
    assert controller["started"] < c12["original_frame"]["frame_ts"] < controller["ended"]

    old_source = remote("epyc2", "from pathlib import Path;import sys;sys.stdout.buffer.write(Path('/mnt/srv/tmp/d1-visual-semantics-20261026/actors/trial-001/bundles/historical-saber-attachment001/historical-source/object_sense_state.go').read_bytes())")
    assert digest(old_source) == "dd756f5878a3713976559ed808c3fe43bca3567cce8d0f894032087ccbfcd0f5"
    old, current = old_source.decode(), (REPO / "v2/internal/bap/object_sense_state.go").read_text()
    start, end = "type ObjectInteractionSenseState struct {", "// ObjectState returns"
    old_span = old[old.index(start):old.index(end)]
    current_span = current[current.index(start):current.index(end)]
    assert old_span == current_span
    ranges = [dict(start="00c82330", end_exclusive="00c82820",
                   purpose="Interaction acceptance, activation, authority update and sensed producer",
                   sha256=digest(canonical[0xc82330-0x10000:0xc82820-0x10000]))]
    code = f"""from pathlib import Path
import hashlib,json
b=Path('/home/nickgregory/d1-shared-runtime/current-ps3-1.24/config-lower/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf').read_bytes()
for r in {ranges!r}:
 a,z=int(r['start'],16),int(r['end_exclusive'],16)
 assert hashlib.sha256(b[a-0x10000:z-0x10000]).hexdigest()==r['sha256']
print(json.dumps({{'boot_sha256':hashlib.sha256(b).hexdigest(),'windows':{ranges!r}}}))
"""
    identity = json.loads(remote("a3950x", code))
    assert identity["boot_sha256"] == "81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c"
    result = dict(id="actors::source.saber_interaction_historical_join001", status="pending root review",
                  trace=dict(path="epyc2:" + TRACE, bytes=len(trace), sha256=TRACE_SHA),
                  connection=1, bounded_complete_c06_count=complete, s05=s05, c06=c06, c12=c12,
                  ordinary_square=controller, native_identity=identity,
                  source_equality=dict(path="v2/internal/bap/object_sense_state.go", old_file_sha256=digest(old_source),
                                       current_file_sha256=digest(current.encode()), identical_declaration_and_getter=True,
                                       identical_span_sha256=digest(current_span.encode())),
                  ordering=dict(baseline_authority=1753, baseline_sensed=1754, ordinary_incident=2724,
                                active_feedback=2725, first_following_authority=2726, later_reset_authority=2727,
                                cleanup_feedback=2729),
                  limits=["The historical prompt and post-action weapon views establish interaction context, not a per-frame Active animation.",
                          "Revision 2 is held during the false-to-true observation; no independent Revision behavior is proposed.",
                          "The later false/revision-3 report follows covarying generation/Enabled changes and is cleanup context only.",
                          "The shared authored token alone does not identify one object. Native source binding, exact feedback and controller context are retained together.",
                          "No new runtime, generic interaction-mode enum, counter, completion or isolated field-write causality claim."])
    with (HERE / "saber-interaction-historical-native-join.json").open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps(dict(s05=len(s05), c06=len(c06), complete_c06=complete, c12=2724,
                          native_windows=1, identical_getter=True)))


if __name__ == "__main__":
    main()
