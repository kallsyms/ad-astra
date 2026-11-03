"""Retain the exact common sensor reset-bit initialization path, without runtime claims."""

import argparse
import hashlib
import json
from pathlib import Path
import subprocess
import sys


ROOT = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(ROOT / "tools"))
from elf_ppc_refs import parse_sections
from resolve_bap7b_descriptors import ElfImageClient


ELF_SHA256 = "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
SPANS = (
    ("authority_reset_and_decode", 0x1DF7C0, 0x1DF870),
    ("sensed_reset_and_decode", 0x1DF870, 0x1DF950),
    ("successful_record_dirty_mark", 0x1DF950, 0x1DF990),
    ("separate_buffer_resolvers", 0x1DE520, 0x1DE590),
    ("initialization_wrapper", 0x1DBCBC, 0x1DBCDC),
    ("schema_buffer_initializer", 0x2785E4, 0x278780),
    ("payload_presence_and_decoder", 0x1DB4D0, 0x1DB508),
    ("dirty_authority_dispatch", 0x1E0B48, 0x1E0BA4),
    ("single_bit_reader", 0xBEF1E4, 0xBEF240),
    ("byte_fill", 0x9A746C, 0x9A74E0),
)
CALLS = {
    0x1DF7DC: 0xBEF1E4,
    0x1DF800: 0x1DE520,
    0x1DF818: 0x1DBCBC,
    0x1DF850: 0x1DB34C,
    0x1DF88C: 0xBEF1E4,
    0x1DF8AC: 0xBEF1E4,
    0x1DF8D0: 0x1DE558,
    0x1DF8E8: 0x1DBCBC,
    0x1DF920: 0x1DB34C,
    0x1DBCC8: 0x2785E4,
    0x278678: 0x9A746C,
    0x2786E4: 0x9A746C,
    0x278774: 0x10ED4C,
    0x1DB4D4: 0xBEF1E4,
    0x1DB4FC: 0x277DEC,
    0x1E0B84: 0x1DE520,
    0x1E0B98: 0x27A304,
}


def sha256(data):
    return hashlib.sha256(data).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--objdump", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    raw = args.elf.read_bytes()
    assert sha256(raw) == ELF_SHA256
    sections = parse_sections(raw)

    def read(address, size):
        section = next(s for s in sections if s.addr <= address
                       and address + size <= s.addr + s.size)
        offset = section.offset + address - section.addr
        return raw[offset:offset + size]

    def word(address):
        return int.from_bytes(read(address, 4), "big")

    for address, target in CALLS.items():
        opcode = word(address)
        assert opcode >> 26 == 18 and opcode & 3 == 1
        displacement = opcode & 0x03FFFFFC
        if displacement & 0x02000000:
            displacement -= 0x04000000
        assert address + displacement == target, f"wrong call at {address:08x}"

    # Branch around initialization when this buffer's own reset bit is false.
    assert word(0x1DF80C) == 0x41820014
    assert word(0x1DF8DC) == 0x41820014
    assert word(0x1DF7C4) == 0x83BE000C  # authority schema
    assert word(0x1DF7CC) == 0x839E0008  # sensed schema
    assert word(0x1DF964) == 0x9ADE0042  # completed record becomes dirty

    args.output.mkdir(parents=True, exist_ok=True)
    spans = []
    for role, first, end in SPANS:
        data = read(first, end - first)
        disassembly = subprocess.run(
            [str(args.objdump), "-D", f"--start-address={first:#x}",
             f"--stop-address={end:#x}", str(args.elf)],
            check=True, capture_output=True, text=True,
        ).stdout
        destination = args.output / f"{role}.txt"
        destination.write_text(disassembly)
        spans.append({"role": role, "first": f"{first:08x}",
                      "end_exclusive": f"{end:08x}", "bytes": len(data),
                      "raw_hex": data.hex(), "sha256": sha256(data),
                      "disassembly": destination.name})

    client = ElfImageClient(args.elf, 0x10000)
    schemas = []
    for handle in (0x808022A5, 0x80802C30):
        _, root = client.schema_root_for_handle(handle)
        header = [client.read("read32", root + i) for i in (0, 4, 8)]
        assert header == [handle, 0x74, 0x74]
        data = read(root, 0x20)
        schemas.append({"handle": f"{handle:08x}", "root": f"{root:08x}",
                        "header_words": header, "raw_hex": data.hex(),
                        "sha256": sha256(data)})

    go_path = ROOT / "v2/internal/bap/player_sensor_state.go"
    result = {
        "status": "source-only; no runtime/visual promotion",
        "pristine_elf_sha256": ELF_SHA256,
        "spans": spans,
        "verified_direct_calls": {f"{k:08x}": f"{v:08x}" for k, v in CALLS.items()},
        "player_schemas": schemas,
        "go_source": {"path": str(go_path.relative_to(ROOT)),
                      "sha256": sha256(go_path.read_bytes())},
        "authority": {
            "reset_bit": "001df7d8..e0 reads one bit into r19",
            "buffer": "001de520 uses sensor+28 offset/+2c index",
            "initializer": "001df808..81c calls001dbcbc only when r19!=0",
            "decode": "001df834..850 then calls001db34c on the chosen buffer",
        },
        "sensed": {
            "outer_presence": "001df888..898 controls the entire observation block",
            "unknown_flag": "001df89c..8a4 reads the preceding separate Boolean",
            "reset_bit": "001df8a8..8b0 reads one bit into r19",
            "buffer": "001de558 uses sensor+34 offset/+38 index",
            "initializer": "001df8d8..8ec calls001dbcbc only when r19!=0",
            "decode": "001df904..920 then calls001db34c;32-bit sequence follows at001df934..940",
        },
        "initialization": "001dbcbc forwards schema handle and destination to002785e4. That routine resolves schema metadata, performs zero-byte fills at00278678/6e4, then conditionally invokes the metadata walk0010ed4c. Exact per-leaf default values are not reconstructed here.",
        "payload_presence": "001db4d4 reads a separate body-presence bit; false skips00277dec. Thus buffer reset is distinct from body presence and precedes body application.",
        "initial_admission_limit": "With reset false while sensor+15 initial-pending is set, each branch redirects decoding to stack scratch and clears its success flag. This existing admission behavior is retained, not removed from the model.",
        "dispatch": "After both applicable branches succeed,001df964 marks sensor+42.001e0b48..b98 later dispatches authority via0027a304 using the independently resolved authority buffer. No claim that reset directly invokes avatar teardown/reload.",
        "limits": [
            "No new client run, native memory observation, field write or visible effect.",
            "The common parser is shared across sensor schemas; the current Go fields supply the exact independent player-envelope bits, not fields inside the native full-state schema.",
            "Complete payloads can overwrite initialization results; comparing complete copies does not independently prove or disprove the reset role.",
            "Source does not prove absence of downstream effects from changed decoded state, nor exact per-leaf initialized defaults.",
            "Historical avatar/load hypothesis remains unsupported; previous N/not-run evidence and frozen identities are held.",
        ],
    }
    destination = args.output / "source055.json"
    destination.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"output": str(destination), "sha256": sha256(destination.read_bytes()),
                      "spans": len(spans), "direct_calls": len(CALLS), "runtime": False}))


if __name__ == "__main__":
    main()
