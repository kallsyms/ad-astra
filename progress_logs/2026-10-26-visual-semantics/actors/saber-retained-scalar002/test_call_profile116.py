"""Actual caller main with synthetic tools and retained original S05 framing."""
import copy
import hashlib
import json
import os
from pathlib import Path
import sys
import tempfile
import time
import unittest
from unittest.mock import patch

import call_profile116 as caller
import test_call_scalar001 as legacy


class Pipeline(legacy.Pipeline):
    def append(self, path, row):
        if "case_id" in row:
            assert row["case_id"].startswith("ACTORS-SABER-SCALAR-")
            if row.get("result") and row.get("status") == "written":
                row = copy.deepcopy(row)
                row["result"]["committed"] = dict(Route=dict(Unknown00=8 if self.mode == "old_marker" else 7))
        if path == self.samples and row.get("status") == "sample":
            row = copy.deepcopy(row)
            now = time.time()
            phase_two = bool(self.value) and self.mode != "branch_not_admitted"
            row["profile"] = dict(read_end_unix=now, selected_kind=2,
                                  requested_profile_hash=caller.PHASE_TWO if phase_two else 0x811C9DC5,
                                  selected_profile_hash=caller.PHASE_TWO if phase_two else 0x2EA8FB98)
            row["native_clock"] = dict(ticks=0 if self.mode == "stalled_clock" else int(now * 30))
            row["controller"] = dict(body_word=0x3F800000)
            if self.mode == "body_changed_B" and self.value:
                row["controller"]["body_word"] = 0x3F000000
            word = 0x3F800000 if self.value else 0
            row["incoming"] = dict(read_end_unix=now,
                                   value=dict(dispatch_gate=self.mode != "false_gate",
                                              vector_words=[word, 0, 0, 0],
                                              route_update_marker=7, applied_route_marker=7))
        return super().append(path, row)


class CallerTests(unittest.TestCase):
    def run_main(self, mode, view_change=None):
        with tempfile.TemporaryDirectory(prefix="saber-profile-caller-") as temporary:
            root = Path(temporary)
            (root / "probe").mkdir()
            (root / "evidence").mkdir()
            # The legacy external-tool fixture uses this pathname; the real
            # caller command and output remain profile-offline throughout.
            (root / "evidence/scalar-offline").symlink_to(root / "evidence/profile-offline")
            environment = root / "environment.json"
            environment.write_text("{}")
            proof = dict(binary_sha256="1" * 64, source_digest="2" * 64,
                         trace_path=str(root / "trace.jsonl"), activity_connection=1,
                         environment_file=str(environment), client_container="owned-offline",
                         session_id="owned-session", pid=12, start_ticks=345, guardian=789,
                         native_elf="synthetic decoder adapter; real canonical decoder tested separately",
                         actor_identity=[123, 456, 0x80CC20BE, 789, 1],
                         container_binding="/run/evidence/binding.json")
            proof_path = root / "proof.json"
            proof_path.write_text(json.dumps(proof))
            image = root / "synthetic-original.png"
            image.write_bytes(b"synthetic whole-boss original; no live visual evidence")
            view = dict(context={key: proof[key] for key in ("pid", "start_ticks", "guardian")},
                        whole_boss_visible=True, ordinary_boss_attack_at_owned_player_observed=True,
                        player_attacks_off=True, image=str(image),
                        actor_identity=proof["actor_identity"], observed_unix=time.time(),
                        image_sha256=hashlib.sha256(image.read_bytes()).hexdigest())
            if view_change: view_change(view)
            view_path = root / "view.json"
            view_path.write_text(json.dumps(view))
            adapters = []
            class Decoder:
                def __init__(self, path): pass
                def decode(self, record):
                    adapter, = adapters
                    return dict(marker=8 if mode == "old_marker" else 7,
                                vector_words=[0x3F800000 if adapter.value else 0, 0, 0, 0])
            def start(command, stdout, stderr):
                self.assertIn("PYTHONPATH=/run/tools:/run/local-tools", command)
                self.assertIn("/run/local-tools/native_profile115.py", command)
                adapter = Pipeline(root, proof, mode, stdout, stderr)
                adapters.append(adapter)
                return adapter
            arguments = ["call_profile116.py", "--root", str(root), "--proof", str(proof_path),
                         "--tools", str(legacy.TOOLS), "--view", str(view_path), "--run-id", "offline"]
            with patch.object(sys, "argv", arguments), patch.object(caller.subprocess, "Popen", start), \
                    patch.object(caller, "HOLD_SECONDS", .09), patch.object(caller, "RecordDecoder", Decoder):
                if mode == "cleanup_error":
                    original = caller.stop_sampler
                    def bad_cleanup(*args):
                        original(*args)
                        raise RuntimeError("synthetic cleanup status failure")
                    with patch.object(caller, "stop_sampler", bad_cleanup): code = caller.main()
                else:
                    code = caller.main()
            result = json.loads((root / "evidence/profile-offline/result.json").read_text())
            adapter, = adapters
            self.assertTrue(adapter.done.is_set())
            self.assertIsNone(adapter.error)
            self.assertEqual((root / "evidence/profile-offline/sampler.stdout").read_text(),
                             "opaque command output, deliberately not JSON\n")
            return code, result, adapter.seen

    def test_actual_main_completes_all_windows_and_exactly_once_restore(self):
        code, result, seen = self.run_main("success")
        self.assertEqual(code, 0)
        self.assertEqual([r["label"] for r in result["holds"]], ["A", "B", "restored_zero"])
        self.assertTrue(result["holds"][1]["saw_requested_and_selected_phase_two"])
        self.assertEqual([r["label"] for r in result["writes"]], ["control", "one", "restore"])
        self.assertEqual(len(seen), 4)
        self.assertTrue(result["sampler_closed"])

    def test_nonadmitted_ai_branch_is_retained_negative_not_invented_effect(self):
        code, result, seen = self.run_main("branch_not_admitted")
        self.assertEqual(code, 0)
        self.assertFalse(result["holds"][1]["saw_requested_and_selected_phase_two"])
        self.assertTrue(result["visual_result_requires_original_review"])
        self.assertEqual(len(seen), 4)

    def test_false_gate_or_stalled_native_clock_prevents_treatment(self):
        for mode in ("false_gate", "stalled_clock", "old_marker"):
            with self.subTest(mode=mode):
                code, result, seen = self.run_main(mode)
                self.assertEqual(code, 1)
                self.assertFalse(result["treatment_whole_write"])
                self.assertFalse(any(label.endswith("-one") for label in seen))

    def test_body_change_stops_window_but_restores_once_using_live_owner(self):
        code, result, seen = self.run_main("body_changed_B")
        self.assertEqual(code, 1)
        self.assertTrue(result["treatment_whole_write"])
        self.assertTrue(result["restoration_attempted"])
        self.assertEqual(sum(label.endswith("restore") for label in seen), 1)
        self.assertTrue(result["sampler_closed"])

    def test_uncertain_write_is_never_resent_or_blindly_restored(self):
        code, result, seen = self.run_main("uncertain")
        self.assertEqual(code, 1)
        self.assertTrue(result["uncertain_write"])
        self.assertFalse(result["restoration_attempted"])
        self.assertEqual(sum(label.endswith("-one") for label in seen), 1)
        self.assertFalse(any(label.endswith("restore") for label in seen))

    def test_view_owner_or_original_failure_precedes_sampler_and_all_requests(self):
        changes = (lambda row: row["context"].update(guardian=999),
                   lambda row: row.update(ordinary_boss_attack_at_owned_player_observed=False),
                   lambda row: row.update(actor_identity=[1, 2, 3, 4, 5]),
                   lambda row: row.update(observed_unix=time.time() - 61),
                   lambda row: row.update(image_sha256="0" * 64))
        for change in changes:
            with self.subTest(change=change), self.assertRaises(RuntimeError):
                self.run_main("success", change)

    def test_cleanup_status_failure_cannot_report_success(self):
        code, result, seen = self.run_main("cleanup_error")
        self.assertEqual(code, 1)
        self.assertFalse(result["sampler_closed"])
        self.assertEqual(len(seen), 4)


@unittest.skipUnless(os.environ.get("SABER_NATIVE_ELF"), "canonical ELF is mounted in actual-image controls")
class ActualNativeDecoderTests(unittest.TestCase):
    def test_all_six_retained_delta_full_records_and_wrong_key_boundary_padding_controls(self):
        from decode_profile_record118 import RecordDecoder
        sys.path.insert(0, str(legacy.TOOLS))
        decoder = RecordDecoder(os.environ["SABER_NATIVE_ELF"])
        fixture = json.loads(Path(__file__).with_name("native-decoder-fixture118.json").read_text())
        for item in fixture["records"]:
            decoded = decoder.decode(item["record"])
            self.assertEqual(decoded["marker"], item["marker"])
            self.assertEqual(decoded["vector_words"], item["vector_words"])
        record = fixture["records"][0]["record"]
        for key, value in (("index", 55), ("bits", record["bits"] + 1)):
            wrong = dict(record, **{key: value})
            with self.assertRaises(RuntimeError): decoder.decode(wrong)
        wrong = dict(record)
        payload = bytearray.fromhex(wrong["payload_hex"])
        payload[-1] |= 1
        wrong["payload_hex"] = payload.hex()
        with self.assertRaises(RuntimeError): decoder.decode(wrong)


if __name__ == "__main__":
    unittest.main()
