from pathlib import Path
import struct
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from ps3_p2p_keylog import (
    DEFAULT_LOG_PATH, MAGIC, RECORD_SIZE, logger_code, patches, read_records,
)


class P2PKeylogTest(unittest.TestCase):
    def record(self):
        r = bytearray(RECORD_SIZE)
        r[:8] = MAGIC
        struct.pack_into('>IIQQ', r, 8, RECORD_SIZE, 0x3020000, 12345, 0xb565c8)
        r[32:72] = bytes(range(40))
        struct.pack_into('>I', r, 72, 24)
        r[76:100] = bytes(range(40, 64))
        struct.pack_into('>I', r, 108, 24)
        return r

    def test_multiple_sessions_and_key_lengths(self):
        rows = list(read_records(self.record() * 2))
        self.assertEqual([r['offset'] for r in rows], [0, RECORD_SIZE])
        self.assertEqual(rows[0]['security_id'], bytes(range(8)).hex())
        self.assertEqual(rows[0]['cipher_key'], bytes(range(24, 40)).hex())
        self.assertEqual(rows[0]['hmac_key'], bytes(range(40, 64)).hex())
        self.assertEqual(rows[0]['caller'], '0x00b565c8')
        self.assertEqual(rows[0]['timebase_ticks'], 12345)

    def test_corrupt_or_partial_log_is_not_silently_accepted(self):
        for cut in range(1, RECORD_SIZE):
            with self.assertRaises(ValueError):
                list(read_records(self.record()[:cut]))
        for offset, value in [(0, 0), (8, 1), (72, 0), (72, 33)]:
            r = self.record()
            struct.pack_into('>I', r, offset, value)
            with self.assertRaises(ValueError):
                list(read_records(r))

    def test_path_and_binary_guards(self):
        self.assertEqual(DEFAULT_LOG_PATH, '/dev_hdd1/d1-p2p-keys.bin')
        self.assertIn(b'/dev_hdd1/d1-p2p-keys.bin\0', logger_code())
        self.assertIn(
            b'/dev_hdd0/game/NPUB31202/USRDIR/keys.bin\0',
            logger_code('/dev_hdd0/game/NPUB31202/USRDIR/keys.bin'),
        )
        for path in ['relative.bin', '/dev_hdd0/../keys.bin', '/dev_hdd0/a\0b',
                     '/dev_usb000/keys.bin',
                     '/dev_hdd0/' + 'a'*100]:
            with self.assertRaises(ValueError):
                logger_code(path)
        with self.assertRaises(ValueError):
            patches(b'not a Destiny ELF')


if __name__ == '__main__':
    unittest.main()
