import json
from pathlib import Path
import sys
from types import SimpleNamespace
import unittest
from unittest.mock import Mock, patch
sys.path.insert(0,str(Path(__file__).resolve().parents[1]))
from rpcs3_visual_drive import settle_super_camera

class SuperCameraTests(unittest.TestCase):
    def test_waits_for_real_super_animation(self):
        r=Mock();r.ctl.side_effect=[SimpleNamespace(stdout=json.dumps({'camera_mode':m}).encode()) for m in [0,0,4]]
        with patch('rpcs3_visual_drive.time.sleep'):
            settle_super_camera(r,4)
        self.assertEqual(r.ctl.call_count,3)

    def test_other_camera_does_not_get_grace(self):
        r=Mock();r.ctl.return_value.stdout=b'{"camera_mode":7}'
        with self.assertRaises(RuntimeError):settle_super_camera(r,4)

    def test_stuck_following_camera_expires(self):
        r=Mock();r.ctl.return_value.stdout=b'{"camera_mode":0}'
        with self.assertRaises(RuntimeError):settle_super_camera(r,4,timeout=0)
