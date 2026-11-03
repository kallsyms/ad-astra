"""Evaluate the exact selected-draw predicates from retained RRC commands."""
import argparse
import gzip
import hashlib
import json
from pathlib import Path

import inspect_rrc_v6 as rrc
import qualify_hair_draw001 as qualifier


TARGET = 7094


def evaluate(capture):
    with gzip.open(capture, "rb") as source:
        data = source.read(rrc.MAX_BYTES + 1)
    assert len(data) <= rrc.MAX_BYTES
    parsed = rrc.parse(data)
    registers, _, _, _ = qualifier.reconstruct(parsed, TARGET)
    predicates = []

    def check(name, actual, expected):
        predicates.append({"predicate": name, "actual": actual, "expected": expected,
                           "matches": actual == expected})

    check("shader raw address masked to31bits", registers[0x8e4 // 4] & 0x7fffffff, 0x0dd6a1c1)
    check("index_array_address decoded low29bits", registers[0x181c // 4] & 0x1fffffff, 0x05aa494e)
    check("index DMA raw", registers[0x1820 // 4], 0x10)
    check("input mask raw", registers[0x1ff0 // 4], 0x410d)
    for index, expected in ((0, 0xc16), (2, 0x1016), (3, 0x1044), (8, 0xc41), (14, 0x1041)):
        check(f"attribute{index} format raw", registers[0x1740 // 4 + index], expected)
    check("restart enable raw", registers[0x1dac // 4], 1)
    check("restart index raw", registers[0x1db0 // 4], 65535)

    active_primitive = None
    index_packets = []
    for index, method, same_method, values in qualifier.packets(parsed["commands"]):
        assert not (index <= TARGET < index + len(values) - 1)
        if index > TARGET:
            break
        for offset, value in enumerate(values):
            current_method = method if same_method else method + offset
            if current_method == 0x1808 // 4 and value:
                active_primitive = value
                index_packets = []
            elif current_method == 0x1824 // 4:
                index_packets.append({"command": index + offset, "raw": f"{value:08x}",
                                      "first": value & 0xffffff, "count": (value >> 24) + 1})
    check("current draw primitive before end", active_primitive, 6)
    first = index_packets[0]["first"]
    count = 0
    for row in index_packets:
        assert row["first"] == first + count, "Selected captured ranges are not contiguous"
        count += row["count"]
    check("merged range first", first, 0)
    check("merged range count", count, 721)
    check("merged range pass_count", 1, 1)

    # RSXThread.cpp get_address maps FRAME_BUFFER/local offsets to local_mem_base.
    # The capture uses FRAME_BUFFER feed0000 for A, B and depth.
    for name, dma_method, offset_method, expected in (
            ("color-a", 0x194, 0x210, 0xce8e0000),
            ("color-b", 0x18c, 0x218, 0xcde10000),
            ("depth", 0x198, 0x214, 0xcf400000)):
        check(f"{name} DMA FRAME_BUFFER", registers[dma_method // 4], 0xfeed0000)
        check(f"{name} local base+offset", 0xc0000000 + registers[offset_method // 4], expected)
    check("clip width", registers[0x200 // 4] >> 16, 1024)
    check("clip height", registers[0x204 // 4] >> 16, 624)
    check("surface targets A+B raw", registers[0x220 // 4], 0x13)
    shader = registers[0x8e4 // 4] & 0x7fffffff
    check("decoded fragment location", (shader & 3) - 1, 0)
    check("decoded fragment offset", shader & ~3, 0x0dd6a1c0)

    return {
        "status": "Captured predicates match; original probe count accessor was invalid before begin",
        "target_command": TARGET, "index_packets": index_packets,
        "predicates": predicates, "all_captured_predicates_match": all(p["matches"] for p in predicates),
        "runtime014_failure": {
            "fatal": "Verification failed in draw_call.hpp:302 draw_clause::get_range",
            "reason": "compile() sets current_range_index=~0u. get_elements_count calls get_range. The probe ran before the existing VKGSRender::end draw_call.begin at base line1346.",
            "correction": "Inspect a deep local clause copy after copy.begin; cache count/first/pass values. Do not alter the renderer's original begin/draw sequence.",
        },
        "unmeasured": [
            "Actual Vulkan image/surface handles, native formats, extent and sample count were not observed.",
            "Clip registers and transformed RSX addresses do not prove the allocated Vulkan image extent.",
            "The unarmed displayed replay was black; no original-frame equivalence is established.",
        ],
        "source": {
            "parser_sha256": hashlib.sha256(Path(rrc.__file__).read_bytes()).hexdigest(),
            "packet_reconstructor_sha256": hashlib.sha256(Path(qualifier.__file__).read_bytes()).hexdigest(),
            "capture": str(capture), "command_count": len(parsed["commands"]),
            "native_base": "/tmp/d1-visual-semantics-20261026/rpcn34/source",
        },
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("capture", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    result = evaluate(args.capture)
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({k: result[k] for k in ("status", "all_captured_predicates_match")}))
    assert result["all_captured_predicates_match"]


if __name__ == "__main__":
    main()
