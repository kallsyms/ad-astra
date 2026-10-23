import copy
import hashlib
import json
from pathlib import Path
import struct
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import package_audio_bundle as audio
import package_audio_prepare


def source_fixture():
    descriptor = dict(
        resource="80d00abc", identifier="708e0904", unknown_08="811c9dc5",
        payload_reference_words_unresolved=[dict(offset=28, word="80d060cc"),
                                            dict(offset=32, word="80d060cb")],
        payload_array_words_unresolved=["80d060cd"])
    graph = dict(sources={"80d00abc": dict(sha256="descriptor-source-hash")}, sequences=[dict(
        resource="80d00a77", components=[dict(resource="80d00a9c", events=dict(
            triggers=[dict(index=0, delay_seconds=[2, 2], children=[dict(group="one_shots", index=0)])],
            sustained=[], one_shots=[dict(index=0, delay_seconds=[0.15, 0.15],
                duration_seconds=[4, 4], audio_subtitle_fields=[dict(role="primary", audio_descriptor=descriptor,
                    subtitle=dict(hash="708e0904", text="Fixture subtitle.", text_sha256="text-digest"))])]))])])
    inventory = []
    for index in (20, 21):
        inventory.append(dict(catalog="fixture", scenario="80d00058", key="3d68033c", family=5,
            index=index, name="shared_line_" + str(index), scopes=[dict(binding_definition_indices=[0], map_bubble=index)],
            binding_definitions=[dict(component_class="808026b9", config_tag="80d0bb86",
                                     sequence_definition=dict(resource_word="80d00a77"))]))
    return graph, inventory


class AudioBundleTests(unittest.TestCase):
    def test_shared_media_keeps_both_controllers_and_authored_namespace(self):
        graph, inventory = source_fixture()
        result = audio.build_bundle(graph, inventory, ["fixture"])
        self.assertEqual(len(result["references"]), 1)
        self.assertEqual([row["key"] for row in result["references"][0]["controllers"]],
                         ["3d68033c:5:20", "3d68033c:5:21"])
        events = result["controllers"][0]["components"][0]["events"]
        self.assertEqual(events["triggers"][0]["children"], [dict(group="one_shots", index=0)])
        self.assertEqual(events["one_shots"][0]["delay_seconds"], [0.15, 0.15])
        subtitle = result["references"][0]["controllers"][0]["subtitle"]
        self.assertNotIn("text", subtitle)
        self.assertEqual(subtitle["text_sha256"], "text-digest")
        self.assertEqual(graph["sequences"][0]["components"][0]["events"]["one_shots"][0]
                         ["audio_subtitle_fields"][0]["subtitle"]["text"], "Fixture subtitle.")

    def test_source_definitions_merge_without_losing_scopes(self):
        graph, inventory = source_fixture()
        row = inventory[0]
        row["binding_definitions"].append(copy.deepcopy(row["binding_definitions"][0]))
        row["binding_definitions"][1]["config_tag"] = "80d0bb87"
        row["scopes"].append(dict(binding_definition_indices=[1], map_bubble=99))
        result = audio.build_bundle(graph, inventory, ["fixture"])
        self.assertEqual(len(result["controllers"]), 2)
        self.assertEqual(len(result["controllers"][0]["source_definitions"]), 2)
        self.assertEqual({row["map_bubble"] for row in result["controllers"][0]["scopes"]}, {20, 99})
        self.assertEqual(len(result["references"][0]["controllers"]), 2)

    def test_real_profile_bank_header_media_id_and_wav_digest_join(self):
        # Header values and media ID independently retained by the October21
        # Ghost MS05_0190_gho extraction, with a minimal synthetic payload body.
        graph, inventory = source_fixture()
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            header = b"BKHD" + struct.pack(">4I", 24, 89, 0x708e0904, 0)
            (root / "80d060cb_ref-708e0904_type-00_subtype-14.bin").write_bytes(header)
            (root / "80d060cd_ref-19e02a44_type-08_subtype-15.bin").write_bytes(b"RIFXfixture")
            wav = root / "434121284.wav"
            wav.write_bytes(b"decoded-fixture-wav")
            result = audio.build_bundle(graph, inventory, ["fixture"], tags=audio.tag_index([root]), wav_dir=root)
            reference = result["references"][0]
            self.assertEqual(reference["reference"], "434121284.wav")
            self.assertEqual(reference["media_id"], "19e02a44")
            self.assertEqual(reference["sha256"], hashlib.sha256(wav.read_bytes()).hexdigest())
            self.assertEqual(result["descriptors"][0]["bank"]["bank_version"], 89)
            self.assertEqual(result["coverage"]["decoded"], 1)

    def test_conflicting_payload_revisions_rejected(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            for index, data in enumerate((b"RIFXone", b"RIFXtwo")):
                (root / f"80d060cd_ref-19e02a44_variant-{index}.bin").write_bytes(data)
            with self.assertRaisesRegex(ValueError, "conflicting payload"):
                audio.tag_index([root])

    def test_verified_waveform_aliases_merge_with_all_source_tags_and_users(self):
        graph, inventory = source_fixture()
        descriptor = graph["sequences"][0]["components"][0]["events"]["one_shots"][0]["audio_subtitle_fields"][0]["audio_descriptor"]
        descriptor["payload_array_words_unresolved"].append("80d060ce")
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            for tag in ("80d060cd", "80d060ce"):
                (root / f"{tag}_ref-19e02a44_type-08_subtype-15.bin").write_bytes(b"RIFXsame-stream")
            (root / "434121284.wav").write_bytes(b"same-decoded-waveform")
            result = audio.build_bundle(graph, inventory, ["fixture"], tags=audio.tag_index([root]), wav_dir=root)
            reference, = result["references"]
            self.assertEqual(reference["media_tags"], ["80d060cd", "80d060ce"])
            self.assertEqual(len(reference["payloads"]), 2)
            self.assertEqual(len(reference["controllers"]), 4)
            self.assertEqual({row["media_tag"] for row in reference["controllers"]}, {"80d060cd", "80d060ce"})
            self.assertEqual({row["media_tag"] for row in reference["provenance"]}, {"80d060cd", "80d060ce"})
            self.assertEqual(result["coverage"]["stream_tags"], 2)
            self.assertEqual(result["coverage"]["decoded"], 1)
            self.assertEqual(result["coverage"]["decoded_stream_tags"], 2)
            conflict = copy.deepcopy(reference)
            conflict["sha256"] = "different-waveform-hash"
            with self.assertRaisesRegex(ValueError, "conflicting waveform aliases"):
                audio.merge_verified_aliases([reference, conflict])

    def test_aliases_without_decoded_waveform_hash_are_not_adopted(self):
        graph, inventory = source_fixture()
        descriptor = graph["sequences"][0]["components"][0]["events"]["one_shots"][0]["audio_subtitle_fields"][0]["audio_descriptor"]
        descriptor["payload_array_words_unresolved"].append("80d060ce")
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            for tag in ("80d060cd", "80d060ce"):
                (root / f"{tag}_ref-19e02a44_type-08_subtype-15.bin").write_bytes(b"RIFXsame-stream")
            with self.assertRaisesRegex(ValueError, "unverified or conflicting waveform aliases"):
                audio.build_bundle(graph, inventory, ["fixture"], tags=audio.tag_index([root]))

    def test_bank_summary_retains_action_references_and_parser_gaps(self):
        xml = '''<root filename="fixture.bnk" version="89"><list name="listLoadedItem">
          <object name="CAkEvent"><field name="ulID" type="sid" value="42"/>
            <list name="actions"><field name="ulActionID" type="tid" value="43"/></list>
          </object><object name="CAkAction"><field name="ulID" type="sid" value="43"/>
            <field name="eActionType" type="u16" value="1027"/>
            <field name="idExt" type="tid" value="44"/>
            <skip size="24"/></object></list></root>'''
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "banks.xml"
            path.write_text(xml)
            summary, = package_audio_prepare.bank_summary(path)
        self.assertEqual(summary["objects"][0]["id"], "42")
        self.assertEqual(summary["objects"][0]["fields"][1]["value"], "43")
        self.assertEqual(summary["parser_anomalies"], [dict(size="24")])


if __name__ == "__main__":
    unittest.main()
