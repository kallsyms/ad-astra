"""Offline refusal invariants; these are not native effect evidence."""

import contextlib
import copy
import io
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
from unittest import mock

import run_attack_A004_visible as batch


PRIOR = batch.ROOT / "evidence/cases/eq-world-attack-native-001/lair-baseline-002/phase-A"


class CalibrationGuards(unittest.TestCase):
    def setUp(self):
        self.source = json.loads((PRIOR / "prepared-owned-source.json").read_text())
        self.guardian = self.source["player_owner"]

    def test_actual_A_source_accepts_and_changed_binding_refuses(self):
        batch.require_A_source(self.source, self.guardian)
        for field, value in (("player_owner", 1), ("item_runtime_key", "0000000000000001"),
                             ("item_rating", 20.0), ("provider_rating", 20.0)):
            changed = copy.deepcopy(self.source)
            changed[field] = value
            with self.assertRaises(RuntimeError):
                batch.require_A_source(changed, self.guardian)
        changed = copy.deepcopy(self.source)
        changed["weapon_snapshot"]["active_slot"] = 1
        with self.assertRaises(RuntimeError):
            batch.require_A_source(changed, self.guardian)

    def test_visual_gate_requires_fresh_exact_original_owner_and_clear_view(self):
        gate = dict(image_sha256="abc", target_owner=11,
                    visible_unobstructed_foreground=True)
        batch.require_visual_clear(gate, "abc", 11, 108, 101)
        for mutated in (dict(gate, image_sha256="other"), dict(gate, target_owner=12),
                        dict(gate, visible_unobstructed_foreground=False)):
            with self.assertRaises(RuntimeError):
                batch.require_visual_clear(mutated, "abc", 11, 108, 101)
        with self.assertRaises(RuntimeError):
            batch.require_visual_clear(gate, "abc", 11, 108, 108)

    def test_no_hit_replacement_and_multiple_rounds_refuse(self):
        before = dict(targets={"28": dict(owner=11, fixed_actor_handle=22,
            received_generation=1, body=dict(fractions=[1, 1, 1, 1]))},
            selected_provider=dict(effective_target_rating=8))
        after = copy.deepcopy(before)
        after["targets"]["28"]["body"]["fractions"] = [0.9, 1, 0.9, 1]
        ammo = dict(loaded=22, reserve=189, weapon_owner=33, state_handle=44)
        spent = dict(ammo, loaded=21)
        batch.require_nonlethal_hit(before, after, ammo, spent)
        for mutated, post_ammo in ((before, spent), (after, dict(spent, loaded=20))):
            with self.assertRaises(RuntimeError):
                batch.require_nonlethal_hit(before, mutated, ammo, post_ammo)
        after["targets"]["28"]["owner"] = 12
        with self.assertRaises(RuntimeError):
            batch.require_nonlethal_hit(before, after, ammo, spent)

    def test_target_read_refusal_cannot_fall_through_to_fire(self):
        scaling = json.loads((PRIOR / "entry-scaling-source.json").read_text())
        commands = []
        video = mock.Mock()
        video.poll.return_value = None
        video.returncode = 0
        with tempfile.TemporaryDirectory() as directory:
            phase = Path(directory)

            def run(command, **kwargs):
                commands.append(command)
                if any("read_owned_weapon_provider.py" in part for part in command):
                    (phase / "calibration/owned-before.json").write_text(json.dumps(self.source))
                if any("read_attack_scaling_source.py" in part for part in command):
                    (phase / "calibration/scaling-before.json").write_text(json.dumps(scaling))
                refused = any("read_attack_shank28_v2.py" in part for part in command)
                return subprocess.CompletedProcess(command, 1 if refused else 0)

            with mock.patch.object(batch, "PHASE", phase), mock.patch.object(
                    sys, "argv", ["batch", "--pid", "119", "--guardian", str(self.guardian),
                                 "--session", "activity-test"]), mock.patch.object(
                    batch.subprocess, "run", side_effect=run), mock.patch.object(
                    batch.subprocess, "Popen", return_value=video), mock.patch.object(
                    batch.time, "sleep"), contextlib.redirect_stdout(io.StringIO()):
                with self.assertRaisesRegex(RuntimeError, "target-before refused"):
                    batch.main()
            result = json.loads((phase / "calibration/observations.json").read_text())
            self.assertEqual(result["shot_pulses_submitted"], 0)
            self.assertFalse(result["B_ran"])
            self.assertFalse(any("r1" in command for command in commands))
            self.assertFalse((phase / "calibration-qualified.json").exists())


if __name__ == "__main__":
    unittest.main()
