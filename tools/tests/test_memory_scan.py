import contextlib
import io
import json
from pathlib import Path
import struct
import sys
import tempfile
from types import SimpleNamespace
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from rpcs3_memory import locate_motion

try:
    import numpy
except ImportError:
    numpy = None


@unittest.skipIf(numpy is None, "motion scanning requires NumPy")
class MotionScanTests(unittest.TestCase):
    def test_finds_offset_character_position_and_rejects_timer(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            samples = []
            for i, (x, y) in enumerate([(1, 2), (2, 2), (2, 3)]):
                folder = root / str(i)
                folder.mkdir()
                samples.append(str(folder))
                values = [x, y, 3, 100, 200, x, y + 2, 1, 300, 400, i, 0, 0]
                (folder / "data.bin").write_bytes(struct.pack(">13f", *values))
                pose = {"position": [x, y, 3], "forward": [0, 1, 0]}
                manifest = {
                    "pid": 7,
                    "uuid": "game",
                    "process_start_ticks": "100",
                    "pose_before": pose,
                    "pose_after": pose,
                    "segments": [
                        {"address": 0x60000000, "size": 52, "file": "data.bin"}
                    ],
                }
                (folder / "snapshot.json").write_text(json.dumps(manifest))
            args = SimpleNamespace(
                snapshots=samples, tolerance=0.003, output=str(root / "out.json")
            )
            with contextlib.redirect_stdout(io.StringIO()):
                locate_motion(args)
            result = json.loads(Path(args.output).read_text())
            self.assertEqual([r["address"] for r in result], [0x60000000, 0x60000014])
            self.assertEqual(result[1]["offset_from_camera"], [0, 2, -2])

            manifest["process_start_ticks"] = "101"
            (Path(samples[-1]) / "snapshot.json").write_text(json.dumps(manifest))
            with self.assertRaisesRegex(ValueError, "same game process"):
                locate_motion(args)
