#!/usr/bin/env python3

import importlib.util
from pathlib import Path
import unittest


SCRIPT = Path(__file__).resolve().parents[1] / "augment_content_manifest.py"
SPEC = importlib.util.spec_from_file_location("augment_content_manifest", SCRIPT)
assert SPEC is not None and SPEC.loader is not None
manifest = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(manifest)


def varint_field(number: int, value: int) -> bytes:
    return manifest.encode_varint(number << 3) + manifest.encode_varint(value)


def bytes_field(number: int, value: bytes) -> bytes:
    return (
        manifest.encode_varint((number << 3) | 2)
        + manifest.encode_varint(len(value))
        + value
    )


def entitlement(logical_id: int, license_requirement: bytes) -> bytes:
    record = (
        varint_field(1, logical_id)
        + varint_field(2, 0)
        + bytes_field(3, license_requirement)
        + varint_field(4, 2)
        + varint_field(5, 0)
    )
    return bytes_field(2, record)


class RemoveEntitlementLicenseRequirementsTest(unittest.TestCase):
    def test_removes_only_selected_record_field_three(self) -> None:
        target_id = 0xE010000C
        untouched_id = 0xE0100029
        target = entitlement(target_id, b"target-license")
        untouched = entitlement(untouched_id, b"base-license")
        trailing = bytes_field(5, b"token")

        rewritten, summary = manifest.remove_entitlement_license_requirements(
            target + untouched + trailing, [target_id]
        )

        self.assertEqual(summary, [(target_id, 1)])
        fields = manifest.top_level_fields(rewritten)
        target_record = rewritten[fields[0][2] : fields[0][3]]
        untouched_record = rewritten[fields[1][2] : fields[1][3]]
        self.assertEqual(
            [number for number, *_ in manifest.top_level_fields(target_record)],
            [1, 2, 4, 5],
        )
        self.assertEqual(rewritten[fields[1][1] : fields[1][3]], untouched)
        self.assertEqual(rewritten[fields[2][1] : fields[2][3]], trailing)
        self.assertIn(b"base-license", untouched_record)

    def test_reports_missing_selected_record(self) -> None:
        raw = entitlement(0xE0100029, b"base-license")
        rewritten, summary = manifest.remove_entitlement_license_requirements(
            raw, [0xE010000C]
        )
        self.assertEqual(rewritten, raw)
        self.assertEqual(summary, [(0xE010000C, 0)])


class RewriteEntitlementContentIDsTest(unittest.TestCase):
    def test_rewrites_only_entitlement_records(self) -> None:
        old = b"UP0002-BLUS31181_00-DESTINYTAKENKING"
        new = b"UP0002-NPUB31202_00-DESTINYTHEGAME01"
        target = entitlement(0xE010000C, old)
        unrelated_top_level = bytes_field(4, old)

        rewritten, summary = manifest.rewrite_entitlement_content_ids(
            target + unrelated_top_level, [(old, new)]
        )

        self.assertEqual(summary, [(old.decode(), new.decode(), 1)])
        fields = manifest.top_level_fields(rewritten)
        entitlement_record = rewritten[fields[0][2] : fields[0][3]]
        self.assertIn(new, entitlement_record)
        self.assertNotIn(old, entitlement_record)
        self.assertEqual(
            rewritten[fields[1][1] : fields[1][3]], unrelated_top_level
        )

    def test_reports_no_matching_entitlement_content_id(self) -> None:
        old = b"UP0002-BLUS31181_00-DESTINYTAKENKING"
        new = b"UP0002-NPUB31202_00-DESTINYTHEGAME01"
        raw = entitlement(0xE0100029, b"base-license")

        rewritten, summary = manifest.rewrite_entitlement_content_ids(
            raw, [(old, new)]
        )

        self.assertEqual(rewritten, raw)
        self.assertEqual(summary, [(old.decode(), new.decode(), 0)])


if __name__ == "__main__":
    unittest.main()
