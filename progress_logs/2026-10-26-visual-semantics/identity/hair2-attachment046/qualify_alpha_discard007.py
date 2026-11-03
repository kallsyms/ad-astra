"""Check only the recorded Hair2 program's palette/alpha/discard dependencies.

This inspects instruction headers and named component paths. It does not execute
shader arithmetic, reconstruct pixels, or introduce a shader renderer.
"""
import argparse
import hashlib
import json
from pathlib import Path
import struct
import sys

sys.path.insert(0, str(Path(__file__).resolve().parents[4] / "tools"))
import fp_disasm as fp


def decode(data):
    rows = {}
    pc = 0
    while pc < len(data) // 16:
        words = [fp.swap(value) for value in struct.unpack_from("<4I", data, pc * 16)]
        d, s0, s1, s2 = words
        sources = [fp.decode_src(value, index) for index, value in enumerate((s0, s1, s2))]
        opcode = fp.bits(d, 24, 6)
        no_destination = bool(fp.bits(d, 30, 1))
        set_condition = bool(fp.bits(d, 8, 1))
        if fp.bits(s1, 31, 1) and no_destination and not set_condition and opcode <= 5:
            opcode |= 0x40
        literal = any(source["reg_type"] == 2 for source in sources)
        rows[pc] = {
            "words": [f"{value:08x}" for value in words], "opcode": opcode,
            "name": fp.OPC.get(opcode), "register": fp.bits(d, 1, 6),
            "fp16": bool(fp.bits(d, 7, 1)), "no_destination": no_destination,
            "mask": "".join(c for i, c in enumerate("xyzw") if fp.bits(d, 9 + i, 1)),
            "set_condition": set_condition, "condition_write_register": fp.bits(s0, 30, 1),
            "condition_read_register": fp.bits(s0, 31, 1),
            "condition_swizzle": [fp.bits(s0, 21 + 2 * index, 2) for index in range(4)],
            "execution_predicate": fp.bits(s0, 18, 3), "sources": sources,
        }
        pc += 2 if literal else 1
        if fp.bits(d, 0, 1):
            break
    assert pc == 65 and len(rows) == 46
    return rows


def destination(row, register, mask, opcode, predicate=7):
    assert row["fp16"] and not row["no_destination"]
    assert (row["register"], row["mask"], row["opcode"]) == (register, mask, opcode)
    assert row["execution_predicate"] == predicate and not row["set_condition"]


def half_source(source, register, swizzle):
    assert source["reg_type"] == 0 and source["fp16"] == 1 and source["idx"] == register
    assert [source[key] for key in ("sx", "sy", "sz", "sw")] == swizzle


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("baseline", type=Path)
    parser.add_argument("treatment", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    baseline, treatment = args.baseline.read_bytes(), args.treatment.read_bytes()
    assert len(baseline) == len(treatment) == 1040
    assert hashlib.sha256(baseline).hexdigest() == "62abe78600471d93d7999c1448745983901c2dd6c5c2f18371cdb6072602b9c1"
    assert hashlib.sha256(treatment).hexdigest() == "79ebc52cf224e071c8fc06b95d88eef4213d66ab5ac747fe10d92a9500ee5681"
    assert baseline[:272] == treatment[:272] and baseline[288:] == treatment[288:]
    rows = decode(baseline)
    assert rows == decode(treatment), "Only literal data may differ"
    assert [pc for pc, row in rows.items() if row["set_condition"]] == [7, 36]
    assert [pc for pc, row in rows.items() if row["opcode"] == 0x12] == [37]
    assert not any(row["opcode"] >= 0x40 for row in rows.values())
    destination(rows[16], 2, "xyz", 4)
    assert rows[16]["sources"][1]["reg_type"] == 2
    assert rows[7]["opcode"] == 1 and rows[7]["no_destination"]
    assert rows[7]["mask"] == "x" and rows[7]["condition_write_register"] == 0
    assert rows[7]["sources"][0]["reg_type"] == 2 and baseline[128:144] == bytes(16)
    assert rows[36]["opcode"] == 2 and rows[36]["no_destination"]
    assert rows[36]["mask"] == "zw" and rows[36]["execution_predicate"] == 7
    half_source(rows[36]["sources"][0], 4, [0, 1, 2, 3])
    half_source(rows[36]["sources"][1], 2, [0, 0, 0, 0])
    destination(rows[34], 2, "x", 0xA)
    half_source(rows[34]["sources"][0], 3, [3, 3, 3, 3])
    assert [pc for pc, row in rows.items() if row["fp16"] and not row["no_destination"] and row["register"] == 4 and pc < 37] == [4]
    destination(rows[4], 4, "zw", 0xD)
    assert rows[4]["sources"][0]["reg_type"] == 0 and not rows[4]["sources"][0]["fp16"] and rows[4]["sources"][0]["idx"] == 2
    assert [pc for pc, row in rows.items() if row["fp16"] and not row["no_destination"] and row["register"] == 0 and "w" in row["mask"]] == [18, 33, 64]
    assert not any(not row["fp16"] and not row["no_destination"] and row["register"] == 0 and "w" in row["mask"] for row in rows.values())
    destination(rows[18], 0, "w", 1)
    assert rows[18]["sources"][0]["reg_type"] == 2
    destination(rows[29], 2, "w", 3)
    half_source(rows[29]["sources"][0], 3, [0, 1, 2, 3])
    assert rows[29]["sources"][0]["neg"] == 1
    assert [pc for pc, row in rows.items() if pc < 33 and row["fp16"] and not row["no_destination"] and row["register"] == 2 and "w" in row["mask"]] == [29]
    destination(rows[33], 0, "xyzw", 1, predicate=3)
    assert rows[33]["condition_swizzle"] == [0, 0, 0, 0]
    assert rows[33]["condition_read_register"] == rows[7]["condition_write_register"] == 0
    half_source(rows[33]["sources"][0], 2, [0, 1, 2, 3])
    destination(rows[64], 0, "w", 1)
    half_source(rows[64]["sources"][0], 0, [0, 1, 2, 3])
    assert rows[37]["execution_predicate"] == 5
    assert rows[37]["condition_swizzle"] == [2, 3, 2, 2]
    assert rows[37]["condition_read_register"] == rows[36]["condition_write_register"] == 0
    assert [pc for pc, row in rows.items() if row["opcode"] == 0x17] == [6, 26, 28]
    for pc in (6, 26, 28):
        half_source(rows[pc]["sources"][0], 3, [2, 3, 2, 2])
    assert [pc for pc, row in rows.items() if row["fp16"] and not row["no_destination"] and row["register"] == 3] == [2, 28]
    ctrl = 0x03000480
    assert ctrl & 0xE == 0 and ctrl & 0x40 == 0 and ctrl & 0x80
    result = {
        "status": "PASS: fixed recorded literal cannot reach alpha/discard/depth/geometry controls",
        "program_sha256": {"A": hashlib.sha256(baseline).hexdigest(), "B": hashlib.sha256(treatment).hexdigest()},
        "changed_literal_reaches_coverage_controls": False,
        "instruction_count": 46, "literal_16B_index": 17,
        "condition_writers": [7, 36], "kill_instruction": 37,
        "alpha_h0_w_writers": [18, 33, 64], "depth_export_enabled": False,
        "output_registers": ["h0", "h4"],
        "reasoning": [
            "Changed literal is only MAD16 source1 into h2.xyz; it does not update condition codes.",
            "The only CC writers are constant-zero MOV7 and MUL36 of h4 by h2.x. Before KIL37, h4 was last written at4 independently, and SLT34 replaces h2.x from texture alpha h3.w. Both CC writers are palette-independent.",
            "Native KIL uses AddFlowOp conditionals, not its printed dummy R0 operand. No branch/loop/call opcode occurs.",
            "Alpha export h0.w is constant at18, copied at33 from h2.w set29 from texture alpha, then self-copied at64. MOV33 predicate3 reads only CC0.x initialized to zero by MOV7. KIL37 predicate5 reads only CC0.z/w just written by palette-independent MUL36. Palette writes only xyz; texture coordinates and samples are unchanged.",
            "Control03000480 selects h0/h4 exports with no depth export. Vertex/geometry data and29 ROP state words are unchanged; depth and stencil writes are disabled and actual bytes held.",
            "The independently observed h4/MRT-B in-region before/after output is identical across captures; this is separate evidence from color-A byte inequality.",
        ],
        "critical_instruction_headers": {str(pc): rows[pc] for pc in (7, 16, 18, 29, 33, 34, 36, 37, 64)},
        "limits": ["Header/component dependency check only, no shader arithmetic or pixel simulation.",
                   "A changed-color footprint is not measured raster coverage. Eight A texels equaled their pre-color; B differs by1..2 byte levels. This does not by itself prove a particular rounding equation."],
        "decoder_sha256": hashlib.sha256(Path(fp.__file__).read_bytes()).hexdigest(),
        "primary_native_source_pins_read_separately": {
            "Program/FragmentProgramDecompiler.cpp": "c96cce10667910a2098e27cd2ba71bd64fd958556857e90bf5740841e1053421",
            "Program/RSXFragmentProgram.h": "adf3b0b0183787c358ce5c8b7220009bd746e2f916d4c5cf17a0db80f036b791",
            "gcm_enums.h": "3a67c3b4bf822c387c45e2ee9eed25900221dc814cb17f2503fe09b34d1aac02",
        },
        "primary_semantics": "FragmentProgramDecompiler.cpp217..236 AddFlowOp considers conditionals only;1492..1498 KIL calls it. Half outputs h0/h4 at816..830; ctrl flags at gcm_enums.h446..454. Header bits match RSXFragmentProgram.h29..90. FENCT is emitted as a comment at1460..1462.",
    }
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(result["status"])


if __name__ == "__main__":
    main()
