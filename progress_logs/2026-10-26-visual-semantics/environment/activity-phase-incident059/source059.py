#!/usr/bin/env python3
"""Extract the bounded incident2938 service, registry, and payload paths."""

import argparse
import hashlib
import json
from pathlib import Path
import struct


ELF_SHA256 = "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
SPANS = [
    ("S12_decoded_incident_notification", 0xE2EB58, 0xE2EB80),
    ("provider_incident_dispatch", 0x12F2E8, 0x12F334),
    ("normal_provider_forwarder", 0x2FCD64, 0x2FCD94),
    ("incident_to_simulation_event19", 0x92C134, 0x92C248),
    ("event19_registration", 0x927650, 0x927674),
    ("event19_vtable_initialization", 0x92CC38, 0x92CC80),
    ("event19_world_receiver", 0x92C774, 0x92C7A8),
    ("world_incident_namespace_and_dispatch", 0x1D97C8, 0x1D9848),
    ("explicit_service_namespace", 0x1CA800, 0x1CA84C),
    ("service_override_or_registered_factory", 0x1CA6F4, 0x1CA77C),
    ("factory_handle_assignment", 0x1CA620, 0x1CA638),
    ("normal_factory_registration_and_definition_root", 0x4699B8, 0x469A5C),
    ("allocation_to_factory_id", 0x116110, 0x11616C),
    ("factory_id_source", 0x116AA0, 0x116AB4),
    ("registered_factory_lookup", 0x115DB8, 0x115DE8),
    ("registered_factory_id_to_pointer", 0x116A88, 0x116AA0),
    ("allocation_header_and_slot_registration", 0x11602C, 0x116080),
    ("allocation_registry_pointer_store", 0x116730, 0x1167EC),
    ("listener_vtable_install", 0x46973C, 0x469754),
    ("listener_singleton_install", 0x4698CC, 0x4698E0),
    ("listener_singleton_accessor", 0x26B370, 0x26B398),
    ("incident_receiver_subject_or_generic_route", 0x5AE4DC, 0x5AE59C),
    ("generic_incident_conversion", 0x1CA864, 0x1CA900),
    ("registered_listener_dispatch", 0x1CAE2C, 0x1CAE64),
    ("namespace1_listener_callback", 0x5AEE80, 0x5AEEC8),
    ("per_incident_callbacks", 0x1CB12C, 0x1CB1B0),
    ("event_index_to_name_definition_and_type", 0x26B17C, 0x26B23C),
    ("definition_entry_indexing", 0x1CB3A4, 0x1CB3D8),
    ("definition_root_accessor", 0x4696F4, 0x46970C),
    ("definition_root_resolver", 0x5AEF50, 0x5AEFD8),
    ("payload_type_custom_or_default", 0x26B74C, 0x26B7A0),
    ("custom_payload_type_table", 0x464AAC, 0x464AEC),
    ("default_type18_install", 0x26C258, 0x26C290),
    ("type_interface_base_initialization", 0x26C4E4, 0x26C504),
    ("type18_schema_accessor", 0xE2DE78, 0xE2DE8C),
    ("type18_context_copy_matcher_and_event_name", 0x26D350, 0x26D4E0),
    ("type_mask_gate", 0x26D208, 0x26D23C),
    ("type_mask_bits", 0x1898000, 0x1898008),
    ("hash_context_presence_and_value_copy", 0xE2A328, 0xE2A344),
    ("generic_typed_matcher_dispatch", 0x26C4B0, 0x26C4E4),
    ("S12_definition_type_selection", 0x2700C4, 0x2700F4),
    ("S12_typed_body_decode", 0x270210, 0x27026C),
    ("payload_schema_guid_and_type_object", 0x12EF9A8, 0x12EF9B0),
    ("payload_schema_index_entry", 0x10C26D8, 0x10C26E0),
    ("payload_schema_descriptor", 0x11FF6C8, 0x11FF708),
    ("provider_interface_entry", 0x13E7E90, 0x13E7E94),
    ("provider_opd", 0x18540E8, 0x18540F0),
    ("event19_interface", 0x13FBFD8, 0x13FBFE4),
    ("event19_opd", 0x187A6D8, 0x187A6E0),
    ("incident_receiver_dispatch_entry", 0x13ECF28, 0x13ECF2C),
    ("incident_receiver_dispatch_opd", 0x185DF88, 0x185DF90),
    ("listener_interface", 0x13ECF68, 0x13ECF84),
    ("listener_callback_opds", 0x185DFF8, 0x185E020),
    ("type18_default_pointer", 0x1897FB4, 0x1897FB8),
    ("custom_type18_null", 0x189A3F4, 0x189A3F8),
    ("type18_primary_and_secondary_interfaces", 0x13E6DF0, 0x13E6E34),
    ("generic_matcher_interface", 0x13E6CB0, 0x13E6CB8),
    ("generic_matcher_opd", 0x1850390, 0x1850398),
    ("type18_opds", 0x18504D0, 0x1850508),
    ("payload_type_global", 0x18DF424, 0x18DF428),
    ("definition_root_type_global", 0x18DEDBC, 0x18DEDC0),
    ("definition_root_type_guid", 0x12ED2A0, 0x12ED2A8),
]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    blob = args.elf.read_bytes()
    assert hashlib.sha256(blob).hexdigest() == ELF_SHA256
    phoff = struct.unpack_from(">Q", blob, 32)[0]
    phsize, phcount = struct.unpack_from(">HH", blob, 54)
    loads = []
    for index in range(phcount):
        entry = struct.unpack_from(">II6Q", blob, phoff + phsize * index)
        if entry[0] == 1:
            loads.append((entry[3], entry[2], entry[5]))

    def read(address, count):
        for base, offset, size in loads:
            if base <= address and address + count <= base + size:
                return blob[offset + address - base:offset + address - base + count]
        raise ValueError(f"unmapped file-backed range {address:08x}+{count}")

    spans = []
    for role, first, end in SPANS:
        raw = read(first, end - first)
        spans.append(dict(role=role, first=f"{first:08x}",
                          end_exclusive=f"{end:08x}", bytes=len(raw),
                          sha256=hashlib.sha256(raw).hexdigest(), raw_hex=raw.hex()))
    result = dict(status="canonical file-backed source only; no runtime execution",
                  elf_sha256=ELF_SHA256, spans=spans)
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(f"{len(spans)} canonical PT_LOAD spans; {sum(s['bytes'] for s in spans)} bytes")


if __name__ == "__main__":
    main()
