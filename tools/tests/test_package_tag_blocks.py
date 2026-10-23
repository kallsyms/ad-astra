"""A mixed patch chain must fail before decompression can return zeroes."""
import hashlib
from pathlib import Path
import struct
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from verify_package_tag_blocks import verify


class PackageBlockIntegrityTests(unittest.TestCase):
    def test_latest_table_uses_referenced_patch_and_rejects_corruption(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            payload = b'compressed-source-content'
            latest = bytearray(0x140)
            struct.pack_into('>I', latest, 0xb8, 0x100)
            struct.pack_into('>I', latest, 0xd4, 0x120)
            struct.pack_into('>Q', latest, 0x108, len(payload) << 28)
            struct.pack_into('>IIHH', latest, 0x120, 0, len(payload), 2, 0)
            latest[0x12c:0x140] = hashlib.sha1(payload).digest()
            (root / 'ps3_sample_0001_5.pkg').write_bytes(latest)
            source = root / 'ps3_sample_0001_2.pkg'
            source.write_bytes(payload)
            self.assertEqual(verify(root, ['80802000'])['issues'], [])
            # Localized VO packages retain a language suffix before the patch.
            # Their block references must select the same localized patch chain.
            (root / 'ps3_sample_0001_en_5.pkg').write_bytes(latest)
            localized_source = root / 'ps3_sample_0001_en_2.pkg'
            localized_source.write_bytes(payload)
            (root / 'ps3_sample_0001_5.pkg').unlink()
            source.unlink()
            source = localized_source
            self.assertEqual(verify(root, ['80802000'])['issues'], [])
            source.write_bytes(b'x' * len(payload))
            report = verify(root, ['80802000'])
            self.assertEqual(len(report['issues']), 1)
            self.assertEqual(report['issues'][0]['source'], source.name)
            source.write_bytes(b'')
            with self.assertRaisesRegex(ValueError, 'truncated extent'):
                verify(root, ['80802000'])


if __name__ == '__main__':
    unittest.main()
