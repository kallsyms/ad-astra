import importlib.util
import json
from pathlib import Path
import tempfile
import unittest

SPEC = importlib.util.spec_from_file_location('trace_mirror', Path(__file__).parents[1]/'rpcs3_trace_mirror.py')
mirror = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(mirror)


class TraceMirrorTests(unittest.TestCase):
    def test_complete_rows_survive_incremental_transfer_without_reusing_partial_row(self):
        with tempfile.TemporaryDirectory() as directory:
            source, target = [Path(directory)/name for name in ('source', 'target')]
            source.write_bytes(b'{"frame":1}\n{"frame":')
            with target.open('a+b') as output:
                first = mirror.read_chunk(source, 0)
                offset, identity = mirror.append_chunk(output, first, 0, None)
                self.assertEqual(target.read_bytes(), b'{"frame":1}\n')
                with source.open('ab') as stream:
                    stream.write(b'2}\n')
                second = mirror.read_chunk(source, offset, identity)
                mirror.append_chunk(output, second, offset, identity)
            self.assertEqual(target.read_bytes(), source.read_bytes())
            self.assertEqual([json.loads(row)['frame'] for row in target.read_bytes().splitlines()], [1, 2])

    def test_rotation_truncation_and_resume_mismatch_fail_closed(self):
        with tempfile.TemporaryDirectory() as directory:
            source = Path(directory)/'source'
            source.write_bytes(b'{"frame":1}\n')
            first = mirror.read_chunk(source, 0)
            with self.assertRaisesRegex(ValueError, 'resume prefix'):
                mirror.read_chunk(source, first['next_offset'], prefix_sha256='0'*64)
            source.rename(source.with_suffix('.old'))
            source.write_bytes(b'{"frame":2}\n')
            with self.assertRaisesRegex(ValueError, 'identity'):
                mirror.read_chunk(source, first['next_offset'], first['identity'])
            identity = mirror.read_chunk(source, 0)['identity']
            source.write_bytes(b'')
            with self.assertRaisesRegex(ValueError, 'truncated'):
                mirror.read_chunk(source, first['next_offset'], identity)

    def test_invalid_suffix_never_mutates_published_trace(self):
        with tempfile.TemporaryDirectory() as directory:
            target = Path(directory)/'target'
            with target.open('a+b') as output:
                for data in (b'{"frame":1}', b'invalid\n'):
                    response = dict(identity=[1, 2], offset=0, next_offset=len(data),
                                    data=mirror.base64.b64encode(data).decode())
                    with self.assertRaises(ValueError):
                        mirror.append_chunk(output, response, 0, None)
                    self.assertEqual(target.read_bytes(), b'')


if __name__ == '__main__':
    unittest.main()
