"""Read full native C03 identities before world exposure; emit only safe hashes."""
import argparse
import hashlib
import json
from pathlib import Path
import shlex
import subprocess
import sys

TOOLS = Path(__file__).resolve().parents[4] / "tools"
sys.path.insert(0, str(TOOLS))
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits

ELF_SHA256 = "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
EXPECTED = {
    "2000000021f35ec8": "400000001abad13f",
    "2000000031f35ec8": "400000002abad13f",
}
REMOTE_EXTRACT = """import hashlib,json,sys
from pathlib import Path
data=Path(sys.argv[1]).read_bytes()
data=data[:data.rfind(b'\\n')+1]
rows=[]
for line in data.splitlines():
 row=json.loads(line)
 if row.get('kind')!='bap_frame' or row.get('direction')!='client_to_server' or row.get('id')!=8:continue
 payload=bytes.fromhex(row['payload_hex'])
 if len(payload)>=17 and int.from_bytes(payload[9:13],'big')==3:rows.append(row)
print(json.dumps(dict(bytes=len(data),sha256=hashlib.sha256(data).hexdigest(),rows=rows)))
"""


def capture(host, trace):
    command = shlex.join(["python3", "-c", REMOTE_EXTRACT, str(trace)])
    result = subprocess.run(["ssh", "-o", "BatchMode=yes", host, command],
                            capture_output=True, check=True, text=True, timeout=30)
    return json.loads(result.stdout)


def field(tree, offset):
    matches = [entry for entry in tree if int(entry["offset"], 16) == offset]
    if len(matches) != 1 or not matches[0]["present"]:
        raise ValueError(f"required native field +{offset:x} absent or ambiguous")
    return matches[0]["value"]


def decode_row(native, row):
    payload = bytes.fromhex(row["payload_hex"])
    if len(payload) < 21 or int.from_bytes(payload[9:13], "big") != 3:
        raise ValueError("full C08 selected-join envelope required")
    if int.from_bytes(payload[13:17], "big") != len(payload) - 21:
        raise ValueError("C03 declared body length mismatch")
    bits = Bits(payload[21:])
    tree = native.read(bits, 0x80800E98)
    consumed = bits.pos
    padding = len(bits.data) * 8 - consumed
    if not 0 <= padding < 8 or bits.u(padding):
        raise ValueError("C03 body was not completely consumed with zero padding")
    if field(tree, 8).to_bytes(8, "big") != payload[:8]:
        raise ValueError("inner/outer C03 service token mismatch")
    identity = field(tree, 0x10)
    hardware = bytes(field(entry, 1) for entry in field(identity, 0))
    if len(hardware) != 8:
        raise ValueError("full eight-byte native hardware identity required")
    account = f"{field(identity, 0x10):016x}"
    character = f"{field(identity, 0x18):016x}"
    if EXPECTED.get(character) != account:
        raise ValueError("C03 account/selected-character differs from the owned pair")
    return dict(frame=row["frame_order"], conn=row["conn_index"], time=row["frame_ts"],
                account=account, character=character,
                hw_sha256=hashlib.sha256(hardware).hexdigest(), consumed_bits=consumed,
                zero_padding_bits=padding, payload_sha256=hashlib.sha256(payload).hexdigest())


def decode_capture(captured, elf):
    if hashlib.sha256(elf.read_bytes()).hexdigest() != ELF_SHA256:
        raise ValueError("canonical native descriptor ELF changed")
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    rows = [decode_row(native, row) for row in captured["rows"]]
    by_character = {}
    for row in rows:
        by_character.setdefault(row["character"], set()).add(row["hw_sha256"])
    if set(by_character) != set(EXPECTED) or any(len(values) != 1 for values in by_character.values()):
        raise ValueError("both owned identities with consistent current hardware are required")
    return dict(schema="80800e98", input_bytes=captured["bytes"],
                input_sha256=captured["sha256"], rows=rows,
                hardware={key: next(iter(value)) for key, value in by_character.items()},
                scope="Full received C03 identity association only; no field or liveness claim")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--host", required=True)
    parser.add_argument("--trace", type=Path, required=True)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if args.output.exists():
        parser.error("preserve prior evidence; a new output is required")
    result = decode_capture(capture(args.host, args.trace), args.elf)
    result["input_path"] = args.host + ":" + str(args.trace)
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(hardware=result["hardware"], whole_C03_count=len(result["rows"]))))


if __name__ == "__main__":
    main()
