"""Native placement closure and negative controls for the Orbis exporter."""

from pathlib import Path
import struct
import subprocess
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from ps4 import scene_catalog as catalog


def array_at(blob, field, header, kind, count):
    struct.pack_into("<Qq", blob, field, count, header - field - 8)
    struct.pack_into("<QII", blob, header, count, kind, 0)


def native_fixture():
    # Same native layouts observed in 817c6744 and 817bc205; these synthetic
    # resources contain a phase and trigger instead of copied package payloads.
    obj = bytearray(384)
    struct.pack_into("<Q", obj, 0, len(obj))
    struct.pack_into("<I", obj, 12, 0x12345678)
    array_at(obj, 24, 80, 0x808007D3, 2)
    for at, family, text_at, text in [(96, 60, 256, b"phase_test\0"),
                                     (112, 29, 280, b"trigger_test\0")]:
        struct.pack_into("<IIq", obj, at, family, 0, text_at - at - 8)
        obj[text_at:text_at + len(text)] = text
    array_at(obj, 48, 128, 0x808005E9, 1)
    struct.pack_into("<iI", obj, 144, 3, int(catalog.fnv1("phase_test"), 16))
    struct.pack_into("<I", obj, 160, 0xFFFFFFFF)
    array_at(obj, 168, 208, 0x80804222, 1)
    struct.pack_into("<I", obj, 224, 0x817C6745)

    indirect = bytearray(88)
    struct.pack_into("<Q", indirect, 0, 88)
    struct.pack_into("<I", indirect, 12, 0x817C675A)

    config = bytearray(128)
    struct.pack_into("<IIQ", config, 0, 0x817C675A, 0, 104)
    struct.pack_into("<I", config, 16, 0x808004A7)
    struct.pack_into("<IIi", config, 64, 0x12345678, 0x0001001D, 3)
    struct.pack_into("<II", config, 84, 0xFFFFFFFF, 0x80800463)
    return {
        0x817C6744: (catalog.OBJECT_CLASS, bytes(obj), "object.bin"),
        0x817C6745: (catalog.INDIRECT_CLASS, bytes(indirect), "indirect.bin"),
        0x817C675A: (catalog.CONFIG_CLASS, bytes(config), "config.bin"),
    }


class OrbisSceneCatalogTests(unittest.TestCase):
    def test_namespace_import_and_canonical_cli(self):
        self.assertTrue(catalog.__file__.endswith("ps4/scene_catalog.py"))
        result = subprocess.run([sys.executable, catalog.__file__, "--help"], capture_output=True, text=True)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("--runtime-output", result.stdout)

    def test_native_placement_closure_produces_only_bound_scene_slots(self):
        source = native_fixture()
        result = catalog.build_catalog(source, {0x817C6744})
        self.assertEqual(result["missing_tags"], [])
        obj = result["objects"][0]
        self.assertEqual([(s["index"], s["variant"], s["name"]) for s in obj["slots"]],
                         [(0, 60, "phase_test"), (1, 29, "trigger_test")])
        self.assertEqual(obj["placements"][0]["phase_names"], ["phase_test"])
        roster = catalog.scene_roster(result, ["817c6744"], 3, [["817c6744"], [], ["817c6744"]])
        self.assertEqual(roster, [dict(key="12345678", variant=29, index=1, name="trigger_test",
                                      sense_schema=None, auth_schema="80800463", global_placement=False,
                                      resource_groups=[0, 2])])
        self.assertEqual(catalog.scene_roster(result, ["817c6744"], 4), [])
        self.assertEqual(set(result["sources"]), {"817c6744", "817c6745", "817c675a"})

    def test_missing_indirect_and_config_are_reported_separately(self):
        source = native_fixture()
        del source[0x817C6745]
        self.assertEqual(catalog.build_catalog(source, {0x817C6744})["missing_tags"], ["817c6745"])
        source = native_fixture()
        del source[0x817C675A]
        self.assertEqual(catalog.build_catalog(source, {0x817C6744})["missing_tags"], ["817c675a"])

    def test_descriptor_relocation_or_foreign_registry_never_binds(self):
        source = native_fixture()
        for field, value in [(64, 0x76543210), (68, 0x0002001D), (84, 0x12345678)]:
            bad = bytearray(source[0x817C675A][1])
            struct.pack_into("<I", bad, field, value)
            with self.subTest(field=field):
                self.assertEqual(catalog.descriptors(bad, 0x817C675A, {("12345678", 29, 1)}), [])

    def test_unsupported_placement_cannot_become_runtime_roster(self):
        source = native_fixture()
        source[0x817C6745] = (catalog.INDIRECT_CLASS, bytes(48), "legacy-indirect.bin")
        result = catalog.build_catalog(source, {0x817C6744})
        self.assertEqual(result["objects"][0]["placements"][0]["unsupported_tags"], ["817c6745"])
        with self.assertRaisesRegex(ValueError, "unresolved placement"):
            catalog.scene_roster(result, ["817c6744"], 3)

    def test_array_schema_and_extents_are_validated(self):
        original = native_fixture()[0x817C6744][1]
        for field, format_, value in [(88, "<I", 0x808006A8), (32, "<q", 4096), (0, "<Q", 383)]:
            blob = bytearray(original)
            struct.pack_into(format_, blob, field, value)
            with self.subTest(field=field), self.assertRaises(ValueError):
                catalog.parse_object(blob)


if __name__ == "__main__":
    unittest.main()
