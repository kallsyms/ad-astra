"""Finite caller controls: native freshness, ordered fields, echo and no resend."""

import argparse
import copy
import hashlib
import json
from pathlib import Path
import tempfile
import unittest
from unittest import mock

import request042 as request


def fixture():
    config = dict(character_key_hex="200000000ef35ec8", process=[975, 123], source_digest="source", binary_sha256="binary")
    actor = dict(Enabled=True, Generation=7, Unknown04=0, Unknown05=0, Route=None, Commands=None, Passengers=None)
    result = dict(catalog="shadow-thief", current=dict(Index=64, Ordinal=64),
                  selection=dict(ActivityHash=0xB89B6528), character_key=config["character_key_hex"],
                  session_id="own", activity="activity", generation=3, occurrence=4, epoch=5, actor=actor)
    inspected = dict(status="observed", result=result)
    original = [0, 0x80000000, 0x3F800000, 0x3E800000]
    captured = copy.deepcopy(inspected)
    captured["result"]["captured_native"] = dict(original_bits=original, native_proof_sha256="ab" * 32)
    binding = dict(process=config["process"], current_index=64, player_owner=0x12340001,
                   target_owner=0x24680001, player=dict(character_key_hex=config["character_key_hex"]))
    target = dict(owner=binding["target_owner"], definition=0x80D547D3)
    controller = dict(qualified=True, expected_revision=0, target=target,
                      player=dict(avatar=binding["player_owner"]), completed_unix=100, generation=7)
    ui = dict(qualified=True, target=target, player=controller["player"], completed_unix=100,
              expression=dict(retained_words=original))
    return config, inspected, captured, binding, controller, ui


class RequestControls(unittest.TestCase):
    def test_capture_and_distinct_ordered_publication_have_short_TTL(self):
        config, inspected, captured, binding, controller, ui = fixture()
        capture = request.build("capture", config, inspected, ui=ui, controller=controller,
                                binding=binding, ui_sha="ab" * 32, now=100.1)
        self.assertEqual(capture["parameters"]["original_bits"], [0, 0x80000000, 0x3F800000, 0x3E800000])
        published = request.build("publish", config, inspected, captured, ui=ui, controller=controller,
                                  binding=binding, now=100.1)
        self.assertEqual(published["field"], "/Commands/Entries/0/Key/Values")
        self.assertEqual(published["value"], [0x3F000000, 0x80000000, 0x3F800000, 0x3E800000])
        self.assertLessEqual(published["deadline_unix_milli"] - 100100, 3000)
        self.assertNotIn("parameters", published)

    def test_stale_owner_generation_and_original_word_changes_refuse(self):
        for kind in ("stale", "owner", "generation", "original"):
            config, inspected, captured, binding, controller, ui = fixture()
            if kind == "stale":
                controller["completed_unix"] = 97
            elif kind == "owner":
                controller["target"] = dict(owner=0x24E80001, definition=0x80D547D3)
            elif kind == "generation":
                controller["generation"] = 8
            else:
                ui["expression"]["retained_words"] = [1, 0x80000000, 0x3F800000, 0x3E800000]
            with self.assertRaises(RuntimeError):
                request.build("publish", config, inspected, captured, ui=ui,
                              controller=controller, binding=binding, now=100.1)

    def test_safe_restore_needs_writtenB_and_fresh_completed_controller_not_UI_success(self):
        config, inspected, captured, binding, controller, ui = fixture()
        written = dict(status="written", result=copy.deepcopy(captured["result"]))
        written["result"]["step"] = 1
        controller["expected_revision"] = 1
        restored = request.build("restore", config, inspected, captured, written,
                                  dict(qualified=False), controller, binding, now=100.1)
        self.assertNotIn("value", restored)
        self.assertNotIn("field", restored)
        written["status"] = "publication_error_state_may_be_uncertain"
        with self.assertRaises(RuntimeError):
            request.build("restore", config, inspected, captured, written,
                          None, controller, binding, now=100.1)

    def test_actual_Go_zero_value_echo_and_uncertainty_are_distinct(self):
        config, inspected, *_ = fixture()
        asked = request.build("inspect", config, now=100)
        # Literal shape of Go's15-field request struct: no omitempty tags.
        echoed = dict(case_id="TANIKS-UI042-inspect", action="inspect", scope="activity",
                      domain="taniks_argument", expected_session_id="", catalog="shadow-thief",
                      registry=0xB4046FF3, family=2, sensor_name="sq_boss__boss", baseline_id="TANIKS-UI042-A",
                      field="", value=None, setup_state=None, parameters=None, deadline_unix_milli=102800)
        row = dict(status="observed", request=echoed, request_sha256="digest", source_digest="source",
                   binary_sha256="binary", result=inspected["result"])
        request.validate_terminal(row, asked, "digest", config)
        row["request"] = asked
        with self.assertRaisesRegex(RuntimeError, "echo"):
            request.validate_terminal(row, asked, "digest", config)
        row["request"] = echoed
        row["status"] = "publication_error_state_may_be_uncertain"
        with self.assertRaisesRegex(RuntimeError, "uncertain"):
            request.validate_terminal(row, asked, "digest", config)

    def test_complete_typed_receipt_checks_all_uncontrolled_actor_siblings(self):
        config, inspected, captured, binding, controller, ui = fixture()
        asked = request.build("publish", config, inspected, captured, ui=ui, controller=controller, binding=binding, now=100.1)
        desired = request.expected_actor(captured["result"]["actor"], request.contrast(ui["expression"]["retained_words"]), 1)
        result = copy.deepcopy(captured["result"])
        result.update(step=1, before=result["actor"], requested=desired, committed=copy.deepcopy(desired))
        row = dict(status="written", request=request.full_echo(asked), request_sha256="digest",
                   source_digest="source", binary_sha256="binary", result=result)
        request.validate_terminal(row, asked, "digest", config, captured)
        row["result"]["committed"]["Unknown05"] = 1
        with self.assertRaisesRegex(RuntimeError, "authority differs"):
            request.validate_terminal(row, asked, "digest", config, captured)

    def test_exclusive_archive_permits_exactly_one_filesystem_publication(self):
        config, inspected, *_ = fixture()
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            config["evidence"] = str(root)
            config_path = root / "config.json"
            config_path.write_text(json.dumps(config))
            args = argparse.Namespace(action="inspect", config=config_path, binding=None, controller=None, ui=None)
            replace = request.os.replace

            def server_receipt(source, target):
                replace(source, target)
                blob = target.read_bytes()
                asked = json.loads(blob)
                row = dict(status="observed", request=request.full_echo(asked),
                           request_sha256=hashlib.sha256(blob).hexdigest(), source_digest="source",
                           binary_sha256="binary", result=inspected["result"])
                (root / "probe/receipts.jsonl").write_text(json.dumps(row) + "\n")

            with mock.patch.object(request.os, "replace", side_effect=server_receipt) as publishing:
                request.send(args)
                with self.assertRaises(FileExistsError):
                    request.send(args)
                self.assertEqual(publishing.call_count, 1)


if __name__ == "__main__":
    unittest.main()
