import copy
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import encounter_audio_evidence as audio
import encounter_evidence as evidence


def fixture():
    controllers = [dict(key="abc:5:1", name="wave_one", scene="hall"),
                   dict(key="abc:5:2", name="wave_two", scene="hall")]
    for row in controllers:
        row.update(media_event_path_verified=True, native_audio_transition="start",
                   media_event_path_provenance="independent fixture event/Play/media and native dispatch")
    bundle = dict(activity="test", references=[dict(reference="shared.wav", sha256="pcm-hash",
        media_id="1234", controllers=controllers), dict(reference="unsearched.wav", controllers=[])])
    peak = dict(offset_seconds=100, reference_support_seconds=[7, 12],
                query_support_seconds=[107, 112], distinct_reference_landmarks=20,
                supported_half_second_bins=8)
    report = dict(query="recording.wav", query_sha256="query-hash", query_duration_seconds=200,
        parameters=dict(hop_seconds=0.02, offset_tolerance_frames=1), references=[
            dict(reference="shared.wav", sha256="pcm-hash", duration_seconds=30,
                 reference_landmarks=50, peaks=[peak, dict(peak, offset_seconds=150,
                 query_support_seconds=[157, 162])], shuffled_time_null=[dict(peak,
                 distinct_reference_landmarks=2)]),
            dict(reference="absent.wav", sha256="absent-hash", duration_seconds=1,
                 reference_landmarks=2, peaks=[], shuffled_time_null=[])])
    reviews = dict(decisions=[dict(recording_id="A", reference="shared.wav", peak_index=0,
        status="supported", reason="distributed landmarks plus independent subtitle")],
        events=[dict(id="subtitle", recording_id="A", kind="subtitle_visibility",
                     interval_seconds=[109, 110])])
    return bundle, dict(A=report), reviews


class AudioEvidenceTests(unittest.TestCase):
    def test_identity_review_preserves_support_extrapolation_null_and_shared_controllers(self):
        bundle, matches, reviews = fixture()
        original = copy.deepcopy((bundle, matches, reviews))
        ledger = audio.build(bundle, matches, reviews)
        observed = ledger["audio_observations"][0]
        self.assertEqual(observed["identity_status"], "supported")
        self.assertEqual(len(observed["controller_candidates"]), 2)
        self.assertEqual(observed["alignment"]["extrapolated_reference_zero_seconds"], 100)
        self.assertEqual(observed["alignment"]["query_support_seconds"], [107, 112])
        self.assertIsNone(observed["audible_onset_seconds"])
        self.assertIsNone(observed["server_activation_seconds"])
        self.assertEqual(observed["nearby_event_ids"], ["subtitle"])
        self.assertEqual(observed["shuffled_time_null"][0]["distinct_reference_landmarks"], 2)
        self.assertEqual((bundle, matches, reviews), original)
        self.assertEqual([row["identity_status"] for row in ledger["audio_observations"]],
                         ["supported", "candidate", "unmatched", "unsearched"])

    def test_no_automatic_match_acceptance_from_high_score_or_null_ratio(self):
        bundle, matches, _ = fixture()
        matches["A"]["references"][0]["peaks"][0]["distinct_reference_landmarks"] = 100000
        ledger = audio.build(bundle, matches)
        self.assertEqual(ledger["audio_observations"][0]["identity_status"], "candidate")

    def test_hash_disagreement_and_nonexistent_reviews_fail_closed(self):
        bundle, matches, reviews = fixture()
        altered = copy.deepcopy(bundle)
        altered["references"][0]["sha256"] = "different-extracted-media"
        with self.assertRaisesRegex(ValueError, "hash mismatch"):
            audio.build(altered, matches, reviews)
        reviews["decisions"][0]["peak_index"] = 99
        with self.assertRaisesRegex(ValueError, "nonexistent matcher peaks"):
            audio.build(bundle, matches, reviews)

    def test_missing_package_waveform_hash_cannot_borrow_controller_or_argument_credit(self):
        bundle, matches, reviews = fixture()
        bundle["references"][0]["sha256"] = None
        ledger = audio.build(bundle, matches, reviews)
        candidate = dict(presentation_emissions=[dict(controller_key="abc:5:1", marker=0, arguments=[4])])
        row = audio.evaluate(ledger, candidate, ["abc:5:1", "abc:5:2"])["findings"][0]
        self.assertEqual(row["audible_asset_identity"]["status"], "supported")
        self.assertEqual(row["audible_asset_identity"]["package_source_verification"], "unverified_reference_waveform")
        self.assertEqual(row["controller_output"]["status"], "unknown_unverified_source_binding")
        self.assertEqual(row["controller_output"]["compatible_emissions"], [])
        self.assertEqual(row["argument_media_compatibility"], [])
        self.assertEqual(len(ledger["audio_observations"][0]["controller_candidates"]), 2)

    def test_known_native_key_does_not_match_name_only_output_or_coverage(self):
        keyed = dict(key="abc:5:1", name="wave_one", scene="hall")
        named = dict(name="wave_one", scene="hall")
        self.assertFalse(audio.controller_matches(keyed, named))
        self.assertFalse(audio.controller_matches(named, keyed))
        self.assertFalse(audio.controller_matches(dict(name="wave_one"), dict(name="wave_one")))
        ledger = audio.build(*fixture())
        candidate = dict(presentation_emissions=[dict(controller_name="wave_one", scene="hall", marker=0)])
        row = audio.evaluate(ledger, candidate, [dict(name="wave_one", scene="hall"),
                                              dict(name="wave_two", scene="hall")])["findings"][0]
        self.assertEqual(row["controller_output"]["status"], "unknown_runtime_coverage")

    def test_missing_output_requires_all_ambiguous_producers_in_trusted_coverage(self):
        ledger = audio.build(*fixture())
        candidate = dict(runtime_kind="offline_contract_driver", controller_coverage=["wave_one", "wave_two"])
        # A candidate's own coverage claim cannot establish a watched absence.
        finding = audio.evaluate(ledger, candidate)["findings"][0]
        self.assertEqual(finding["controller_output"]["status"], "unknown_runtime_coverage")
        partial = audio.evaluate(ledger, candidate, ["abc:5:1"])["findings"][0]
        self.assertEqual(partial["controller_output"]["status"], "unknown_runtime_coverage")
        complete = audio.evaluate(ledger, candidate, ["abc:5:1", "abc:5:2"])["findings"][0]
        self.assertEqual(complete["controller_output"]["status"], "missing_compatible_controller_output")

    def test_null_driver_emissions_are_an_empty_export_and_preserve_replay_observations(self):
        ledger = audio.build(*fixture())
        for candidate in ({}, dict(presentation_emissions=[]), dict(presentation_emissions=None)):
            with self.subTest(candidate=candidate):
                row = audio.evaluate(ledger, candidate, ["abc:5:1", "abc:5:2"])["findings"][0]
                self.assertEqual(row["controller_output"]["status"], "missing_compatible_controller_output")
        candidate = dict(presentation_emissions=None, observations=[dict(family=5, key="abc:5:2",
            state=dict(Marker=0, Arguments=[1]))])
        original = copy.deepcopy(candidate)
        row = audio.evaluate(ledger, candidate)["findings"][0]
        self.assertEqual(row["controller_output"]["status"], "compatible_controller_emitted")
        self.assertEqual(candidate, original)

    def test_real_runtime_emission_supports_identity_compatibility_without_causal_or_timing_credit(self):
        ledger = audio.build(*fixture())
        candidate = dict(observations=[dict(family=5, key="abc:5:2", name="wave_two", time_us=5,
                                          state=dict(Marker=0, Arguments=[1]))])
        report = audio.evaluate(ledger, candidate)
        row = report["findings"][0]
        self.assertEqual(row["controller_output"]["status"], "compatible_controller_emitted")
        self.assertTrue(row["controller_output"]["ambiguous"])
        self.assertEqual(row["timing"]["status"], "unregistered_clocks")
        self.assertEqual(row["causal_predicate"]["status"], "unresolved")
        candidate["observations"][0]["state"]["Marker"] = 255
        self.assertEqual(audio.evaluate(ledger, candidate)["findings"][0]["controller_output"]["status"],
                         "unknown_runtime_coverage")

    def test_conflicting_source_keys_cannot_borrow_matching_names(self):
        self.assertFalse(audio.controller_matches(dict(key="a:5:0", name="shared"),
                                                  dict(key="b:5:0", name="shared")))

    def test_non_sequence_family_cannot_borrow_markers_or_argument_semantics(self):
        bundle, matches, reviews = fixture()
        bundle["references"][0]["controllers"] = [dict(bundle["references"][0]["controllers"][0], key="abc:11:1")]
        ledger = audio.build(bundle, matches, reviews)
        ledger["native_argument_semantics"] = dict(controller="abc:11:1", argument_index=0,
            choices=[dict(allowed_bit=2, media_ids=["1234"])])
        for marker in (None, 0, 255):
            candidate = dict(presentation_emissions=[dict(controller_key="abc:11:1", marker=marker, arguments=[2])])
            report = audio.evaluate(ledger, candidate, ["abc:11:1"])
            row = report["findings"][0]
            self.assertEqual(row["controller_output"]["status"], "unknown_runtime_controller_semantics")
            self.assertEqual(row["controller_output"]["compatible_emissions"], [])
            self.assertEqual(len(row["controller_output"]["potential_binding_emissions"]), 1)
            self.assertEqual(row["argument_media_compatibility"], [])
            self.assertEqual(report["controller_coverage"], [dict(key="abc:11:1")])

    def test_covered_non_sequence_absence_stays_ungraded(self):
        bundle, matches, reviews = fixture()
        bundle["references"][0]["controllers"] = [dict(bundle["references"][0]["controllers"][0], key="abc:11:1")]
        ledger = audio.build(bundle, matches, reviews)
        row = audio.evaluate(ledger, dict(presentation_emissions=[]), ["abc:11:1"])["findings"][0]
        self.assertTrue(row["controller_output"]["all_candidates_in_declared_runtime_coverage"])
        self.assertEqual(row["controller_output"]["status"], "unknown_runtime_controller_semantics")

    def test_mixed_families_keep_unknown_absence_but_allow_verified_sequence_output(self):
        bundle, matches, reviews = fixture()
        bundle["references"][0]["controllers"][1]["key"] = "abc:11:2"
        ledger = audio.build(bundle, matches, reviews)
        coverage = ["abc:5:1", "abc:11:2"]
        candidate = dict(presentation_emissions=[dict(controller_key="abc:11:2", marker=0)])
        row = audio.evaluate(ledger, candidate, coverage)["findings"][0]
        self.assertEqual(row["controller_output"]["status"], "unknown_runtime_controller_semantics")
        candidate["presentation_emissions"].append(dict(controller_key="abc:5:1", marker=0))
        row = audio.evaluate(ledger, candidate, coverage)["findings"][0]
        self.assertEqual(row["controller_output"]["status"], "compatible_controller_emitted")
        self.assertEqual(len(row["controller_output"]["compatible_emissions"]), 1)

    def test_descriptor_membership_does_not_give_primary_credit_for_secondary_release_audio(self):
        bundle, matches, reviews = fixture()
        for binding in bundle["references"][0]["controllers"]:
            binding.pop("media_event_path_verified")
            binding["media_event_role_unresolved"] = True
            binding["secondary_event_id"] = "release-event"
        ledger = audio.build(bundle, matches, reviews)
        candidate = dict(presentation_emissions=[dict(controller_key="abc:5:1", marker=0, arguments=[])])
        row = audio.evaluate(ledger, candidate, ["abc:5:1", "abc:5:2"])["findings"][0]
        self.assertEqual(row["controller_output"]["status"], "possible_binding_emitted_unresolved_action_role")
        self.assertEqual(row["controller_output"]["compatible_emissions"], [])
        candidate["presentation_emissions"][0]["marker"] = 255
        row = audio.evaluate(ledger, candidate)["findings"][0]
        self.assertEqual(row["controller_output"]["status"], "possible_binding_emitted_unresolved_action_role")
        # Only an independent native dispatch+event path can qualify a stop.
        for binding in ledger["audio_observations"][0]["controller_candidates"]:
            binding.update(media_event_path_verified=True, media_event_role_unresolved=False,
                           native_audio_transition="stop")
        row = audio.evaluate(ledger, candidate)["findings"][0]
        self.assertEqual(row["controller_output"]["status"], "compatible_controller_emitted")
        candidate["presentation_emissions"][0]["marker"] = 0
        row = audio.evaluate(ledger, candidate, ["abc:5:1", "abc:5:2"])["findings"][0]
        self.assertEqual(row["controller_output"]["status"], "missing_compatible_controller_output")

    def test_native_music_bit_constraints_keep_retained_audio_and_eligibility_unknown(self):
        ledger = audio.build(*fixture())
        ledger["source_bindings"]["shared.wav"]["media_id"] = "stem-b"
        ledger["native_argument_semantics"] = dict(controller="abc:5:1", argument_index=0,
            requires_game_sync_state=dict(group_id="state-group", value_id="required-state"),
            choices=[dict(allowed_bit=2, media_ids=["stem-b"]), dict(allowed_bit=4, media_ids=["stem-c"])])
        candidate = dict(presentation_emissions=[dict(controller_key="abc:5:1", marker=0, arguments=[4])])
        row = audio.evaluate(ledger, candidate)["findings"][0]["argument_media_compatibility"][0]
        self.assertEqual(row["status"], "violated")
        self.assertEqual(row["scope"], "new_selection_only")
        self.assertEqual(row["audible_occurrence_compatibility"], "unknown")
        candidate["presentation_emissions"][0]["arguments"] = [6]
        row = audio.evaluate(ledger, candidate)["findings"][0]["argument_media_compatibility"][0]
        self.assertEqual(row["status"], "unknown")
        ledger["events"].append(dict(id="native-selection", kind="native_selection_observation"))
        context = dict(observation_id=ledger["audio_observations"][0]["id"], emission_index=0,
                       controller_key="abc:5:1", selection_occurrence_evidence_ids=["native-selection"],
                       game_sync_states={"state-group":"required-state"}, eligible_allowed_bits=[2])
        row = audio.evaluate(ledger, candidate, selection_contexts=[context])["findings"][0]["argument_media_compatibility"][0]
        self.assertEqual(row["status"], "compatible")
        context["eligible_allowed_bits"] = [2, 4]
        row = audio.evaluate(ledger, candidate, selection_contexts=[context])["findings"][0]["argument_media_compatibility"][0]
        self.assertEqual(row["status"], "violated")

    def test_query_uses_supported_landmarks_and_returns_full_source_bindings(self):
        ledger = audio.build(*fixture())
        self.assertEqual(audio.query(ledger, start=99, end=101)["audio_observations"], [])
        result = audio.query(ledger, recording="A", start=109, end=110, controller="wave_one")
        self.assertEqual(len(result["audio_observations"]), 1)
        self.assertIn("shared.wav", result["source_bindings"])
        self.assertEqual(result["events"][0]["id"], "subtitle")

    def test_source_only_strike_ledger_preserves_video_evidence_without_claiming_audio_validation(self):
        bundle, _, _ = fixture()
        reviews = dict(recordings=[dict(id="walkthrough", source_url="https://example.test/video",
                                       clock="original video seconds", game_version="unverified")],
                       events=[dict(id="arrival", recording_id="walkthrough", kind="visible_arrival",
                                    interval_seconds=[12, 13], frame_paths=["frames/12.png"])])
        ledger = audio.build(bundle, {}, reviews)
        self.assertEqual(ledger["audio_observations"], [])
        result = audio.evaluate(ledger, dict(runtime_kind="offline_contract_driver"))
        self.assertEqual(result["audible_asset_evaluation_status"], "not_evaluated_no_supported_audio")
        self.assertEqual(result["controller_output_counts"], {})
        self.assertIn("shared.wav", audio.query(ledger, controller="wave_one")["source_bindings"])
        self.assertEqual(audio.query(ledger, recording="walkthrough", start=12, end=13)["events"][0]["frame_paths"],
                         ["frames/12.png"])

    def test_capture_join_preserves_clock_namespaces_and_does_not_join_null_keys(self):
        ledger = audio.build(*fixture())
        reference = dict(origin_us=0, timeline=[dict(family=5, key="other:5:0", name="unrelated",
            time_us=1, frame=1, state=dict(marker=0), observation="authority_change")])
        combined = evidence.build(reference, {}, {}, ledger)
        self.assertEqual(len(combined["events"]), 1)
        self.assertEqual(combined["audio"]["audio_observations"][0]["alignment"]["query_support_seconds"], [107,112])
        self.assertEqual(combined["audio_controller_links"][0]["packet_event_ids"], [])

    def test_cli_records_hashes_and_never_overwrites_evidence(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            bundle, matches, reviews = fixture()
            for name, value in [("bundle", bundle), ("matches", matches["A"]), ("reviews", reviews)]:
                (root / (name + ".json")).write_text(json.dumps(value))
            command = [sys.executable, str(Path(audio.__file__)), "build", "--bundle", str(root / "bundle.json"),
                       "--matches", "A=" + str(root / "matches.json"), "--reviews", str(root / "reviews.json"),
                       "--out", str(root / "ledger.json")]
            subprocess.run(command, check=True, capture_output=True)
            ledger = json.loads((root / "ledger.json").read_text())
            self.assertEqual(len(ledger["provenance"]), 3)
            self.assertEqual(ledger["provenance"][1]["sha256"], audio.sha256(root / "matches.json"))
            self.assertNotEqual(subprocess.run(command, capture_output=True).returncode, 0)


if __name__ == "__main__":
    unittest.main()
