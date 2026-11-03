"""Join the exact unused Steppes terminal to its Reference consumer."""
from pathlib import Path
import hashlib
import json
import struct
import sys

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[3]
sys.path.insert(0, str(REPO / "tools"))
import package_component_graph as component


def pin(path):
    raw = path.read_bytes()
    return dict(path=str(path.relative_to(REPO)), bytes=len(raw), sha256=hashlib.sha256(raw).hexdigest())


def main():
    elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    raw = elf.read_bytes()
    assert hashlib.sha256(raw).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    phoff = struct.unpack_from(">Q", raw, 32)[0]
    size, count = struct.unpack_from(">HH", raw, 54)
    headers = [struct.unpack_from(">IIQQQQQQ", raw, phoff + i * size) for i in range(count)]

    def span(start, end, role):
        selected = [(i, h) for i, h in enumerate(headers)
                    if h[0] == 1 and h[1] & 1 and h[3] <= start < end <= h[3] + h[5]]
        assert len(selected) == 1
        index, header = selected[0]
        offset = header[2] + start - header[3]
        data = raw[offset:offset + end - start]
        return dict(start=f"{start:08x}", end_exclusive=f"{end:08x}", role=role,
                    PT_LOAD=index, file_offset=offset, p_offset=header[2], p_vaddr=header[3],
                    sha256=hashlib.sha256(data).hexdigest(), raw_hex=data.hex())

    tag = REPO / ".d1/patrol-reference270/raw-components275/80aa9f2d_ref-80800861_type-10_subtype-00.bin"
    definition = tag.read_bytes()
    layout = component.layout(definition)
    assert layout["runtime"] == dict(offset=80, schema="808028db")
    assert layout["definition"] == dict(offset=564, schema="8080298a")
    assert definition[564 + 0x8D] == 0
    entity = REPO / ".d1/patrol-reference270/80aa9f29_ref-80800734_type-10_subtype-00.bin"
    exports = component.entity_interface_exports(entity.read_bytes(), 0xFFF7ADEC)
    assert len(exports) == 5
    selected = [row for row in exports if row["component_resource"] == "80aa9f2d"
                and row["native_class_reference"] == "808028db"]
    assert len(selected) == 1 and selected[0]["export_index"] == 113
    catalog_path = REPO / "v2/internal/bap/content/patrol_sensor_catalog.json"
    catalog = json.loads(catalog_path.read_text())
    scene, = [scene for scene in catalog["scenario"]["scenes"]
              if scene["map_bubble"] == 7 and scene["state_hash"] == "f52cca69"]
    terminal, = [row for row in scene["sensors"]
                 if (row["key"], row["variant"], row["index"]) == ("639c0b08", 4, 1)]
    filter_row, = [row for row in scene["sensors"]
                   if (row["key"], row["variant"], row["index"]) == ("0ec11855", 33, 183)]
    assert terminal["auth_schema"] == "808007d9" and filter_row["auth_schema"] == "80800750"
    result = dict(
        id="patrol-reference277-installed-consumer", status="source-only; field97 native remainsN",
        case="actors::go.bap.PatrolTerminalArgument.Reference", source_id="sym_115e42c85de8d307413ce8e0",
        native_schema="80802ba1", canonical_ELF_sha256=hashlib.sha256(raw).hexdigest(),
        spans=[span(0x5763D8, 0x5764F0, "Actual80802ba1 argument lookup and reference copy to receiver+38/+3c/+3e; Available separate."),
               span(0x577408, 0x577778, "Definition+8d branch; Reference validity,2106c0 resolution,2161c4 activating-player membership; false returns ineligible."),
               span(0x575A88, 0x575B30, "Constructor initializes receiver+38 to canonicalNULL.")],
        argument_identity=dict(schema="80802ba1", GUID="078a2a89", GUID_map_entry="01379e18",
                               type_cell="01bd3d28", static_global_pointer="018f1e20",
                               BSS_limit="No ELF-initialized value fabricated for BSS; actual applier loads the type cell."),
        consumer="Normal definition+8d==0 path bypasses external Reference for canonicalNULL. A valid reference resolves through2106c0, then2161c4 tests the activating player. False returns interaction-ineligible. This is an external eligibility-filter reference, not an F32 objective or player-action receipt.",
        installed_terminal=dict(Current=56, map_bubble=7, state_hash="f52cca69", controller=terminal,
                                template=pin(entity), component=pin(tag), component_layout=layout,
                                definition_plus8d=0, interface_exports=exports, selected_component_export=selected[0],
                                interface_limit="GUIDfff7adec exports FIVE components; selecting its first row would choose808028ef/80aabda1, not this receiver."),
        extractor=dict(host="a3950x", executable="/home/nickgregory/d1-destination-core-20260926/tool/target/debug/examples/tag_meta",
                       sha256="7fc9d9a50d05b14e059c27b0416987647ceb8babd2ad8e740016134e0e52d6a5",
                       view="/tmp/d1-power-origin001/registered-view001", output="/tmp/d1-patrol-reference270/raw-template274 and raw-components275",
                       scope="Only exact entity template and its13 declared components; immutable reads/own output, no runtime/control/profile changes."),
        actual_hardware_fixture=dict(script="actors/patrol-reference270/scan_hardware273.py", result="actors/patrol-reference270/hardware273.json",
                                     scope="5603wholeS05 framings,16selectedPatrol arguments, allReferenceNULL. Zero extent errors after actual sensed-wrapper correction; no nonnull result."),
        legal_same_scene_filter=filter_row,
        next_contrast=dict(A="ReferenceNULL/Availabletrue; fresh actualGetMission visible.",
                           B="OnlyPatrol.Reference→0ec11855:33:183; first require fulltypedF33/current/handle/cache qualification and actualcount0. Refuse beforemutation otherwise.",
                           A2="RestorecapturedNULL withAvailable/basefilter/devicefields held.",
                           expected_visible="GetMission withdrawn/restored; Available marker/distance held. NoSquare acceptance or mission/token/progression change.",
                           route="tools/input_examples/routes/cosmodrome_steppes_patrol_terminal.json; fresh ownedphysics/view/focus required.",
                           publication="ExistingPatrolAvailable private typedObject normalprojector/writer path; once-only receipts, fullactualS05 required. No runtimelease."),
        limits=["No newO/C, universal matching/special+8d/allterminal/enum claim.",
                "F33 candidate is installed/same-map legal; actual empty cache is a future required positive fixture, not inferred from inactive quest.",
                "Available result004 is distinct: marker/distance changed whileGetMission stayed visible. No automatic filter grade transfer.",
                "Raw tags remain ignored/private; exact immutable extraction pointers and hashes permit reproduction."],
        pins=[pin(HERE / "scan_hardware273.py"), pin(HERE / "hardware273.json"), pin(catalog_path),
              pin(REPO / "v2/internal/bap/sensor_object_initialization.go"), pin(HERE.parent / "patrol-available-result004.json")])
    output = HERE / "source277.json"
    output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(status="PASS", spans=3, components_for_interface=len(exports),
                          selected_component="80aa9f2d", definition_plus8d=0,
                          output_sha256=hashlib.sha256(output.read_bytes()).hexdigest())))


if __name__ == "__main__":
    main()
