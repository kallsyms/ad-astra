"""Bridge the bounded read-only query to exact canonical native storage code."""
import importlib.util
import json
from pathlib import Path
import struct

HERE = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location("container077", HERE / "investigate077.py")
source = importlib.util.module_from_spec(spec)
spec.loader.exec_module(source)


def main():
    canonical, original = source.ELF.read_bytes(), source.ORIGINAL.read_bytes()
    ranges = [
        ("complete generic schema traversal", 0xe30738, 0xe30f60),
        ("type38 decoder", 0xe45744, 0xe45834),
        ("type38 selector/payload initializer", 0x28a2a4, 0x28a2d4),
        ("type38 dispatch table slot", 0x1898810, 0x1898814),
        ("type38 OPD+TOC", 0x1851818, 0x1851820),
        ("single-bit reader fast path", 0xbef1e4, 0xbef240),
    ]
    spans = []
    for role, start, end in ranges:
        raw, offset = source.elf_span(canonical, start, end - start)
        prior, original_offset = source.elf_span(original, start, end - start)
        assert raw == prior
        spans.append({"role": role, "first": f"{start:08x}", "end_exclusive": f"{end:08x}",
                      "file_offset": offset, "original_file_offset": original_offset,
                      "raw_hex": raw.hex(), "sha256": source.digest(raw)})

    def word(address):
        return struct.unpack(">I", source.elf_span(canonical, address, 4)[0])[0]

    def target(address):
        value = word(address)
        opcode = value >> 26
        assert opcode in [16, 18]
        mask = 0x03fffffc if opcode == 18 else 0xfffc
        displacement = value & mask
        bits = 26 if opcode == 18 else 16
        if displacement & (1 << (bits - 1)):
            displacement -= 1 << bits
        return (displacement if value & 2 else address + displacement) & 0xffffffff

    branches = {0xe30784: 0xe30790, 0xe3078c: 0x99e380, 0xe30858: 0xe30eb0,
                0xe30bc4: 0xbef1e4, 0xe30cc4: 0xe30e5c, 0xe30ea8: 0xe30bb0,
                0xe457b0: 0x28a2a4}
    for address, expected in branches.items():
        assert target(address) == expected
    assert word(0x1898778 + 38 * 4) == 0x1851818
    assert (word(0x1851818), word(0x185181c)) == (0xe45744, 0x1891798)
    query = json.loads((source.REPO / ".d1/runlogs/command077/query078.json").read_text())
    assert query[0]["executable_sha256"] == source.digest(original)
    selected = [row for row in query if row.get("requested") in ["00e30738", "00e45744", "0028a2a4"]]
    assert len(selected) == 3 and all(row["status"] == "complete" for row in selected)
    proof = {
        "id": "actor-native-command-storage078", "source_only": True,
        "canonical_elf_sha256": source.digest(canonical),
        "analyzed_original_elf_sha256": source.digest(original),
        "patch_manifest": "progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json",
        "query_policy": "Existing v124 EBOOT.elf project; Ghidra12.0.4 readOnly/noanalysis/maxCPU2, four existing functions requested, no import/save. Query exited0 and was discarded. Only three qualified functions are used; reset2785e4 truncated at an ABI helper and supplies no new constructor proof.",
        "query_header": query[0], "qualified_decompilations": selected,
        "spans": spans,
        "verified_branch_targets": {f"{address:08x}": f"{expected:08x}" for address, expected in branches.items()},
        "dispatch": {"native_type": 38, "table": "01898778", "entry": "01898810",
                     "opd": "01851818", "code": "00e45744", "toc": "01891798"},
        "findings": [
            "00e30760..8c compares supplied source and destination; different buffers invoke0099e380 with the native schema byte length. The traversal starts from supplied storage rather than zeroing its destination.",
            "Counted descent00e30e04..2c reads active count from the decoded parent field for aux selector1.80804370 has that exact selector/offset and delegates to80804242. The iterator visits only indices below that active count.",
            "For optional array entries,00e30bc4 obtains presence through00bef1e4. A zero at00e30cc4 branches to00e30e5c, skipping payload decoder dispatch00e30cc8..d28. Intervening writes update presence bookkeeping, not command-slot payload.00e30e6c advances the index/strides and00e30e9c..a8 stops at count; no tail clearing is invoked.",
            "Present type38 dispatches through01898778[38]→OPD01851818→00e45744. Its call00e457b0→0028a2a4 sets key selector+0/value selector+4, clears counter+8 and payload+10..3f before selected schemas decode. A selected empty command reinitializes that slot; absence skips this operation.",
            "Revision/start-cursor/advance is a separate later consumer stage. Retaining storage does not imply replay, undo, terminal completion or cancellation of earlier command effects.",
        ],
        "limits": [
            "Static native decoder/storage semantics only; no new client execution, command-class result or visual grade.",
            "Fresh/reset objects can begin from constructor defaults; old storage surviving reset and never-published default selectors are not qualified here.",
            "The server merger and reset/regrowth projection are separate implementations mirroring supplied prior storage. Their existing behavioral tests were inspected, not newly executed.",
        ],
        "prior_native_account": source.pin(source.REPO / "captures/rpcs3/analysis/20260927-offline-encounter-audit/native-command-retention.md"),
        "reproduction": source.pin(Path(__file__)),
    }
    proof_path = HERE / "native-storage078.json"
    proof_path.write_text(json.dumps(proof, indent=2) + "\n")
    proposal = json.loads((HERE / "proposal077.json").read_text())
    row = proposal["fields"][1]["original_owner_row"]
    amendment = {
        "id": "command-containers077-native-storage-amendment078",
        "status": "source-only amendment; no owner/code/status edits",
        "prior_proposal": source.pin(HERE / "proposal077.json"),
        "native_proof": source.pin(proof_path),
        "supersedes_only": "Earlier077 native_storage_limit made established native omission/empty/inactive-tail storage behavior appear unqualified. Fresh exact decoder/dispatch proof now qualifies this static storage role. All runtime/visual and class/order/cancellation/reset exclusions remain.",
        "requested_rows": [5, 20], "proposed_classification": "supporting-command-container",
        "row20_original_claim": row["claimed_meaning"],
        "row20_proposed_claim": "Native counted command storage: on a non-reset apply, omitted slots preserve supplied prior values and unvisited inactive capacity. A present type38 selection reinitializes its selected payload. Current server retention mirrors those storage rules and republishes retained slots when growth activates them; reset defaults and command-execution effects are separate.",
        "row20_native_source_role": "Counted maximum32 optional type38 command slots, with source-qualified absence/present payload and inactive-capacity storage semantics; active ordered execution remains revision/cursor-gated.",
        "row20_server_source_role": "retainOptionalEntries keeps a separate inactive tail and clones storage; publishActivatedEntries emits newly active retained values so reset clients converge without sending inactive slots. This is a server snapshot policy, not native gameplay execution evidence.",
        "current_comment_assessment": "The native00e30738 comment in guardian_command_state.go is supported by the new exact proof; no factual code/comment correction is required. Owner metadata should distinguish the native decoder behavior from server merger/reset projection as above. Executable source and current comments stay unchanged.",
        "limits": [
            "NativeN/full prior rows/history/IDs held; source role/classification plus exact row20 claim precision only.",
            "Actual091/root-actor-starting-cursor091-19 still excludes Commands/Entries/Revision and other classes; no dynamic grade transfers.",
            "No new live sparse sequence, all-class order/termination/cancel/undo, constructor/default/rearm or rendered consequence result.",
        ],
        "new_runtime": False, "new_tests": False, "Go_slot": False, "production_changes": False,
    }
    path = HERE / "amendment078.json"
    path.write_text(json.dumps(amendment, indent=2) + "\n")
    print(json.dumps({"amendment": source.pin(path), "proof": source.pin(proof_path)}))


if __name__ == "__main__":
    main()
