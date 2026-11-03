"""Regression for current results replacing historical actionable prose."""

import copy
import json
from pathlib import Path
import tempfile
import unittest

from build_remaining_native_consumers import actionable_summary_lines
from current_obligation_relations import annotate_case_view, load_current_obligation_relations


class ActionableSummaryTests(unittest.TestCase):
    def test_historical_links_preserve_statuses_and_distinct_open_stop_source_kind(self):
        historical = "presentation::P03-F34-wipe-timer-001"
        timer = "presentation::HardWipeState.Timer"
        marker = "presentation::SequenceSensorState.Marker"
        stop = marker + "=255"
        source = "presentation::SequenceSensorState.Source"
        route_kind = "presentation::ObjectiveWaypoint.Kind=1"
        area_kind = "presentation::ObjectiveWaypoint.Kind=8"
        actor_timer = "actors::go.bap.ObjectTimerArgument.Enabled"
        canonical_timer = "presentation::ObjectTimerArgument.Enabled"
        cases = {identifier: {"status": status, "dynamic_eligible_candidate": True}
                 for identifier, status in [(historical, "not-run"), (timer, "verified-causal"),
                                            (marker, "verified-causal"), (stop, "inconclusive"),
                                            (source, "not-run"), (route_kind, "not-run"),
                                            (area_kind, "not-run")]}
        cases[actor_timer] = {"status": "not-run", "dynamic_eligible_candidate": True}
        cases[canonical_timer] = {"status": "verified-observational"}
        old_cases = copy.deepcopy(cases)
        old_relation = {
            "case_id": historical, "canonical_case": timer,
            "relation": "historical_failed_attempt_of_same_accepted_consumer",
            "historical_status_preserved": "not-run", "no_status_transfer": True,
            "remaining": "Retain the old missing visual restoration limit.",
        }
        stop_relation = {
            "case_id": stop, "canonical_case": stop,
            "relation": "distinct_asserted_semantic_obligation_remains_open",
            "historical_status_preserved": "inconclusive", "no_status_transfer": True,
            "remaining": "Immediate caption/audio stop is still unverified.",
        }
        documents = {
            "presentation/inventory.json": {
                "fields": [{
                    "current_obligation_relation": stop_relation,
                    "prior_assessment_before415": {
                        "current_obligation_relation": copy.deepcopy(stop_relation),
                    },
                }],
                "enum_values": [],
            },
            "presentation/runtime-semantic-cases.json": {
                "cases": [{"current_obligation_relation": old_relation}],
            },
            "actors/runtime-semantic-cases.json": {"cases": []},
            "actors/inventory.json": {"fields": [{"current_obligation_relation": {
                "case_id": actor_timer, "canonical_case": canonical_timer,
                "relation": "same_declaration_and_same_prepared_timer_route_has_bounded_canonical_observation",
                "historical_status_preserved": "not-run", "no_status_transfer": True,
            }}]},
            "equipment/runtime-semantic-cases.json": {"cases": []},
            "environment/runtime-semantic-cases.json": {"cases": []},
        }
        old_documents = copy.deepcopy(documents)
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            for name, document in documents.items():
                path = root / name
                path.parent.mkdir(parents=True, exist_ok=True)
                path.write_text(json.dumps(document))
            links, inputs = load_current_obligation_relations(root, cases)
            self.assertEqual(len(inputs), 6)
            self.assertTrue(all(len(item["sha256"]) == 64 for item in inputs))

        old_view = {"case_id": historical, "status": "not-run", "classification": "lane"}
        annotated = annotate_case_view(old_view, historical, links)
        self.assertEqual(annotated["status"], "not-run")
        self.assertEqual(annotated["classification"], "lane")
        self.assertEqual(annotated["current_obligation_relation"]["canonical_master_case"]["status"],
                         "verified-causal")
        stop_view = annotate_case_view({"status": "inconclusive"}, stop, links)
        self.assertEqual(stop_view["status"], "inconclusive")
        self.assertEqual(stop_view["current_obligation_relation"]["canonical_case"], stop)
        actor_view = annotate_case_view({"status": "not-run"}, actor_timer, links)
        self.assertEqual(actor_view["status"], "not-run")
        self.assertEqual(actor_view["current_obligation_relation"]["canonical_master_case"]["status"],
                         "verified-observational")
        self.assertEqual(actor_view["current_obligation_relation"]["metadata_source"],
                         "actors/inventory.json#/fields/0")
        for identifier in (source, route_kind, area_kind):
            view = annotate_case_view({"status": "not-run"}, identifier, links)
            self.assertEqual(view, {"status": "not-run"})
        rows = [
            {"owner": "presentation", "mechanism_id": "old-timer-attempt",
             "category": "grounded_executable_contrast", "case_ids": [historical],
             "current_obligation_relations": [links[historical]],
             "next_step": "Repeat the historical failed attempt."},
            {"owner": "presentation", "mechanism_id": "actual-source-recipient",
             "category": "needs_native_consumer_re", "case_ids": [source, route_kind, area_kind],
             "next_step": "Qualify the actual Source and Kind recipient."},
            {"owner": "presentation", "mechanism_id": "distinct-marker-stop",
             "category": "needs_native_consumer_re", "case_ids": [stop],
             "current_obligation_relations": [links[stop]],
             "next_step": "Observe the immediate stop effect."},
        ]
        summary = "\n".join(actionable_summary_lines(rows, cases))
        self.assertIn("Presentation: 5 eligible unresolved cases", summary)
        self.assertNotIn("Repeat the historical failed attempt.", summary)
        self.assertIn("Qualify the actual Source and Kind recipient.", summary)
        self.assertEqual(cases, old_cases)
        self.assertEqual(documents, old_documents)
        self.assertEqual(old_view, {"case_id": historical, "status": "not-run", "classification": "lane"})

    def test_reviewed_result_replaces_stale_prerequisite_without_promoting_source_roles(self):
        dye = "equipment::sym_641f471225a8d6e8d370a0e0"
        allocator = "equipment::sym_3ec6b26e7cffdd22e0ce76ac"
        rows = [
            {"owner": "equipment", "mechanism_id": "per-instance-dye-channel-consumer",
             "category": "needs_native_consumer_re", "case_ids": [dye],
             "next_step": "Historical unresolved dye cache prerequisite."},
            {"owner": "equipment", "mechanism_id": "next-item-order-allocation-visible-consumer",
             "category": "needs_native_consumer_re", "case_ids": [allocator],
             "next_step": "Source allocator role; no new native trial."},
        ]
        cases = {
            dye: {"status": "inconclusive", "dynamic_eligible_candidate": True},
            allocator: {"status": "not-run", "dynamic_eligible_candidate": False},
        }
        original_rows = copy.deepcopy(rows)
        before = "\n".join(actionable_summary_lines(rows, cases))
        self.assertIn("Equipment: 1 eligible unresolved case (1 inconclusive)", before)
        self.assertIn("Historical unresolved dye cache prerequisite.", before)
        self.assertIn("Other cases outside live eligibility: 1.", before)

        cases[dye].update(status="verified-causal", root_review="inventory/root-result-reviews.jsonl:374",
                          remaining_witnesses=["A separate explicitly retained context"])
        accepted_cases = copy.deepcopy(cases)
        after = "\n".join(actionable_summary_lines(rows, cases))
        self.assertIn("Equipment: 0 eligible unresolved cases.", after)
        self.assertIn("Reviewed scopes available for reuse: 1 verified-causal.", after)
        self.assertIn("Explicit follow-up scopes remain on 1 reviewed case.", after)
        self.assertNotIn("Historical unresolved dye cache prerequisite.", after)
        self.assertNotIn("Source allocator role; no new native trial.", after)
        self.assertEqual(rows, original_rows)
        self.assertEqual(cases, accepted_cases)

    def test_current_rows_still_reject_duplicate_ids_missing_cases_and_status_transfer(self):
        relation = {
            "case_id": "actors::historical", "canonical_case": "actors::accepted",
            "no_status_transfer": True,
        }
        cases = {"actors::historical": {"status": "not-run"},
                 "actors::accepted": {"status": "verified-observational"}}
        original_cases = copy.deepcopy(cases)
        missing_old = dict(relation, case_id="actors::missing")
        missing_current = dict(relation, canonical_case="actors::missing")
        unsafe = dict(relation, no_status_transfer=False)
        scenarios = [
            ("duplicate current rows", [relation, copy.deepcopy(relation)]),
            ("missing historical ID", [missing_old]),
            ("missing canonical ID", [missing_current]),
            ("status transfer forbidden", [unsafe]),
        ]
        for name, relations in scenarios:
            with self.subTest(name=name), tempfile.TemporaryDirectory() as directory:
                root = Path(directory)
                documents = {
                    "presentation/inventory.json": {"fields": [], "enum_values": []},
                    "presentation/runtime-semantic-cases.json": {"cases": []},
                    "actors/inventory.json": {"fields": []},
                    "actors/runtime-semantic-cases.json": {
                        "cases": [{"current_obligation_relation": item} for item in relations],
                    },
                    "equipment/runtime-semantic-cases.json": {"cases": []},
                    "environment/runtime-semantic-cases.json": {"cases": []},
                }
                for relative, document in documents.items():
                    path = root / relative
                    path.parent.mkdir(parents=True, exist_ok=True)
                    path.write_text(json.dumps(document))
                with self.assertRaises(AssertionError) as refusal:
                    load_current_obligation_relations(root, cases)
                if name == "duplicate current rows":
                    self.assertIn("duplicate obligation metadata", str(refusal.exception))
                self.assertEqual(cases, original_cases)


if __name__ == "__main__":
    unittest.main()
