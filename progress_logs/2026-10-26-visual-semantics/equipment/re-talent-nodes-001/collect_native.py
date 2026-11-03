"""Independently qualify complete ordinary Nodes phase publications."""

import argparse
import hashlib
import json
from pathlib import Path

from inspect_equip_trace import Reader, children
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
ELF = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf")


def plain(value):
    if isinstance(value, dict) and "present" in value:
        return plain(value.get("value")) if value["present"] else None
    if isinstance(value, list):
        return [plain(child) for child in value]
    return value


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--phase", choices=("A", "B", "A2"), required=True)
    parser.add_argument("--final", action="store_true")
    parser.add_argument("--run-label")
    args = parser.parse_args()
    label = args.run_label or args.phase
    assert label in (args.phase, args.phase + "-recovery001")
    case = ROOT / "evidence/cases/eq-talent-nodes-001" / label
    output = case / ("native-final" if args.final else "native-initial")
    assert not output.exists()
    assert hashlib.sha256(ELF.read_bytes()).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    Reader.u = Reader.uint
    trace = (case / "traces/decrypted_bap.jsonl").read_bytes()
    trace = trace[:trace.rfind(b"\n") + 1]
    rows, full = [], {}
    for line in trace.splitlines():
        frame = json.loads(line)
        if frame.get("direction") != "server_to_client" or frame.get("id") != 123:
            continue
        for parent_type, parent_key, sequence, flags, token, key, body in children(bytes.fromhex(frame["payload_hex"])):
            family = None
            if token == 0x0EB6AC38 and key == 0x60000019D42416A9:
                family, schema = "item", 0x80801732
            elif token == 0x30D274D2 and key == 0x200000000EF35EC8:
                family, schema = "world", 0x808017FD
            elif parent_type == 4 and token == 0xEB4B8439 and key == 0x200000000EF35EC8:
                # 80801743 is a one-field wrapper; the direct body codec used
                # by the production selected writer is 80801714.
                family, schema = "selected", 0x80801714
            if family is None:
                continue
            reader = Reader(body)
            decoded = native.read(reader, schema)
            padding = len(body) * 8 - reader.position
            assert 0 <= padding < 8 and reader.uint(padding) == 0, (family, frame["frame_order"])
            digest = hashlib.sha256(body).hexdigest()
            record = {"family": family, "frame_order": frame["frame_order"], "frame_ts": frame["frame_ts"],
                      "context": frame["context"], "parent_type": parent_type, "key": f"{key:016x}",
                      "token": f"{token:08x}", "sequence": sequence, "bytes": len(body),
                      "native_bits": len(body) * 8 - padding, "sha256": digest}
            value = plain(decoded)
            if family == "item" and len(body) == 155:
                record["node16"] = value[4][3][16][0]
                assert record["node16"] == (0 if args.phase == "B" else 1)
                full[family] = (body, decoded, record)
            elif family == "world" and len(body) >= 1500:
                assert digest == "9fb7649c6dcda3df7a51d27c8e7ae83a93af43b9d1d8791bc3dc00607128d4a9"
                full[family] = (body, decoded, record)
            elif family == "selected" and len(body) >= 10000:
                assert value[5][0][0] == 0x60000019D42416A9, value[5][0]
                record["equipped_subclass_key"] = "60000019d42416a9"
                full[family] = (body, decoded, record)
            rows.append(record)
    assert set(full) == {"item", "world", "selected"}, list(full)
    output.mkdir()
    for family, (body, decoded, record) in full.items():
        (output / (family + ".body.bin")).write_bytes(body)
        (output / (family + ".native.json")).write_text(json.dumps(decoded, indent=2) + "\n")
    result = {"phase": args.phase, "trace_prefix_sha256": hashlib.sha256(trace).hexdigest(),
              "complete_trace_prefix_bytes": len(trace), "rows": rows,
              "full_originals": {name: value[2] for name, value in full.items()},
              "scope": "Original ordinary publications and exact equipped Striker membership. No native keyed-item-cache, UI acquisition effect or gameplay claim from these bytes alone."}
    (output / "receipt.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(result["full_originals"], indent=2))


if __name__ == "__main__":
    main()
