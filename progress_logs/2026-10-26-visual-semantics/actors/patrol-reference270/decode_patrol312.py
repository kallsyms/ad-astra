"""Full native F4 authority/Patrol.Reference decode and original S05 join."""
import argparse
import copy
import hashlib
import json
from pathlib import Path
import sys

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parents[3] / "tools"))
from analyze_story_sensors import sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits
from call_support009 import json_lines


def field(rows, offset):
    row, = [row for row in rows if row["offset"] == offset and row["present"]]
    return row["value"]


def patrol_fields(fields):
    arguments = field(fields, "10")
    rows = field(arguments, "10")
    if field(arguments, "0") != 3 or len(rows) != 3:
        raise RuntimeError("exact three captured dynamic arguments required")
    variants = [field(row, "40") for row in rows]
    if [row["handle"] for row in variants] != ["80802140", "80802ba1", "8080279a"]:
        raise RuntimeError("captured Filter/Patrol/Device argument shape differs")
    if not all(row["selector_present"] for row in variants):
        raise RuntimeError("dynamic native selector absent")
    return variants[1]["fields"]


class RecordDecoder:
    def __init__(self, elf):
        elf = Path(elf)
        if hashlib.sha256(elf.read_bytes()).hexdigest() != "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8":
            raise RuntimeError("exact canonical native ELF required")
        self.native = NativeSchemaReader(ElfImageClient(elf, 0x10000))

    def decode(self, record):
        if (record["key"], record["variant"], record["index"]) != ("639c0b08", 4, 1):
            raise RuntimeError("wrong full terminal authority")
        payload = bytes.fromhex(record["payload_hex"])
        bits = Bits(payload)
        reset = bool(bits.u(1))
        if not bits.u(1):
            raise RuntimeError("terminal authority absent")
        fields = self.native.read(bits, 0x808007D9)
        sensed = None
        if bits.u(1):
            sensed = dict(unknown=bool(bits.u(1)), reset=bool(bits.u(1)), state_present=bool(bits.u(1)))
            sensed["fields"] = self.native.read(bits, 0x80800387) if sensed["state_present"] else None
            sensed["sequence"] = bits.u(32)
        if bits.pos != record["bits"]:
            raise RuntimeError("full native F4 body not consumed")
        padding = len(payload) * 8 - bits.pos
        if not 0 <= padding < 8 or bits.u(padding):
            raise RuntimeError("nonzero native padding")
        argument = patrol_fields(fields)
        reference = field(argument, "4")
        source = field(fields, "8")
        if (field(fields, "4") != 1 or field(argument, "0") != 1
                or [field(source, key) for key in ("0", "4", "6")] != [0x811C9DC5, 0, 32767]):
            raise RuntimeError("captured enabled/available SourceNULL context changed")
        return dict(fields=fields, reset=reset, sensed=sensed, consumed_bits=bits.pos,
                    generation=field(fields, "0") - 0x80000000,
                    reference_native=[field(reference, key) for key in ("0", "4", "6")])

    def check(self, record, step, baseline):
        value = self.decode(record)
        expected = [0x0EC11855, 34, 32951] if step == 1 else [0x811C9DC5, 0, 32767]
        if value["reset"] or value["sensed"] is not None or value["reference_native"] != expected:
            raise RuntimeError("written native Reference/reset/sensed shape differs")
        normalized = copy.deepcopy(value["fields"])
        reference = field(patrol_fields(normalized), "4")
        original = field(patrol_fields(baseline["fields"]), "4")
        reference[:] = copy.deepcopy(original)
        if normalized != baseline["fields"] or value["generation"] != baseline["generation"]:
            raise RuntimeError("a held authority/argument field changed alongside Reference")
        return value


def written_frame(proof, receipt):
    expected = receipt["result"]
    found = []
    for row in json_lines(Path(proof["trace_path"])):
        if (row.get("kind") != "bap_frame" or row.get("direction") != "server_to_client"
                or row.get("conn_index") != proof["activity_connection"] or row.get("id") != 9):
            continue
        payload = bytes.fromhex(row.get("payload_hex", ""))
        if len(payload) < 17 or int.from_bytes(payload[9:13], "big") != 5:
            continue
        if len(payload) != 17 + int.from_bytes(payload[13:17], "big"):
            raise RuntimeError("incomplete original whole S05 envelope")
        state = sensor_records(payload[17:], include_payload=True)
        if state["epoch"] != expected["epoch"] or state["sequence"] != expected["sensor_sequence_after"]:
            continue
        target, = [record for record in state["records"]
                   if (record["key"], record["variant"], record["index"]) == ("639c0b08", 4, 1)]
        found.append(dict(frame_order=row["frame_order"], frame_ts=row["frame_ts"], records=state["records"],
                          epoch=state["epoch"], sequence=state["sequence"], record=target,
                          whole_envelope_hex=payload.hex(), body_sha256=hashlib.sha256(payload[17:]).hexdigest()))
    if len(found) != 1:
        raise RuntimeError("exactly one original terminal whole-writer record required")
    return found[0]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("input", "elf", "output"):
        parser.add_argument("--" + name, type=Path, required=True)
    args = parser.parse_args()
    decoder = RecordDecoder(args.elf)
    selected = []
    for row in json.loads(args.input.read_text()):
        body = bytes.fromhex(row["whole_s05_hex"])
        state = sensor_records(body, include_payload=True)
        target, = [record for record in state["records"]
                   if (record["key"], record["variant"], record["index"]) == ("639c0b08", 4, 1)]
        selected.append(dict(step=row["step"], body_sha256=hashlib.sha256(body).hexdigest(),
                             whole_records=state["records"], record=target, decoded=decoder.decode(target)))
    if [row["step"] for row in selected] != [1, 2]:
        raise RuntimeError("exact B/restoration controls required")
    baseline = selected[1]["decoded"]
    if baseline["reference_native"] != [0x811C9DC5, 0, 32767]:
        raise RuntimeError("restored original Reference is not NULL")
    for row in selected:
        decoder.check(row["record"], row["step"], baseline)
    result = dict(status="PASS", input_sha256=hashlib.sha256(args.input.read_bytes()).hexdigest(), results=selected,
                  scope="Actual normal-admission/projector/serialized whole-writer controls. Native descriptors independently verify only Patrol.Reference changes; Generation/Enabled/Object.Source/Available/Filter/Device/all unknown arguments held. No live application or pixels.")
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(status="PASS", whole_S05=2, native_F4=2, sha256=hashlib.sha256(args.output.read_bytes()).hexdigest())))


if __name__ == "__main__":
    main()
