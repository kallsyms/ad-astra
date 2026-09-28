import sys
from pathlib import Path
import struct
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from augment_content_manifest import encode_varint
from prepare_manifest_package_view import PackageRegistration, prepare, registrations


class ManifestPackageViewTests(unittest.TestCase):
    def test_unregistered_newer_revision_cannot_override_active_table(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            for patch in (2, 5):
                header = bytearray(0x24)
                struct.pack_into('>H', header, 4, 0x25c)
                struct.pack_into('>Q', header, 8, patch * 100)
                struct.pack_into('>H', header, 0x20, patch)
                (root / f'ps3_cosmo_025c_{patch}.pkg').write_bytes(header)
            entry = PackageRegistration(0xa0000001, 'ps3_cosmo_025c_2.pkg', 0x25c, 200)
            output = root / 'view'
            prepare([entry], {0xa0000001: root}, output)
            self.assertEqual([p.name for p in output.iterdir()], [entry.filename])
            self.assertEqual((output / entry.filename).resolve(), (root / entry.filename).resolve())

    def test_wrong_install_identity_fails_before_creating_view(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            (root / 'ps3_cosmo_025c_2.pkg').write_bytes(bytes(0x24))
            entry = PackageRegistration(0xa0000001, 'ps3_cosmo_025c_2.pkg', 0x25c, 200)
            with self.assertRaisesRegex(ValueError, 'manifest/header identity mismatch'):
                prepare([entry], {0xa0000001: root}, root / 'view')
            self.assertFalse((root / 'view').exists())

    def test_rejects_path_escape_and_duplicate_identity_fields(self):
        def record(name, duplicate=False):
            body = b'\x08\x01\x12' + encode_varint(len(name)) + name
            body += b'\x18\x02\x20\x03'
            if duplicate:
                body += b'\x18\x04'
            return b'\x1a' + encode_varint(len(body)) + body

        with self.assertRaisesRegex(ValueError, 'unsafe package filename'):
            registrations(record(b'../other.pkg'))
        with self.assertRaisesRegex(ValueError, 'duplicate package registration field'):
            registrations(record(b'safe.pkg', duplicate=True))


if __name__ == '__main__':
    unittest.main()
