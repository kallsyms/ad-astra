import hashlib
import json
from pathlib import Path
import struct
import subprocess
import sys
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import package_event_graph
import package_sequence_graph as sequence
import sequence_source_prepare


def words(blob, offset, *values):
    struct.pack_into(">" + "I" * len(values), blob, offset, *values)


def array(blob, field, start, schema, stride, count):
    if not count:
        words(blob, field, 0, 0)
        return
    words(blob, field, count, start - field - 20)
    words(blob, start - 20, 0x80800184, count, schema, 0, 0)
    # package.array validates the complete row span.
    if start + stride * count > len(blob):
        raise ValueError("fixture array outside resource")


def event_component():
    """Independent synthetic event fixture with separate child namespaces."""
    blob = bytearray(1024)
    words(blob, 0, len(blob), 0, 0, 52)
    root = 64
    words(blob, root - 4, 0x80800610)
    array(blob, root + 0xb0, 320, 0x80800629, 4, 1)
    array(blob, root + 0xb8, 0, 0x80800629, 4, 0)
    array(blob, root + 0xc0, 352, 0x80800629, 4, 2)
    words(blob, 320, 400 - 320)
    words(blob, 352, 512 - 352, 608 - 356)
    words(blob, 396, 0x808007b0)
    words(blob, 400, 0x811c9dc5)
    struct.pack_into(">4f", blob, 412, 3, 3, 8, 8)
    array(blob, 432, 480, 0x8080052c, 4, 2)
    words(blob, 480, 0x02000001, 0x02000000)
    for offset, schema, kind in ((512, 0x808007aa, 5), (608, 0x80801f00, 2)):
        words(blob, offset - 4, schema)
        words(blob, offset, 0x12345678)
        struct.pack_into(">4f", blob, offset + 12, .15, .15, 4, 4)
        blob[offset + 0x1c] = kind
    words(blob, 512 + 0x20, 0x87654321, 0x81234500, 0x81234501, 0x12345678,
          0xffffffff, 0xffffffff, 0x811c9dc5)
    words(blob, 608 + 0x20, 0x81234502)
    return blob, root


def localized_tags():
    root = bytearray(160)
    words(root, 0, len(root), 8, 0x80800906)
    array(root, 16, 128, 0x80800715, 12, 1)
    words(root, 128, 0x81234400)
    component, _ = event_component()
    audio = bytearray(84)
    words(audio, 0, len(audio), 0x12345678)
    bank = bytearray(96)
    words(bank, 0, len(bank))
    array(bank, 4, 80, 0x80800070, 4, 1)
    words(bank, 12, 0x81234503)
    words(bank, 80, 0x12345678)
    english = bytearray(160)
    words(english, 0, len(english))
    array(english, 36, 80, 0x80800000, 8, 1)
    words(english, 80, 16, 1)
    words(english, 100, 28)
    text = b"Synthetic subtitle."
    struct.pack_into(">H", english, 108, len(text))
    english[128:128 + len(text)] = text
    return {
        0x81234300: (0x80800734, root, "entity"),
        0x81234400: (0x80800861, component, "component"),
        0x81234500: (0x8080080a, audio, "audio"),
        0x81234501: (0x8080035a, bank, "bank"),
        0x81234502: (0x8080080a, audio, "sound"),
        0x81234503: (0x808008be, english, "english"),
    }


class SequenceGraphTests(unittest.TestCase):
    def test_controller_choice_tables_keep_masks_values_and_predicates_distinct(self):
        # Values/references independently read from Warmind80cc3b01+194.
        # The production hardware authority uses mask3; the exporter must not
        # turn either candidate ordinal into a recovered mission policy.
        blob = bytearray(320)
        base = 64
        words(blob, 0, len(blob))
        words(blob, base + 8, 0x808026b9)
        array(blob, base + 0x58, 192, 0x808030c9, 12, 1)
        words(blob, 192, 0xa26a34dd)
        array(blob, 196, 256, 0x80803180, 12, 2)
        words(blob, 256, 0x4c66e1f7, 0x82945a01, 0x3a000019,
              0x419c2c76, 0x82945a01, 0x3a000019)
        parameter, = sequence.controller_parameters(blob, base)
        self.assertEqual(parameter["name_hash"], "a26a34dd")
        self.assertEqual([row["mask_bit"] for row in parameter["choices"]], [1, 2])
        self.assertEqual([row["value_hash"] for row in parameter["choices"]],
                         ["4c66e1f7", "419c2c76"])
        self.assertEqual(parameter["choices"][0]["predicate_reference"], dict(
            key="82945a01", packed="3a000019", family=58, unknown_08=0, index=25))
        self.assertNotIn("selected_mask", parameter)
        words(blob, base + 8, 0x808028da)
        with self.assertRaisesRegex(ValueError, "not a sequence controller"):
            sequence.controller_parameters(blob, base)

    def test_exact_bank_join_is_required_and_text_is_opt_in(self):
        tags = localized_tags()
        result = sequence.export(tags, [0x81234300])
        event = result["sequences"][0]["components"][0]["events"]["one_shots"][0]
        subtitle = event["audio_subtitle_fields"][0]["subtitle"]
        self.assertTrue(subtitle["resolved"])
        self.assertEqual(subtitle["text_sha256"], hashlib.sha256(b"Synthetic subtitle.").hexdigest())
        self.assertNotIn("text", subtitle)
        result = sequence.export(tags, [0x81234300], include_text=True)
        subtitle = result["sequences"][0]["components"][0]["events"]["one_shots"][0]["audio_subtitle_fields"][0]["subtitle"]
        self.assertEqual(subtitle["text"], "Synthetic subtitle.")
        # The same identifier in another bank must not fill a missing target.
        tags[0x81234511] = tags.pop(0x81234501)
        result = sequence.export(tags, [0x81234300])
        event = result["sequences"][0]["components"][0]["events"]["one_shots"][0]
        self.assertIsNone(event["audio_subtitle_fields"][0]["subtitle"])
        self.assertEqual(result["unresolved"], [dict(resource="81234501", relations=["event_string_bank"])])

    def test_missing_hash_in_valid_bank_is_explicit(self):
        tags = localized_tags()
        words(tags[0x81234501][1], 80, 0x87654321)
        result = sequence.export(tags, [0x81234300])
        event = result["sequences"][0]["components"][0]["events"]["one_shots"][0]
        subtitle = event["audio_subtitle_fields"][0]["subtitle"]
        self.assertFalse(subtitle["resolved"])
        self.assertNotIn("text_sha256", subtitle)
        self.assertEqual(result["unresolved"], [])

    def test_visual_effect_uses_fixed_descriptor_and_preserves_unresolved_space(self):
        tags = localized_tags()
        component = tags[0x81234400][1]
        words(component, 604, 0x8080037a)
        component[608 + 0x1c] = 0
        words(component, 608 + 0x24, 0xffffffff)
        effect = bytearray(36)
        words(effect, 0, 0x81234504)
        tags[0x81234502] = (0x80801c40, effect, "effect")
        tags[0x81234504] = (0x80801a6a, struct.pack(">2I", 8, 0), "effect-program")
        result = sequence.export(tags, [0x81234300])
        event = result["sequences"][0]["components"][0]["events"]["one_shots"][1]
        self.assertEqual(event["context_resource_index"], -1)
        self.assertTrue(event["spatial_binding_unresolved"])
        self.assertEqual(event["effect_descriptor"]["program"], "81234504")
        self.assertTrue(event["effect_descriptor"]["program_semantics_unresolved"])
        tags[0x81234502] = (0x80801c40, effect[:-1], "effect")
        with self.assertRaisesRegex(ValueError, "invalid effect descriptor extent"):
            sequence.export(tags, [0x81234300])

    def test_wrong_audio_or_bank_schema_is_rejected(self):
        for target in (0x81234500, 0x81234501):
            tags = localized_tags()
            _schema, blob, name = tags[target]
            tags[target] = (0x80800734, blob, name)
            with self.subTest(target=target):
                with self.assertRaisesRegex(ValueError, "expected class"):
                    sequence.export(tags, [0x81234300])

    def test_audio_and_subtitle_dependencies_preserve_namespaces_and_timing(self):
        blob, root = event_component()
        result, edges = package_event_graph.export(blob, root)
        self.assertEqual(result["triggers"][0]["children"], [
            {"group": "one_shots", "index": 1, "unknown_01": 0},
            {"group": "one_shots", "index": 0, "unknown_01": 0}])
        self.assertEqual(result["triggers"][0]["delay_seconds"], [3, 3])
        event = result["one_shots"][0]
        self.assertAlmostEqual(event["delay_seconds"][0], .15)
        self.assertNotIn("start_seconds", event)
        self.assertTrue(event["selection_policy_unresolved"])
        self.assertEqual(event["unknown_20"], "87654321")
        self.assertEqual(event["audio_subtitle_fields"][0], dict(
            role="primary", offset=548, audio_resource="81234500",
            string_bank="81234501", string_hash="12345678"))
        self.assertEqual([(tag, role) for tag, role, _ in edges], [
            (0x81234500, "event_audio_descriptor"),
            (0x81234501, "event_string_bank"),
            (0x81234502, "event_audio_descriptor")])

    def test_wrong_dispatch_and_missing_payload_fail(self):
        blob, root = event_component()
        blob[512 + 0x1c] = 2
        with self.assertRaisesRegex(ValueError, "schema and dispatch kind"):
            package_event_graph.export(blob, root)
        blob, root = event_component()
        words(blob, 352, 1000 - 352)
        words(blob, 996, 0x808007aa)
        with self.assertRaises((ValueError, struct.error)):
            package_event_graph.export(blob, root)

    def test_missing_root_is_explicit_and_null_is_not_a_dependency(self):
        result = sequence.export({}, [0xffffffff, 0x81234567])
        self.assertEqual(result["sequences"], [])
        self.assertEqual(result["unresolved"], [dict(
            resource="81234567", relations=["sequence_root"])])
        self.assertFalse(result["includes_full_subtitle_text"])

    def test_scopes_select_their_own_definition_and_variant(self):
        definitions = [dict(component_class="808026b9",
                            sequence_definition=dict(resource_word=target))
                       for target in ("81234500", "81234501", "ffffffff")]
        scopes = [dict(map_bubble=2, binding_definition_indices=[0]),
                  dict(map_bubble=4, binding_definition_indices=[1, 2])]
        ordinary = dict(catalog="ordinary", scenario="81234444", family=5,
                        key="12345678", index=7, name="same_name",
                        scopes=scopes, binding_definitions=definitions)
        taken = dict(ordinary, catalog="taken")
        result = sequence.sequence_bindings([ordinary, taken], ["ordinary"])
        self.assertEqual([row["resource"] for row in result], ["81234500", "81234501"])
        self.assertEqual([row["scopes"] for row in result], [[scopes[0]], [scopes[1]]])

    def test_wrong_root_class_and_zero_filled_extract_rejected(self):
        blob = struct.pack(">I", 8) + b"\0" * 4
        with self.assertRaisesRegex(ValueError, "expected class"):
            sequence.export({0x81234567: (0x80800861, blob, "fixture")}, [0x81234567])
        with self.assertRaisesRegex(ValueError, "size mismatch"):
            sequence.export({0x81234567: (0x80800734, b"\0" * 16, "fixture")}, [0x81234567])

    def test_cli_rejects_malformed_roots_without_partial_output(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            for value in ("81234567", ["not-a-tag"], [123], {"123": []}):
                with self.subTest(value=value):
                    request = root / "request.json"
                    output = root / "result.json"
                    request.write_text(json.dumps(value))
                    result = subprocess.run([
                        sys.executable, str(Path(sequence.__file__)), "--tags", str(root),
                        "--roots-json", str(request), "--output", str(output)],
                        text=True, capture_output=True)
                    self.assertEqual(result.returncode, 2)
                    self.assertNotIn("Traceback", result.stderr)
                    self.assertFalse(output.exists())

    def test_prepare_checks_manifest_and_blocks_before_extraction(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            packages = root / "packages"
            packages.mkdir()
            (packages / "ps3_test_0000_0.pkg").write_bytes(b"not a package")
            manifest = root / "manifest.json"
            manifest.write_text(json.dumps(dict(
                manifest_sha256="a" * 64,
                registrations=[dict(filename="ps3_test_0000_0.pkg")])))
            meta = root / "tag_meta"
            meta.write_text("fixture; must never execute")
            args = SimpleNamespace(
                packages=packages, manifest_report=manifest, tag_meta=meta,
                library_dir=None, root=["81234300"], roots_json=None,
                bindings_inventory=None, catalog=[], include_text=False,
                output_dir=root / "output")
            with patch.object(sequence_source_prepare, "verify", return_value=dict(
                    tags=1, blocks=1, issues=[dict(expected="a", actual="b")])):
                with patch.object(sequence_source_prepare.subprocess, "run") as run:
                    with self.assertRaisesRegex(ValueError, "compressed-block verification failed"):
                        sequence_source_prepare.prepare(args)
                    run.assert_not_called()
            self.assertEqual(list((args.output_dir / "tags").iterdir()), [])
            args.output_dir = root / "other-output"
            manifest.write_text(json.dumps(dict(manifest_sha256="a" * 64, registrations=[])))
            with self.assertRaisesRegex(ValueError, "differs from manifest"):
                sequence_source_prepare.prepare(args)
            self.assertFalse(args.output_dir.exists())


if __name__ == "__main__":
    unittest.main()
