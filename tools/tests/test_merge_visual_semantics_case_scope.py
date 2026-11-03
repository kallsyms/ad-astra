import copy
import hashlib
import importlib.util
import json
from pathlib import Path
import tempfile
import unittest


SPEC = importlib.util.spec_from_file_location(
    "visual_inventory", Path(__file__).parents[1] / "merge_visual_semantics_inventory.py"
)
INVENTORY = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(INVENTORY)

SOURCE_IDS = ["sym_" + digit * 24 for digit in "123"]
LEDGER = "inventory/root-case-scope-adjudications.jsonl"


class RootCaseScopeTests(unittest.TestCase):
    def setUp(self):
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        self.root = Path(temporary.name)
        for lane in INVENTORY.LANES:
            self.write_json(lane + "/inventory.json", {})
        self.write_lines("inventory/go-symbols.jsonl", [
            {"id": source_id, "kind": "struct_field", "owner": "State", "name": "Value",
             "location": {"file": "state.go", "line": index + 1}}
            for index, source_id in enumerate(SOURCE_IDS)
        ])
        self.write_lines("inventory/root-scope-adjudications.jsonl", [
            {"reviewer": "root", "source_id": source_id, "proposed_classification": "lane"}
            for source_id in SOURCE_IDS
        ])
        self.write_json("environment/inventory.json", {"production_fields": [
            {"id": "canonical", "ast_ids": SOURCE_IDS, "claim": "Current native role"},
            {"id": "independent-consumer", "ast_ids": SOURCE_IDS,
             "claim": "Another unresolved gameplay recipient"},
        ]})
        self.historical = {
            "id": "environment::runtime.old-hypothesis", "source_ids": SOURCE_IDS,
            "claim": "Obsolete additional effect hypothesis", "runtime_status": "inconclusive",
            "evidence": ["environment/old-original.json"],
        }
        self.write_json("environment/runtime-semantic-cases.json", {"cases": [self.historical]})
        self.write_lines("inventory/root-result-reviews.jsonl", [{
            "review_id": "canonical-result", "reviewer": "root", "decision": "accepted",
            "case_id": "environment::canonical", "covered_source_ids": SOURCE_IDS,
            "status": "verified-causal", "evidence": ["environment/canonical-result.json"],
            "acceptance_scope": "Only the actual native recipient, not the old hypothesis",
        }])

    def write_json(self, name, value):
        path = self.root / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(json.dumps(value))

    def write_lines(self, name, records):
        path = self.root / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text("".join(json.dumps(record) + "\n" for record in records))

    def record(self, **changes):
        record = {
            "review_id": "root-old-hypothesis-scope", "reviewer": "root", "decision": "accepted",
            "case_id": self.historical["id"], "covered_source_ids": SOURCE_IDS,
            "proposed_classification": "supporting-historical-diagnostic",
            "reason": "The earlier hypothesis is outside the current named semantic claim.",
            "evidence": ["environment/exact-historical-scope-review.json"],
            "no_status_transfer": True,
        }
        record.update(changes)
        return record

    def test_explicit_scope_preserves_history_canonical_siblings_and_source_scopes(self):
        baseline = INVENTORY.build_index(self.root)
        before_cases = {case["case_id"]: case for case in baseline[1]}
        self.write_lines(LEDGER, [self.record()])
        after = INVENTORY.build_index(self.root)
        after_cases = {case["case_id"]: case for case in after[1]}

        self.assertEqual(set(before_cases), set(after_cases))
        for case_id in ("environment::canonical", "environment::independent-consumer"):
            self.assertEqual(after_cases[case_id], before_cases[case_id])
        historical = after_cases[self.historical["id"]]
        self.assertEqual(historical["classification"], "supporting-historical-diagnostic")
        self.assertFalse(historical["dynamic_eligible_candidate"])
        self.assertEqual(historical["status"], "inconclusive")
        self.assertEqual(historical["prior_case_scope"], {
            key: before_cases[self.historical["id"]][key] for key in (
                "classification", "dynamic_eligible_candidate", "dynamic_eligibility_reason"
            )
        })
        self.assertEqual(historical["case_scope_adjudication"], {
            **self.record(), "source": LEDGER + ":1"
        })
        changed_keys = {"classification", "dynamic_eligible_candidate", "dynamic_eligibility_reason",
                        "prior_case_scope", "case_scope_adjudication"}
        self.assertEqual(
            {key: value for key, value in historical.items() if key not in changed_keys},
            {key: value for key, value in before_cases[self.historical["id"]].items()
             if key not in changed_keys},
        )
        self.assertEqual(after[0], baseline[0])
        self.assertEqual(after[2:4], baseline[2:4])
        inputs = {item["path"]: item for item in after[5]}
        data = (self.root / LEDGER).read_bytes()
        self.assertEqual(inputs[LEDGER], {
            "path": LEDGER, "sha256": hashlib.sha256(data).hexdigest(), "bytes": len(data)
        })

    def test_positive_canonical_case_does_not_infer_historical_scope(self):
        _, cases, _, _, _, sources, _ = INVENTORY.build_index(self.root)
        by_id = {case["case_id"]: case for case in cases}
        self.assertEqual(by_id["environment::canonical"]["status"], "verified-causal")
        historical = by_id[self.historical["id"]]
        self.assertEqual(historical["status"], "inconclusive")
        self.assertEqual(historical["classification"], "lane")
        self.assertTrue(historical["dynamic_eligible_candidate"])
        self.assertNotIn("case_scope_adjudication", historical)
        self.assertNotIn(LEDGER, {item["path"] for item in sources})

    def test_explicit_empty_sources_cover_only_an_existing_manual_unbound_case(self):
        case_id = "presentation::Statistics[20]"
        self.write_json("presentation/inventory.json", {"statistic_slots": [{
            "id": "Statistics[20]", "ast_ids": [], "source_ids": [],
            "claimed_meaning": "Manual historical slot hypothesis", "runtime_status": "inconclusive",
            "evidence": ["presentation/historical-slot.json"],
        }]})
        before = INVENTORY.build_index(self.root)
        original = {case["case_id"]: case for case in before[1]}
        self.assertEqual(original[case_id]["ast_ids"], [])
        self.assertEqual(original[case_id]["source_reference_ids"], [])
        self.write_lines(LEDGER, [self.record(case_id=case_id, covered_source_ids=[])])
        after = INVENTORY.build_index(self.root)
        current = {case["case_id"]: case for case in after[1]}
        manual = current[case_id]
        self.assertFalse(manual["dynamic_eligible_candidate"])
        self.assertEqual(manual["classification"], "supporting-historical-diagnostic")
        self.assertEqual(manual["ast_ids"], [])
        self.assertEqual(manual["source_reference_ids"], [])
        self.assertEqual(manual["status"], original[case_id]["status"])
        self.assertEqual(manual["evidence"], original[case_id]["evidence"])
        for key in original.keys() - {case_id}:
            self.assertEqual(current[key], original[key])
        self.assertEqual(after[0], before[0])
        for invalid in ([SOURCE_IDS[0]], SOURCE_IDS[0], None, [SOURCE_IDS[0], SOURCE_IDS[0]]):
            with self.subTest(invalid=invalid):
                self.write_lines(LEDGER, [self.record(case_id=case_id, covered_source_ids=invalid)])
                with self.assertRaisesRegex(ValueError, "Case scope"):
                    INVENTORY.build_index(self.root)
        self.write_json("presentation/inventory.json", {"statistic_slots": [{
            "id": "Statistics[20]", "source_ids": ["sym_" + "4" * 24],
            "claimed_meaning": "Unresolved source is not an unbound manual slot",
        }]})
        self.write_lines(LEDGER, [self.record(case_id=case_id, covered_source_ids=[])])
        with self.assertRaisesRegex(ValueError, "unresolved source IDs"):
            INVENTORY.build_index(self.root)

    def test_rejects_missing_or_nonexact_case(self):
        for case_id in ("environment::missing", "runtime.old-hypothesis", "old-hypothesis"):
            with self.subTest(case_id=case_id):
                self.write_lines(LEDGER, [self.record(case_id=case_id)])
                with self.assertRaisesRegex(ValueError, "existing case_id"):
                    INVENTORY.build_index(self.root)

    def test_rejects_missing_foreign_partial_extra_or_duplicate_sources(self):
        source_sets = [[], [SOURCE_IDS[0]], SOURCE_IDS[:2],
                       ["sym_" + "4" * 24] + SOURCE_IDS[1:],
                       SOURCE_IDS + ["sym_" + "4" * 24], SOURCE_IDS + [SOURCE_IDS[0]]]
        for sources in source_sets:
            with self.subTest(sources=sources):
                self.write_lines(LEDGER, [self.record(covered_source_ids=sources)])
                with self.assertRaisesRegex(ValueError, "Case scope"):
                    INVENTORY.build_index(self.root)

    def test_rejects_ambiguous_duplicate_case_definition(self):
        self.write_json("environment/runtime-semantic-cases.json", {
            "cases": [self.historical, copy.deepcopy(self.historical)]
        })
        self.write_lines(LEDGER, [self.record()])
        with self.assertRaisesRegex(ValueError, "unambiguous existing case_id"):
            INVENTORY.build_index(self.root)

    def test_rejects_duplicate_review_or_case_without_partial_application(self):
        cases = {case["case_id"]: case for case in INVENTORY.build_index(self.root)[1]}
        original = copy.deepcopy(cases)
        second_records = [
            self.record(case_id="environment::independent-consumer"),
            self.record(review_id="second-review-same-case"),
        ]
        for second in second_records:
            with self.subTest(second=second):
                with self.assertRaisesRegex(ValueError, "unique|unambiguous"):
                    INVENTORY.apply_root_case_scope_adjudications([self.record(), second], cases)
                self.assertEqual(cases, original)

    def test_rejects_nonroot_unaccepted_promoting_or_result_records(self):
        invalid = [
            {"reviewer": "environment"}, {"decision": "proposed"}, {"no_status_transfer": False},
            {"proposed_classification": "lane"}, {"proposed_classification": "verified-causal"},
            {"proposed_classification": "unrecognized"}, {"proposed_classification": "supporting-"},
            {"status": "verified-causal"}, {"accepted_status": "verified-observational"},
            {"runtime_status": "not-run"}, {"semantic_case_ids": [self.historical["id"]]},
            {"review_id": ""}, {"reason": ""}, {"evidence": []}, {"evidence": [""]},
        ]
        for changes in invalid:
            with self.subTest(changes=changes):
                self.write_lines(LEDGER, [self.record(**changes)])
                with self.assertRaisesRegex(ValueError, "Case scope"):
                    INVENTORY.build_index(self.root)

    def test_requires_all_explicit_record_fields(self):
        for field in self.record():
            with self.subTest(missing=field):
                record = self.record()
                record.pop(field)
                self.write_lines(LEDGER, [record])
                with self.assertRaisesRegex(ValueError, "scope-only root record"):
                    INVENTORY.build_index(self.root)


if __name__ == "__main__":
    unittest.main()
