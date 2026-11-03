"""Decode closed originals for the narrowly controlled World Attack cohort."""

import hashlib
import json
from pathlib import Path

from inspect_equip_trace import Reader, children
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
CASE = ROOT / "evidence/cases/eq-world-attack-native-001/lair-baseline-005"
PHASES = {
    "A": CASE / "phase-A",
    "B": CASE / "phase-B",
    "A2": CASE.parent / "lair-baseline-006/phase-A2",
}
ELF = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/"
           "EBOOT.1.24.ca.elf")
EXPECTED = {
    "A": "7397777f5b406c7b2dda423c46ce5c8782765093c644ad02dea667c2a0c0d08d",
    "B": "e610aff4e8f9effd14a93389ce83e30ff2855d50f5d8e4847310a688986aacca",
    "A2": "7397777f5b406c7b2dda423c46ce5c8782765093c644ad02dea667c2a0c0d08d",
}


def sha(data):
    return hashlib.sha256(data).hexdigest()


def differences(a, b, path=""):
    if type(a) is not type(b):
        return [dict(path=path, before=a, after=b)]
    if isinstance(a, dict):
        if a.keys() != b.keys():
            raise RuntimeError("native decoded member shape differs: " + path)
        return [row for key in a for row in differences(a[key], b[key], path + "/" + str(key))]
    if isinstance(a, list):
        if len(a) != len(b):
            raise RuntimeError("native decoded array shape differs: " + path)
        return [row for index, value in enumerate(a)
                for row in differences(value, b[index], path + "/" + str(index))]
    return [] if a == b else [dict(path=path, before=a, after=b)]


def read_leg(leg, native, schemas):
    phase = PHASES[leg]
    trace = phase / "traces/decrypted_bap.jsonl"
    observations = json.loads((phase / "calibration/observations.json").read_text())
    if observations.get("shot_pulses_submitted") != 1:
        raise RuntimeError("leg is not a single pulse: " + leg)
    shot = observations["shot_submitted_at"]
    worlds, items, feedback = [], [], []
    full_body = full_fields = None
    for line in trace.open():
        frame = json.loads(line)
        if "payload_hex" not in frame:
            continue
        payload = bytes.fromhex(frame["payload_hex"])
        if frame.get("direction") == "server_to_client" and frame.get("id") == 123:
            for _, _, _, _, token, key, body in children(payload):
                if key == 0x60000019D4484597:
                    items.append(dict(frame_order=frame["frame_order"], token=f"{token:08x}",
                                      bytes=len(body), sha256=sha(body)))
                if token != 0x30D274D2 or key != 0x200000000EF35EC8:
                    continue
                reader = Reader(body)
                fields = native.read(reader, 0x808017FD)
                row = dict(frame_order=frame["frame_order"], bytes=len(body), sha256=sha(body),
                           fields_present=[i for i, field in enumerate(fields) if field["present"]],
                           bits_consumed=reader.position, full_loadout=fields[3]["present"])
                if fields[3]["present"]:
                    if sha(body) != EXPECTED[leg]:
                        raise RuntimeError("unexpected original full World: " + leg)
                    pairs = [entry[0]["value"] for entry in fields[3]["value"][13]["value"]]
                    row["primary_stats"] = [dict(index=p[0]["value"] - 128,
                                                 value=p[1]["value"] - 0x80000000)
                                            for p in pairs]
                    if full_body is not None and full_body != body:
                        raise RuntimeError("same-leg full World changed")
                    full_body, full_fields = body, fields
                worlds.append(row)
        if (frame.get("direction") != "client_to_server" or frame.get("id") != 8
                or len(payload) < 21 or int.from_bytes(payload[9:13], "big") != 6
                or payload[17:21] != bytes(4)):
            continue
        bits = Bits(payload[21:])
        prefix = bits.u(10)
        batch = []
        while bits.u(1):
            key, family, index = bits.u(32), bits.u(7) - 1, bits.u(16) - 32768
            if bits.u(1) != 1:
                raise RuntimeError("unexpected C06 sensor envelope")
            fields = native.read(bits, schemas[family])
            sequence = bits.u(32)
            batch.append(dict(key=f"{key:08x}", family=family, index=index,
                              sequence=sequence, fields=fields))
        tail = [bits.u(1) for _ in range(len(bits.data) * 8 - bits.pos)]
        if len(tail) > 7 or any(tail):
            raise RuntimeError("C06 tail did not decode completely")
        for member in batch:
            if member["key"] == "4c63792c" and member["family"] == 2 and member["index"] == 28:
                fields = member["fields"]
                if fields[8]["present"] or fields[9]["present"] or fields[10]["present"]:
                    feedback.append(dict(frame_order=frame["frame_order"], frame_ts=frame["frame_ts"],
                                         seconds_after_shot=frame["frame_ts"] - shot,
                                         prefix=prefix, complete_batch=batch, zero_tail_bits=len(tail)))
    if full_body is None or not any(row["sha256"] ==
            "9630c9dcfa101f301a535e9dfda982e89ff2881045ee0a7a81d50b8c06a6cf4c" for row in items):
        raise RuntimeError("original World or held complete runtime item missing")
    output = dict(trace_bytes=trace.stat().st_size, trace_sha256=sha(trace.read_bytes()),
                  worlds=worlds, item_publications=items, target_vitality_feedback=feedback)
    return full_body, full_fields, output


def main():
    if sha(ELF.read_bytes()) != "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8":
        raise RuntimeError("wrong pristine native schema source")
    Reader.u = Reader.uint
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    catalog = json.loads((ROOT / "attack-shanks-source/v2/internal/bap/content/"
                          "devils-lair_sensor_catalog.json").read_text())
    # The catalog's exact family/schema mapping is validated by the decoder,
    # rather than assigning labels to similarly shaped raw fields.
    schemas = {}

    def collect_schemas(value):
        if isinstance(value, dict):
            if value.get("sense_schema") and "variant" in value:
                family = int(value["variant"])
                schema = int(value["sense_schema"], 16)
                if family in schemas and schemas[family] != schema:
                    raise RuntimeError("catalog family has conflicting native sense schemas")
                schemas[family] = schema
            for child in value.values():
                collect_schemas(child)
        elif isinstance(value, list):
            for child in value:
                collect_schemas(child)

    collect_schemas(catalog)
    rows = {leg: read_leg(leg, native, schemas) for leg in ("A", "B", "A2")}
    delta = differences(rows["A"][1], rows["B"][1])
    if len(delta) != 1 or delta[0]["path"] != "/3/value/13/value/0/0/value/1/value":
        raise RuntimeError("full World difference is not the sole Primary stat 11 leaf")
    if rows["A"][0] != rows["A2"][0] or differences(rows["A"][1], rows["A2"][1]):
        raise RuntimeError("full World A2 did not exactly restore")
    for leg, (body, _, output) in rows.items():
        phase = PHASES[leg]
        with (phase / "original-native-cohort-join.json").open("x") as stream:
            json.dump(output, stream, indent=2)
            stream.write("\n")
        with (phase / "original-full-world.bin").open("xb") as stream:
            stream.write(body)
    result = dict(pristine_elf_sha256=sha(ELF.read_bytes()), sole_A_to_B_leaf=delta,
                  full_world_A_equals_A2=True,
                  legs={leg: {"phase_path": str(PHASES[leg]),
                              "trace_sha256": row[2]["trace_sha256"],
                              "full_world_sha256": sha(row[0]), "full_world_bytes": len(row[0])}
                        for leg, row in rows.items()},
                  limit="This source/wire join does not itself establish visual damage or a universal formula.")
    with (CASE / "original-native-cohort-join.json").open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps(result, indent=2))


if __name__ == "__main__":
    main()
