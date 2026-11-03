"""Seal a bounded container/source review; never runs a client or server."""
import dataclasses
import hashlib
import json
from pathlib import Path
import struct
import sys

REPO = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / "tools"))
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient

BASE = REPO / "progress_logs/2026-10-26-visual-semantics"
OUT = Path(__file__).resolve().parent
ELF = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
ORIGINAL = REPO / ".d1/ps3-dump-update/NPUB31202/USRDIR/EBOOT.elf"


def digest(data):
    return hashlib.sha256(data).hexdigest()


def pin(path):
    path = Path(path).resolve()
    data = path.read_bytes()
    return {"path": str(path.relative_to(REPO)), "bytes": len(data), "sha256": digest(data)}


def elf_span(data, address, size):
    assert data[:6] == b"\x7fELF\x02\x02"
    offset = struct.unpack_from(">Q", data, 32)[0]
    stride, count = struct.unpack_from(">HH", data, 54)
    for index in range(count):
        kind, _, file_offset, virtual, _, file_size, _, _ = struct.unpack_from(
            ">IIQQQQQQ", data, offset + stride * index
        )
        if kind == 1 and virtual <= address and address + size <= virtual + file_size:
            start = file_offset + address - virtual
            return data[start:start + size], start
    raise ValueError(f"not file-backed: {address:08x}+{size:x}")


def excerpt(path, start, end):
    path = REPO / path
    text = path.read_text()
    first = text.index(start)
    end_at = text.index(end, first) + len(end)
    last = text.find("\n", end_at)
    last = len(text) if last < 0 else last
    value = text[first:last]
    first_line = text[:first].count("\n") + 1
    last_line = text[:last].count("\n") + 1
    assert "\n".join(text.splitlines()[first_line - 1:last_line]) == value
    return {**pin(path), "first_line": first_line, "last_line": last_line,
            "text": value, "text_sha256": digest(value.encode())}


def main():
    canonical, original = ELF.read_bytes(), ORIGINAL.read_bytes()
    assert digest(canonical) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    assert digest(original) == "e7f100b38bbaf6c23f71b390fdb103d31b427187c38dcfbd47e09c94c4a44206"
    plan_path = BASE / "actors/starting-cursor001/source-plan003.json"
    plan = json.loads(plan_path.read_text())
    spans = []
    for prior in plan["source_contract"]["spans"]:
        start, end = int(prior["start_va"], 16), int(prior["end_va_exclusive"], 16)
        data, offset = elf_span(canonical, start, end - start)
        original_data, original_offset = elf_span(original, start, end - start)
        assert data.hex() == prior["hex"] and digest(data) == prior["sha256"]
        assert data == original_data
        spans.append({**prior, "file_offset": offset, "original_file_offset": original_offset})
    client = ElfImageClient(ELF, 0x10000)
    reader = NativeSchemaReader(client)
    schemas = []
    for handle, length in [(0x80800868, 0x160), (0x80800512, 0x98),
                           (0x80804370, 0x70), (0x80804242, 0x48)]:
        _, address = client.schema_root_for_handle(handle)
        data, offset = elf_span(canonical, address, length)
        original_data, original_offset = elf_span(original, address, length)
        assert data == original_data
        fields, _ = reader.layout(handle)
        schemas.append({"schema": f"{handle:08x}", "root_va": f"{address:08x}",
                        "fields": [dataclasses.asdict(field) for field in fields],
                        "raw_hex": data.hex(), "sha256": digest(data),
                        "file_offset": offset, "original_file_offset": original_offset})
    assert schemas[0]["fields"][6]["nested_handle"] == 0x80800512
    assert schemas[1]["fields"][2]["nested_handle"] == 0x80804370
    assert schemas[2]["fields"][1]["nested_handle"] == 0x80804242
    assert schemas[2]["fields"][1]["aux0"] == 0x01000000
    assert schemas[3]["fields"][0]["type_id"] == 38
    assert schemas[3]["fields"][0]["has_presence"] is True
    native = {"canonical_elf_sha256": digest(canonical), "original_elf_sha256": digest(original),
              "patch_manifest": "progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json",
              "retained_source_plan": pin(plan_path), "retained_spans_reverified": spans,
              "schema_descriptors": schemas,
              "boundary": "Descriptor inspection and byte bridging only. Generic NativeSchemaReader does not decode type38 bodies; no full record or runtime replay is claimed here."}
    native_path = OUT / "native077.json"
    native_path.write_text(json.dumps(native, indent=2) + "\n")
    source_spans = [
        excerpt("v2/internal/bap/actor_sensor_state.go", "\tEnabled    bool", "\tPassengers *ActorPassengerState"),
        excerpt("v2/internal/bap/actor_sensor_state.go", "// ActorCommandChanges is", "\tinactiveEntries []*ActorCommand\n}"),
        excerpt("v2/internal/bap/actor_sensor_state.go", "\tw.WriteBit(s.Commands != nil)", "\tw.WriteBit(s.Passengers != nil)"),
        excerpt("v2/internal/bap/guardian_command_state.go", "\t\tif next.Commands != nil {", "\t\tif next.Passengers != nil {"),
        excerpt("v2/internal/bap/guardian_command_state.go", "\t\tif next.Commands == nil {", "\t\tif next.Passengers == nil {"),
        excerpt("v2/internal/bap/guardian_command_state.go", "// Native schema traversal (00e30738)", "\treturn result\n}"),
    ]
    inventory = json.loads((BASE / "actors/inventory.json").read_text())
    rows = []
    for index in [5, 20]:
        row = inventory["fields"][index]
        assert row["native_visual_status"] == "not_run_current_task"
        rows.append({"row": index, "case_id": "actors::" + row["id"], "source_id": row["ast_id"],
                     "proposed_classification": "supporting-command-container",
                     "nativeN_held": True, "original_owner_row": row})
    rows[0]["source_role"] = "Optional80800512 actor-command child at authority+B0: contains its own Revision, StartingCursor and ordered active Entries. A nil child is omitted; ordinary retained projection preserves the prior command child. It is not another allocation-generation or route-update field."
    rows[1]["source_role"] = "Counted capacity32 vector of optional native type38 key/value command slots. The six-bit active count is separate from32 backing slots; a present slot uses ActorCommand.write, while nil emits an absent slot. Existing native loader/advance bounds consume the supplied starting position and active count in order."
    proposal = {"id": "actor-command-containers077", "status": "source-only proposal; owner/statuses unchanged",
                "fields": rows, "source_excerpts": source_spans, "native_evidence": pin(native_path),
                "current_retention_policy": "Current server code retains omitted active and inactive slots separately, treats present empty commands as replacements, and republishes newly reactivated retained slots after growth so reset/continuous snapshots converge. Inspection of that implementation is not a new live test of all native shrink/grow/omission cases.",
                "meaningful_program_boundary": "This is an ordered executable command program, not semantically inert padding. Different command keys/values, revision/cursor changes, ordering, completion, sparse retention and lifecycle can change behavior. Source container classification neither closes those leaves nor excuses an identified independent sensitive program-policy claim.",
                "retained_recipient_context": [pin(BASE / "actors/starting-cursor001/actual-proof091.json"),
                                                pin(BASE / "identity/starting-cursor-actual-review096.json")],
                "no_grade_transfer": "Actual091/root-actor-starting-cursor091-19 qualifies only cursor0 versus count1 on one Toggle receiver; its explicit Commands-parent/Entries/Revision/class exclusions remain intact. No O/C, full program equivalence, every command-class semantics, cancellation/undo/stop, native shrink/grow result or visible AI/route claim transfers here.",
                "native_storage_limit": "The counted/present-slot descriptor and active iterator are source-qualified. This batch re-verifies existing native ranges; it does not newly trace every generic decoder write/store branch or independently execute optional-slot preservation in the native client. That exact live storage consequence remains bounded by prior evidence and separate if a sensitive claim is proposed.",
                "requested_integration": "Exact5/20 source-role/classification metadata only if accepted; preserve all nativeN, original claims, full prior rows/history/IDs/siblings. No new case, runtime, source edit or trial count.",
                "new_runtime": False, "new_Go_job": False, "new_behavior_tests": False}
    path = OUT / "proposal077.json"
    path.write_text(json.dumps(proposal, indent=2) + "\n")
    print(json.dumps(pin(path)))


if __name__ == "__main__":
    main()
