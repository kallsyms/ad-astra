#!/usr/bin/env python3
"""Retain the exact material updater owner edge and its front-end boundary."""

import hashlib
import json
import struct
from pathlib import Path


def main():
    own = Path(__file__).resolve().parent
    root = own.parents[4]
    elf = root / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    data = elf.read_bytes()
    expected = "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    assert hashlib.sha256(data).hexdigest() == expected

    def raw(address, size):
        value = data[address - 0x10000:address - 0x10000 + size]
        assert len(value) == size
        return value

    def word(address):
        return struct.unpack(">I", raw(address, 4))[0]

    def string(address):
        return raw(address, 96).split(b"\0", 1)[0].decode("ascii")

    assert raw(0x004C71CC, 12).hex() == "909d000438c0007f90bd00ac"
    assert word(0x018538C8) == 0x002D4344
    assert word(0x018538F0) == 0x002D4480
    assert word(0x013664F0) == 0x018538F0
    assert word(0x012F1970) == 0x002D2858
    assert string(0x012F1CC0) == "player gear cache registry"
    assert string(0x012F1D78) == "gear component registry"
    assert string(0x012F5050) == "world controller cinematics manager"
    assert string(0x012F50A0) == "world controller ui-stage manager"

    targets = {0x004C7D20, 0x004C844C, 0x004C865C}
    direct_branches = {f"{target:08x}": [] for target in targets}
    for offset in range(0, min(len(data), 0x10A0000 - 0x10000) - 3, 4):
        instruction = struct.unpack_from(">I", data, offset)[0]
        if instruction >> 26 != 18 or instruction & 2:
            continue
        displacement = instruction & 0x3FFFFFC
        if displacement & 0x2000000:
            displacement -= 0x4000000
        target = (offset + 0x10000 + displacement) & 0xFFFFFFFF
        if target in targets:
            direct_branches[f"{target:08x}"].append(f"{offset + 0x10000:08x}")

    spans = []
    for name, address, end in [
        ("containing_updater_entry", 0x004C7D20, 0x004C7D90),
        ("eight_model_palette_dispatch", 0x004C812C, 0x004C81D0),
        ("resolve_component_owner_and_material_interface", 0x004C844C, 0x004C854C),
        ("common_updater_initialization", 0x004C71A0, 0x004C7248),
        ("player_gear_initialization_and_destruction", 0x002D4344, 0x002D445C),
        ("player_gear_callback_common_updater_calls", 0x002D4594, 0x002D45FC),
        ("second_component_callback_common_updater_calls", 0x002D4CDC, 0x002D4D48),
        ("third_component_callback_common_updater_calls", 0x002D54E8, 0x002D5528),
        ("fourth_component_callback_common_updater_calls", 0x002D5CB0, 0x002D5D1C),
        ("gear_registration_and_player_cache_getter", 0x002D1B10, 0x002D1BD8),
        ("player_cache_debug_name_binding", 0x002D30BC, 0x002D30E8),
        ("gear_registry_debug_name_binding", 0x002D31A0, 0x002D321C),
        ("registered_player_component_resolution", 0x002D27C4, 0x002D288C),
        ("player_registration_switch", 0x012F1970, 0x012F1984),
        ("player_component_static_callbacks", 0x01366450, 0x01366520),
        ("player_component_callback_OPDs", 0x018538C8, 0x01853908),
        ("gear_registry_names", 0x012F1CC0, 0x012F1D90),
        ("cinematics_and_ui_stage_manager_names", 0x012F5050, 0x012F50C8),
        ("cinematics_manager_allocation", 0x0033FC8C, 0x0033FCE8),
        ("ui_stage_manager_allocation", 0x0033FD40, 0x0033FD98),
        ("separate_manager_getters", 0x00340270, 0x003402D0),
        ("current_film_token_and_generic_interface_getters", 0x0033D980, 0x0033DA50),
        ("cinematics_manager_packed_film_assignment", 0x0033E80C, 0x0033E8C4),
        ("ui_stage_manager_renderer_state_delegate", 0x003592D8, 0x00359304),
        ("ui_stage_static_root_guard", 0x00856E54, 0x00856E78),
        ("ui_stage_resource_selection", 0x008561E4, 0x008562D0),
    ]:
        value = raw(address, end - address)
        spans.append({"name": name, "address": f"{address:08x}", "bytes": len(value),
                      "raw_hex": value.hex(), "sha256": hashlib.sha256(value).hexdigest()})

    result = {
        "id": "material-instance-owner-source018",
        "date": "2026-11-01",
        "status": "component_owner_and_shared_updater_qualified_frontend_instance_pending",
        "source_elf_sha256": expected,
        "canonical_patch_manifest": "progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json",
        "scope": "Exact callers of the already retained material updater and their component/owner lifecycle; no live process, heap scan, asset extraction, runtime write or new visual acceptance.",
        "updater": {
            "entry": "004c7d20",
            "correction": "004c8160 is an interior loop setup in this function, not an independently callable entry.",
            "dispatch": "004c8168..81cc visits eight model records, passes the six-word material-interface view from common+0xb8 and model-state+8 to004c5be8. Existing source004 follows that call to the exact palette receiver0066d028.",
            "direct_branch_sites": direct_branches,
            "four_component_callbacks": [
                {"entry": "002d4480", "common_offset": "148", "init_call": "002d45e0", "update_call": "002d45f0"},
                {"entry": "002d4b88", "common_offset": "4c", "init_call": "002d4d2c", "update_call": "002d4d3c"},
                {"entry": "002d5448", "common_offset": "24", "init_call": "002d550c", "update_call": "002d551c"},
                {"entry": "002d5b98", "common_offset": "8c", "init_call": "002d5d00", "update_call": "002d5d10"}
            ]
        },
        "player_component": {
            "constructor": "002d4344",
            "registration": "002d1b10 allocates a record in01ab69c0 containing type0 and component token self+0x14. The returned registry handle is retained at self+0x228;002d4428 unregisters it after destroying the common updater.",
            "cache": "002d1ba4 gets01ab69a0;002d30bc binds that cache to the independent debug string 'player gear cache registry'.",
            "common_state": "002d4414 initializes self+0x148 via004c71a0.004c71cc stores the component token at common+4;004c71d4 stores the cache handle at common+0xac.",
            "owner": "004c844c resolves common+4 in01a21cb0 using low13/stride/data and the entry-header mask correction. The resolved component+0x1c is the entity token used with01a1d9e0, then00147340 requests type018eefcc into common+0xb8.",
            "interface_prior_source": "progress_logs/2026-10-26-visual-semantics/identity/hair-material-source-followup-004.json",
            "interface_identity": "The prior exact lookup source binds018eefcc to GUID59deead8/schema80801a7b and the six-word component/interface view. That identity is reused, not inferred from neighboring types.",
            "registry_reset": "002d27c4 enumerates registered records; type0 resolves the stored component token and calls002d4794, which reconstructs the same common updater+0x148 from self+0x14 and the player cache.",
            "static_callback_binding": "013664f0 references OPD018538f0→002d4480; nearby OPD018538c8→002d4344. These are static callback registration records, not established C++ vtables."
        },
        "frontend_boundary": {
            "cinematics_manager": "00340270 returns global01abc8b4. Its constructor's exact name is 'world controller cinematics manager'.0033da18 decodes its+0x80 packed token;0033d980 requests the generic film interface018df2c4 from that entity.",
            "generic_film_identity_source": "progress_logs/2026-10-26-visual-semantics/environment/cinematic-stopping-consumer-review-003.json",
            "generic_film_limit": "The ed2196ff/schema80800957 film interface is not independently a current Character-avatar identity. No such equivalence is claimed.",
            "separate_ui_stage": "Global01abc8b8 is allocated under the distinct string 'world controller ui-stage manager'. Its getter003402b0 and renderer-stage root00856e54 are separate from00340270.008561e4 follows loaded UI-stage resource records, not a demonstrated gear-component or avatar token.",
            "exact_missing_dependency": "A source-qualified producer/selection tying the actual Character-menu rendered actor/entity to a type0 registered player-gear component. The shared component owner chain is now known, but the selected front-end instance and its full five applied palette handles remain unobserved.",
            "forbidden_shortcuts": "Do not use provider payload+44/output identifier as a handle, infer the actual Character avatar from a current film token, or revive the absent2dbb28ac widget probe. No new Dye boot or color/channel intervention is qualified by this receipt."
        },
        "retained_runtime": ["runtime015/named-preview015.json preserves164 names and exact typed roots; no expected preview/provider candidate was present.",
                             "actual-program-match016.json identifies the tooltip program and a main Character family with14 missing authored names; no loaded-program or renderer identity is inferred."],
        "limits": ["No front-end ownership, selected armor recipient, per-part cache or final material association established.",
                   "No registry capacity inferred from allocator arguments; no reader or runtime enumeration is authorized by these source bytes alone.",
                   "The eight model and five palette loops are distinct dimensions; no new category/channel meaning or audit status changed."],
        "raw_spans": spans
    }
    output = own / "material-instance-owner-source018.json"
    with output.open("x") as stream:
        stream.write(json.dumps(result, indent=2) + "\n")
    print(output.relative_to(root), hashlib.sha256(output.read_bytes()).hexdigest())


if __name__ == "__main__":
    main()
