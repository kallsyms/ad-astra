import copy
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

FIELD_ID = "sym_" + "1" * 24
ALIAS_ID = "sym_" + "2" * 24
PYTHON_ID = "sym_" + "3" * 24


def write_json(path, value):
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(value))


def write_lines(path, rows):
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text("".join(json.dumps(row) + "\n" for row in rows))


def declaration(source_id, kind="struct_field"):
    return {
        "id": source_id,
        "kind": kind,
        "owner": "State",
        "name": "Value",
        "location": {"file": "state.go", "line": 1},
    }


class InventoryIndexTests(unittest.TestCase):
    def setUp(self):
        self.temporary = tempfile.TemporaryDirectory()
        self.addCleanup(self.temporary.cleanup)
        self.root = Path(self.temporary.name)
        for lane in INVENTORY.LANES:
            write_json(self.root / lane / "inventory.json", {})
        write_lines(self.root / "inventory/go-symbols.jsonl", [declaration(FIELD_ID)])

    def identity_case(self, **changes):
        row = {"id": "case", "ast_ids": [FIELD_ID], "claimed_meaning": "Native field hypothesis"}
        row.update(changes)
        write_json(self.root / "identity/inventory.json", {"rows": [row]})

    def test_source_and_positive_status_without_evidence_do_not_certify_case(self):
        self.identity_case(status="verified-causal")
        write_lines(self.root / "identity/ast-reconciliation.jsonl", [
            {"ast_id": FIELD_ID, "disposition": "owned_semantic"}
        ])
        declarations, cases, _, _, _, _, _ = INVENTORY.build_index(self.root)
        self.assertEqual(cases[0]["status"], "not-run")
        self.assertEqual(declarations[0]["direct_result_reviews"], [])
        self.assertIn("no attached result evidence", cases[0]["status_warning"])

    def test_canonical_runtime_case_id_keeps_one_lane_prefix(self):
        self.identity_case(id="identity::runtime.field")
        _, cases, _, _, _, _, _ = INVENTORY.build_index(self.root)
        self.assertEqual(cases[0]["case_id"], "identity::runtime.field")

    def test_executor_assignment_preserves_canonical_case_and_status(self):
        self.identity_case()
        write_lines(self.root / "inventory/runtime-executor-assignments.jsonl", [{
            "case_id": "identity::case", "canonical_owner": "identity", "executor_owner": "environment"
        }])
        _, cases, _, _, _, _, _ = INVENTORY.build_index(self.root)
        self.assertEqual(len(cases), 1)
        self.assertEqual(cases[0]["case_id"], "identity::case")
        self.assertEqual(cases[0]["canonical_owner"], "identity")
        self.assertEqual(cases[0]["runtime_executor"]["executor_owner"], "environment")
        self.assertEqual(cases[0]["status"], "not-run")

    def test_explicit_tool_source_references_retain_python_namespace_and_pending_status(self):
        group_id = "pyc_" + "4" * 24
        self.identity_case(ast_ids=[], supplement_source_ids=[group_id, PYTHON_ID])
        write_json(self.root / "inventory/tool-source-reference-index.json", {"records": {
            group_id: {"id": group_id, "namespace": "python_named_syntax_review_group"},
            PYTHON_ID: {"id": PYTHON_ID, "namespace": "python-source-supplement"},
        }})
        declarations, cases, _, _, summary, _, _ = INVENTORY.build_index(self.root)
        self.assertEqual(cases[0]["ast_ids"], [])
        self.assertEqual(cases[0]["supplement_ids"], sorted([group_id, PYTHON_ID]))
        self.assertEqual(cases[0]["unresolved_source_ids"], [])
        self.assertEqual(cases[0]["status"], "not-run")
        self.assertEqual(len(declarations), 1)
        self.assertEqual(summary["warnings"], [])

    def test_explicit_owner_label_can_link_two_children_without_promoting_either(self):
        write_json(self.root / "equipment/inventory.json", {"declarations": [
            {"id": "first", "source_review": "explicit_contract", "source_ids": [FIELD_ID]},
            {"id": "second", "source_review": "explicit_contract", "source_ids": [FIELD_ID]},
        ]})
        write_lines(self.root / "equipment/remaining-handoff-review.jsonl", [{
            "id": FIELD_ID, "classification": "lane", "semantic_case_ids": ["old.pending"]
        }])
        write_lines(self.root / "equipment/legacy-case-link-resolution-20261027.jsonl", [{
            "source_id": FIELD_ID, "historical_case_reference": "old.pending",
            "case_ids": ["equipment::first", "equipment::second"],
            "resolution": "explicit_exact_source_contract_association",
        }])
        declarations, cases, _, _, summary, _, unresolved = INVENTORY.build_index(self.root)
        self.assertEqual(unresolved, [])
        self.assertEqual(summary["source_review_case_links"]["explicit_owner_case_resolutions"], 1)
        self.assertEqual({case["status"] for case in cases}, {"not-run"})
        self.assertEqual(declarations[0]["direct_result_reviews"], [])
        self.assertEqual(declarations[0]["semantic_case_ids"], ["equipment::first", "equipment::second"])

    def test_explicit_no_scalar_label_keeps_source_classification_and_case(self):
        self.identity_case()
        write_lines(self.root / "identity/ast-reconciliation.jsonl", [{
            "ast_id": FIELD_ID, "disposition": "owned_semantic", "semantic_case_ids": ["old.selector"]
        }])
        write_lines(self.root / "identity/legacy-case-link-resolution-20261027.jsonl", [{
            "source_id": FIELD_ID, "historical_case_reference": "old.selector", "case_ids": [],
            "resolution": "no_independent_visible_token_claim", "source_contract": {"meaning": "Method dispatch selector"},
        }])
        declarations, cases, _, _, summary, _, unresolved = INVENTORY.build_index(self.root)
        self.assertEqual(unresolved, [])
        self.assertEqual(len(cases), 1)
        self.assertEqual(cases[0]["status"], "not-run")
        self.assertEqual(declarations[0]["classification"], "lane")
        self.assertEqual(summary["source_review_case_links"]["explicit_owner_case_resolutions"], 1)

    def test_narrow_root_result_does_not_prove_every_source_alias(self):
        write_lines(self.root / "inventory/go-symbols.jsonl", [
            declaration(FIELD_ID), declaration(ALIAS_ID)
        ])
        self.identity_case(ast_ids=[FIELD_ID, ALIAS_ID])
        write_lines(self.root / "inventory/root-result-reviews.jsonl", [{
            "review_id": "review", "reviewer": "root", "lane": "identity",
            "case_ids": ["identity::case"], "status": "verified-causal",
            "covered_ast_ids": [FIELD_ID], "evidence": ["trial/aba.json"],
            "acceptance_scope": "One native preview scene", "remaining_witnesses": ["world consumer"],
        }])
        declarations, cases, _, _, _, _, _ = INVENTORY.build_index(self.root)
        self.assertEqual(cases[0]["status"], "verified-causal")
        self.assertEqual(cases[0]["remaining_witnesses"], ["world consumer"])
        by_id = {row["id"]: row for row in declarations}
        self.assertEqual(len(by_id[FIELD_ID]["direct_result_reviews"]), 1)
        self.assertEqual(by_id[ALIAS_ID]["direct_result_reviews"], [])

    def test_observational_forwarder_preserves_prior_causal_endpoint(self):
        write_lines(self.root / "inventory/go-symbols.jsonl", [
            declaration(FIELD_ID), declaration(ALIAS_ID)
        ])
        self.identity_case(ast_ids=[FIELD_ID, ALIAS_ID])
        write_lines(self.root / "inventory/root-result-reviews.jsonl", [{
            "review_id": "endpoint", "reviewer": "root", "lane": "identity",
            "case_ids": ["identity::case"], "status": "verified-causal",
            "covered_source_ids": [FIELD_ID], "evidence": ["trial/endpoint.json"],
            "acceptance_scope": "Stored scalar changes the roster label",
            "remaining_witnesses": ["compact recipient"],
            "not_claimed": ["No world-cache proof"],
        }, {
            "review_id": "forwarder", "reviewer": "root", "lane": "identity",
            "case_ids": ["identity::case"], "status": "verified-observational",
            "covered_source_ids": [ALIAS_ID], "evidence": ["trial/import.json"],
            "acceptance_scope": "Import reaches the prior roster endpoint",
            "not_claimed": ["No isolated importer causality"],
        }])
        declarations, cases, _, _, _, _, _ = INVENTORY.build_index(self.root)
        case = cases[0]
        self.assertEqual(case["status"], "verified-causal")
        self.assertEqual(case["root_review"], "inventory/root-result-reviews.jsonl:1")
        self.assertEqual(case["evidence"], ["trial/endpoint.json"])
        self.assertEqual(case["remaining_witnesses"], ["compact recipient"])
        self.assertEqual(case["not_claimed"], ["No world-cache proof"])
        added = case["additional_accepted_scopes"]
        self.assertEqual(len(added), 1)
        self.assertEqual(added[0]["status"], "verified-observational")
        self.assertEqual(added[0]["covered_source_ids"], [ALIAS_ID])
        by_id = {row["id"]: row for row in declarations}
        self.assertEqual(by_id[FIELD_ID]["direct_result_reviews"], ["inventory/root-result-reviews.jsonl:1"])
        self.assertEqual(by_id[ALIAS_ID]["direct_result_reviews"], ["inventory/root-result-reviews.jsonl:2"])

    def test_explicit_root_supersession_can_replace_causal_result(self):
        self.identity_case()
        write_lines(self.root / "inventory/root-result-reviews.jsonl", [{
            "review_id": "original", "reviewer": "root", "lane": "identity",
            "case_ids": ["identity::case"], "status": "verified-causal",
            "covered_source_ids": [FIELD_ID], "evidence": ["trial/original.json"],
            "acceptance_scope": "Original causal interpretation",
        }, {
            "review_id": "correction", "reviewer": "root", "lane": "identity",
            "case_ids": ["identity::case"], "status": "verified-observational",
            "covered_source_ids": [FIELD_ID], "evidence": ["trial/correction.json"],
            "acceptance_scope": "Corrected observational association",
            "supersedes_prior_result": True,
        }])
        _, cases, _, _, _, _, _ = INVENTORY.build_index(self.root)
        self.assertEqual(cases[0]["status"], "verified-observational")
        self.assertEqual(cases[0]["root_review"], "inventory/root-result-reviews.jsonl:2")
        self.assertEqual(cases[0]["evidence"], ["trial/correction.json"])
        self.assertNotIn("additional_accepted_scopes", cases[0])

    def test_distinct_causal_recipient_retains_prior_scope_unless_superseded(self):
        write_lines(self.root / "inventory/go-symbols.jsonl", [
            declaration(FIELD_ID), declaration(ALIAS_ID)
        ])
        self.identity_case(ast_ids=[FIELD_ID, ALIAS_ID])
        for supersedes in (False, True):
            with self.subTest(supersedes=supersedes):
                write_lines(self.root / "inventory/root-result-reviews.jsonl", [{
                    "review_id": "roster", "reviewer": "root", "lane": "identity",
                    "case_ids": ["identity::case"], "status": "verified-causal",
                    "covered_source_ids": [FIELD_ID], "evidence": ["trial/roster.json"],
                    "acceptance_scope": "Stored scalar changes the roster label",
                    "not_claimed": ["No compact recipient proof"],
                }, {
                    "review_id": "compact", "reviewer": "root", "lane": "identity",
                    "case_ids": ["identity::case"], "status": "verified-causal",
                    "covered_source_ids": [ALIAS_ID], "evidence": ["trial/compact.json"],
                    "acceptance_scope": "Remote compact scalar changes its tooltip",
                    "supersedes_prior_result": supersedes,
                }])
                declarations, cases, _, _, _, _, _ = INVENTORY.build_index(self.root)
                case = cases[0]
                self.assertEqual(case["root_review"], "inventory/root-result-reviews.jsonl:2")
                self.assertEqual(case["evidence"], ["trial/compact.json"])
                if supersedes:
                    self.assertNotIn("additional_accepted_scopes", case)
                else:
                    prior = case["additional_accepted_scopes"]
                    self.assertEqual(len(prior), 1)
                    self.assertEqual(prior[0]["accepted_scope"], "Stored scalar changes the roster label")
                    self.assertEqual(prior[0]["covered_source_ids"], [FIELD_ID])
                    self.assertEqual(prior[0]["evidence"], ["trial/roster.json"])
                    self.assertEqual(prior[0]["not_claimed"], ["No compact recipient proof"])
                by_id = {row["id"]: row for row in declarations}
                self.assertEqual(by_id[FIELD_ID]["direct_result_reviews"], ["inventory/root-result-reviews.jsonl:1"])
                self.assertEqual(by_id[ALIAS_ID]["direct_result_reviews"], ["inventory/root-result-reviews.jsonl:2"])

    def test_review_id_supersession_removes_wrong_source_without_retracting_other_reviews(self):
        write_lines(self.root / "inventory/go-symbols.jsonl", [
            declaration(FIELD_ID), declaration(ALIAS_ID), declaration(PYTHON_ID)
        ])
        self.identity_case(ast_ids=[FIELD_ID, ALIAS_ID, PYTHON_ID])
        path = self.root / "inventory/root-result-reviews.jsonl"
        write_lines(path, [{
            "review_id": "wrong-source", "reviewer": "root", "lane": "identity",
            "case_ids": ["identity::case"], "status": "verified-observational",
            "covered_source_ids": [FIELD_ID], "evidence": ["trial/web.json"],
            "acceptance_scope": "Stored account name in the web selector",
        }, {
            "review_id": "other-recipient", "reviewer": "root", "lane": "identity",
            "case_ids": ["identity::case"], "status": "verified-causal",
            "covered_source_ids": [PYTHON_ID], "evidence": ["trial/native.json"],
            "acceptance_scope": "Unrelated native causal recipient",
        }, {
            "review_id": "corrected-source", "reviewer": "root", "lane": "identity",
            "case_ids": ["identity::case"], "status": "verified-observational",
            "covered_source_ids": [ALIAS_ID], "evidence": ["trial/web.json"],
            "acceptance_scope": "Stored account name in the web selector",
            "supersedes_review_ids": ["wrong-source"],
            "correction_reason": "The earlier review named the wrong frozen declaration",
        }])
        original_bytes = path.read_bytes()
        declarations, cases, _, _, _, _, _ = INVENTORY.build_index(self.root)
        self.assertEqual(path.read_bytes(), original_bytes)
        by_id = {row["id"]: row for row in declarations}
        self.assertEqual(by_id[FIELD_ID]["direct_result_reviews"], [])
        self.assertEqual(by_id[FIELD_ID]["qualified_subcase_scopes"], [])
        self.assertEqual(by_id[ALIAS_ID]["direct_result_reviews"], ["inventory/root-result-reviews.jsonl:3"])
        self.assertEqual(by_id[PYTHON_ID]["direct_result_reviews"], ["inventory/root-result-reviews.jsonl:2"])
        case = cases[0]
        self.assertEqual(case["status"], "verified-causal")
        self.assertEqual(case["root_review"], "inventory/root-result-reviews.jsonl:2")
        self.assertEqual([r["review_id"] for r in case["additional_accepted_scopes"]], ["corrected-source"])
        self.assertEqual(case["additional_accepted_scopes"][0]["status"], "verified-observational")
        history = case["superseded_root_reviews"]
        self.assertEqual(len(history), 1)
        self.assertEqual(history[0]["review_id"], "wrong-source")
        self.assertEqual(history[0]["covered_source_ids"], [FIELD_ID])
        self.assertEqual(history[0]["superseded_by_review_id"], "corrected-source")

    def test_review_id_supersession_can_withdraw_one_result(self):
        self.identity_case()
        write_lines(self.root / "inventory/root-result-reviews.jsonl", [{
            "review_id": "original", "reviewer": "root", "lane": "identity",
            "case_ids": ["identity::case"], "status": "verified-causal",
            "covered_source_ids": [FIELD_ID], "evidence": ["trial/original.json"],
        }, {
            "review_id": "withdrawal", "reviewer": "root", "lane": "identity",
            "case_ids": ["identity::case"], "status": "not-run", "covered_source_ids": [],
            "supersedes_review_ids": ["original"], "correction_reason": "The claimed recipient was not qualified",
        }])
        declarations, cases, _, _, _, _, _ = INVENTORY.build_index(self.root)
        self.assertEqual(cases[0]["status"], "not-run")
        self.assertEqual(cases[0]["root_review"], "inventory/root-result-reviews.jsonl:2")
        self.assertEqual(declarations[0]["direct_result_reviews"], [])
        self.assertEqual(declarations[0]["qualified_subcase_scopes"], [])

    def test_review_id_supersession_rejects_invalid_targets_or_authority(self):
        self.identity_case()
        original = {
            "review_id": "original", "reviewer": "root", "lane": "identity",
            "case_ids": ["identity::case"], "status": "verified-observational",
            "covered_source_ids": [FIELD_ID], "evidence": ["trial/original.json"],
        }
        correction = {
            "review_id": "correction", "reviewer": "root", "lane": "identity",
            "case_ids": ["identity::case"], "status": "verified-observational",
            "covered_source_ids": [FIELD_ID], "evidence": ["trial/correction.json"],
            "supersedes_review_ids": ["original"], "correction_reason": "Wrong attribution",
        }
        for changes in [
            {"supersedes_review_ids": "original"},
            {"supersedes_review_ids": ["missing"]},
            {"supersedes_review_ids": ["correction"]},
            {"supersedes_review_ids": ["original", "original"]},
            {"reviewer": "identity", "decision": "accepted"},
            {"case_ids": []},
            {"correction_reason": ""},
        ]:
            with self.subTest(changes=changes):
                write_lines(self.root / "inventory/root-result-reviews.jsonl", [original, {**correction, **changes}])
                with self.assertRaises(ValueError):
                    INVENTORY.build_index(self.root)
        for rows in [
            [original, {**correction, "supersedes_review_ids": ["future"]},
             {**original, "review_id": "future"}],
            [original, original, correction],
        ]:
            with self.subTest(review_ids=[row["review_id"] for row in rows]):
                write_lines(self.root / "inventory/root-result-reviews.jsonl", rows)
                with self.assertRaises(ValueError):
                    INVENTORY.build_index(self.root)

    def case_target_correction_reviews(self):
        original = {
            "review_id": "original", "reviewer": "root", "lane": "identity",
            "case_ids": ["identity::absent"], "status": "verified-causal",
            "covered_source_ids": [FIELD_ID], "evidence": ["trial/original.json"],
            "acceptance_scope": "The same exact accepted effect",
        }
        correction = {
            **original, "review_id": "correction", "case_ids": ["identity::case"],
            "supersedes_review_ids": ["original"], "correction_reason": "Wrong case address, same source and effect",
            "case_target_corrections": [{
                "review_id": "original", "from_case_ids": ["identity::absent"],
                "to_case_ids": ["identity::case"], "covered_source_ids": [FIELD_ID],
            }],
        }
        return original, correction

    def test_explicit_case_target_correction_reuses_existing_case_and_preserves_history(self):
        self.identity_case()
        original, correction = self.case_target_correction_reviews()
        path = self.root / "inventory/root-result-reviews.jsonl"
        write_lines(path, [original, correction])
        original_bytes = path.read_bytes()
        records = [{**row, "source": str(index)} for index, row in enumerate((original, correction))]
        before_records = copy.deepcopy(records)
        corrected = INVENTORY.correct_root_review_case_targets(records, {
            "identity::case": {"ast_ids": [FIELD_ID]},
        })
        self.assertEqual(records, before_records)
        self.assertEqual(corrected[0]["case_ids"], ["identity::case"])
        self.assertEqual(corrected[0]["status"], original["status"])
        self.assertEqual(corrected[0]["covered_source_ids"], original["covered_source_ids"])
        declarations, cases, _, unlinked, _, _, _ = INVENTORY.build_index(self.root)
        self.assertEqual(path.read_bytes(), original_bytes)
        self.assertEqual([row["case_id"] for row in cases], ["identity::case"])
        self.assertEqual(unlinked, [])
        self.assertEqual(cases[0]["status"], "verified-causal")
        self.assertEqual(cases[0]["root_review"], "inventory/root-result-reviews.jsonl:2")
        self.assertEqual(declarations[0]["direct_result_reviews"], ["inventory/root-result-reviews.jsonl:2"])
        history = cases[0]["superseded_root_reviews"]
        self.assertEqual(len(history), 1)
        self.assertEqual(history[0]["review_id"], "original")
        self.assertEqual(history[0]["status"], original["status"])
        self.assertEqual(history[0]["accepted_scope"], original["acceptance_scope"])
        self.assertEqual(history[0]["case_target_correction"], {
            "original_target": {"lane": "identity", "case_ids": ["identity::absent"]},
            "corrected_case_ids": ["identity::case"], "covered_source_ids": [FIELD_ID],
            "corrected_by": "inventory/root-result-reviews.jsonl:2",
            "corrected_by_review_id": "correction", "reason": correction["correction_reason"],
        })

    def test_absent_case_is_never_automatically_retargeted_by_matching_source(self):
        self.identity_case()
        original, correction = self.case_target_correction_reviews()
        path = self.root / "inventory/root-result-reviews.jsonl"
        write_lines(path, [original])
        declarations, cases, _, unlinked, _, _, _ = INVENTORY.build_index(self.root)
        self.assertEqual(len(cases), 1)
        self.assertEqual(cases[0]["status"], "not-run")
        self.assertEqual(declarations[0]["direct_result_reviews"], [])
        self.assertEqual(unlinked[0]["root_review"]["case_ids"], ["identity::absent"])
        correction.pop("case_target_corrections")
        write_lines(path, [original, correction])
        with self.assertRaisesRegex(ValueError, "cover every case"):
            INVENTORY.build_index(self.root)

    def test_case_target_correction_rejects_missing_ambiguous_and_forward_reviews(self):
        self.identity_case()
        original, correction = self.case_target_correction_reviews()
        missing = copy.deepcopy(correction)
        missing["case_target_corrections"][0]["review_id"] = "missing"
        for rows in ([original, missing], [original, original, correction],
                     [correction, original], [original, correction, correction]):
            with self.subTest(review_ids=[row["review_id"] for row in rows]):
                write_lines(self.root / "inventory/root-result-reviews.jsonl", rows)
                with self.assertRaises(ValueError):
                    INVENTORY.build_index(self.root)

    def test_case_target_correction_rejects_invalid_mapping_or_replacement(self):
        self.identity_case()
        for mapping_changes, replacement_changes in [
            ({"from_case_ids": ["identity::wrong"]}, {}),
            ({"from_case_ids": []}, {}),
            ({"from_case_ids": ["absent"]}, {}),
            ({"to_case_ids": ["identity::missing"]}, {"case_ids": ["identity::missing"]}),
            ({"to_case_ids": ["identity::case", "identity::case"]}, {}),
            ({"covered_source_ids": [ALIAS_ID]}, {}),
            ({}, {"covered_source_ids": [ALIAS_ID]}),
            ({}, {"covered_ast_ids": [ALIAS_ID]}),
            ({}, {"case_ids": []}),
            ({}, {"case_ids": ["identity::other"]}),
            ({}, {"supersedes_review_ids": []}),
            ({}, {"correction_reason": ""}),
            ({}, {"reviewer": "identity", "decision": "accepted"}),
            ({}, {"decision": "rejected"}),
            ({}, {"lane": "equipment"}),
            ({}, {"status": "verified-observational"}),
            ({}, {"acceptance_scope": "A different accepted effect"}),
        ]:
            with self.subTest(mapping=mapping_changes, replacement=replacement_changes):
                original, correction = self.case_target_correction_reviews()
                correction["case_target_corrections"][0].update(mapping_changes)
                correction.update(replacement_changes)
                write_lines(self.root / "inventory/root-result-reviews.jsonl", [original, correction])
                with self.assertRaises(ValueError):
                    INVENTORY.build_index(self.root)

    def test_case_target_correction_rejects_cross_source_destination_even_with_equal_review_sources(self):
        write_lines(self.root / "inventory/go-symbols.jsonl", [declaration(FIELD_ID), declaration(ALIAS_ID)])
        self.identity_case(ast_ids=[ALIAS_ID])
        original, correction = self.case_target_correction_reviews()
        write_lines(self.root / "inventory/root-result-reviews.jsonl", [original, correction])
        with self.assertRaisesRegex(ValueError, "unrelated source IDs"):
            INVENTORY.build_index(self.root)

    def test_case_target_correction_cannot_erase_existing_case_or_retarget_twice(self):
        self.identity_case()
        original, correction = self.case_target_correction_reviews()
        write_json(self.root / "identity/runtime-semantic-cases.json", {
            "cases": [{"id": "absent", "ast_ids": [FIELD_ID], "claimed_meaning": "Distinct live case"}],
        })
        path = self.root / "inventory/root-result-reviews.jsonl"
        write_lines(path, [original, correction])
        with self.assertRaisesRegex(ValueError, "existing live case"):
            INVENTORY.build_index(self.root)
        (self.root / "identity/runtime-semantic-cases.json").unlink()
        correction["case_target_corrections"] *= 2
        write_lines(path, [original, correction])
        with self.assertRaisesRegex(ValueError, "already corrected"):
            INVENTORY.build_index(self.root)

    def test_case_target_correction_preserves_all_original_target_spellings(self):
        self.identity_case()
        original, correction = self.case_target_correction_reviews()
        original.update({"semantic_case_ids": original["case_ids"], "case_id": "identity::absent"})
        path = self.root / "inventory/root-result-reviews.jsonl"
        write_lines(path, [original, correction])
        _, cases, _, _, _, _, _ = INVENTORY.build_index(self.root)
        history = cases[0]["superseded_root_reviews"][0]["case_target_correction"]
        self.assertEqual(history["original_target"], {
            key: original[key] for key in ("lane", "semantic_case_ids", "case_ids", "case_id")
        })
        original["case_id"] = "identity::different"
        write_lines(path, [original, correction])
        with self.assertRaisesRegex(ValueError, "unambiguous original case IDs"):
            INVENTORY.build_index(self.root)

    def test_ownership_route_requires_actual_receiving_review(self):
        write_lines(self.root / "identity/ast-reconciliation.jsonl", [{
            "ast_id": FIELD_ID, "disposition": "transferred", "target": "equipment"
        }])
        write_lines(self.root / "inventory/root-handoff-routes.jsonl", [{
            "ast_id": FIELD_ID, "from": "identity", "original_to": "equipment", "to": "actors"
        }])
        _, _, handoffs, _, _, _, _ = INVENTORY.build_index(self.root)
        self.assertEqual(handoffs[0]["to"], "actors")
        self.assertEqual(handoffs[0]["status"], "open")
        write_lines(self.root / "actors/incoming-201-review.jsonl", [{
            "ast_id": FIELD_ID, "classification": "server_bookkeeping"
        }])
        _, _, handoffs, _, _, _, _ = INVENTORY.build_index(self.root)
        self.assertEqual(handoffs[0]["status"], "closed_source_review")

    def test_refined_owner_review_supersedes_initial_label_without_erasing_it(self):
        self.identity_case()
        write_lines(self.root / "equipment/candidate-routing.jsonl", [{
            "id": FIELD_ID, "classification": "accepted"
        }])
        write_lines(self.root / "equipment/remaining-handoff-review.jsonl", [{
            "id": FIELD_ID, "classification": "nonvisual"
        }])
        declarations, _, _, _, summary, _, _ = INVENTORY.build_index(self.root)
        self.assertEqual(summary["review_conflicts"], 0)
        reviews = declarations[0]["reviews"]
        self.assertEqual(len(reviews), 2)
        self.assertEqual([review["effective"] for review in reviews], [False, True])

    def test_forwarding_cycle_remains_open(self):
        write_lines(self.root / "identity/ast-reconciliation.jsonl", [{
            "ast_id": FIELD_ID, "disposition": "transferred", "target": "equipment"
        }])
        write_lines(self.root / "equipment/remaining-handoff-review.jsonl", [{
            "id": FIELD_ID, "classification": "transferred", "target_lane": "identity"
        }])
        _, _, handoffs, _, summary, _, _ = INVENTORY.build_index(self.root)
        self.assertTrue(all(row["status"] == "open" for row in handoffs))
        self.assertEqual(summary["ownership_cycle_unique_source_ids"], 1)

    def test_supplement_namespace_is_not_counted_as_production_go(self):
        self.identity_case(ast_ids=[PYTHON_ID])
        write_json(self.root / "inventory/supplement-id-index.json", {"records": {
            PYTHON_ID: {"id": PYTHON_ID, "namespace": "python", "location": {"file": "tool.py"}}
        }})
        _, cases, _, _, summary, _, _ = INVENTORY.build_index(self.root)
        self.assertEqual(cases[0]["ast_ids"], [])
        self.assertEqual(cases[0]["supplement_ids"], [PYTHON_ID])
        self.assertEqual(summary["case_source_namespace_links"]["go_ast_unique_ids"], 0)
        self.assertEqual(summary["case_source_namespace_links"]["supplement_unique_ids"], 1)

    def test_native_resource_claim_namespace_retains_role_without_promoting_status(self):
        native_id = "pyexport_interval"
        self.identity_case(ast_ids=[], source_ids=[native_id])
        write_json(self.root / "inventory/native-resource-claim-index.json", {"records": {
            native_id: {"id": native_id, "namespace": "native-resource-export-claim",
                        "name": "interval_seconds", "visual_status": "verified-causal"}
        }})
        _, cases, _, _, summary, _, _ = INVENTORY.build_index(self.root)
        self.assertEqual(cases[0]["ast_ids"], [])
        self.assertEqual(cases[0]["supplement_ids"], [native_id])
        self.assertEqual(cases[0]["supplement_links"][0]["name"], "interval_seconds")
        self.assertEqual(cases[0]["status"], "not-run")
        self.assertEqual(summary["case_source_namespace_links"]["go_ast_unique_ids"], 0)
        self.assertEqual(summary["case_source_namespace_links"]["supplement_unique_ids"], 1)

    def test_type_definition_is_a_container_without_an_independent_live_case(self):
        write_lines(self.root / "inventory/go-symbols.jsonl", [declaration(FIELD_ID, "type_definition")])
        write_lines(self.root / "actors/ast-scope.jsonl", [{
            "ast_id": FIELD_ID, "classification": "inventoried"
        }])
        declarations, _, _, _, _, _, _ = INVENTORY.build_index(self.root)
        self.assertEqual(declarations[0]["classification"], "supporting-container")
        self.assertFalse(declarations[0]["needs_case_definition"])

    def test_case_reference_retains_content_disposition_and_does_not_extend_proof(self):
        write_lines(self.root / "inventory/go-symbols.jsonl", [declaration(FIELD_ID), declaration(ALIAS_ID)])
        self.identity_case()
        write_lines(self.root / "actors/incoming-201-review.jsonl", [{
            "ast_id": ALIAS_ID, "classification": "content_binding_pending_scope",
            "semantic_case_ids": ["identity::case"]
        }])
        declarations, cases, _, _, _, _, _ = INVENTORY.build_index(self.root)
        alias = next(row for row in declarations if row["id"] == ALIAS_ID)
        self.assertEqual(alias["classification"], "content_id")
        self.assertEqual(alias["semantic_case_ids"], ["identity::case"])
        self.assertEqual(alias["direct_inventory_case_ids"], [])
        self.assertEqual(alias["direct_result_reviews"], [])
        self.assertEqual(cases[0]["ast_ids"], [FIELD_ID])

    def test_root_source_association_does_not_promote_a_runtime_result(self):
        write_lines(self.root / "inventory/go-symbols.jsonl", [declaration(FIELD_ID), declaration(ALIAS_ID)])
        self.identity_case()
        write_lines(self.root / "inventory/root-scope-adjudications.jsonl", [{
            "source_id": ALIAS_ID, "proposed_classification": "nonvisual", "review_owner": "identity",
            "reviewer": "root", "semantic_case_ids": ["identity::case"], "dynamic_status": None
        }])
        declarations, cases, _, _, _, _, _ = INVENTORY.build_index(self.root)
        alias = next(row for row in declarations if row["id"] == ALIAS_ID)
        self.assertEqual(alias["classification"], "nonvisual")
        self.assertEqual(alias["semantic_case_ids"], ["identity::case"])
        self.assertEqual(cases[0]["status"], "not-run")
        self.assertEqual(alias["direct_result_reviews"], [])

    def test_explicit_no_claim_byte_does_not_create_a_live_obligation(self):
        self.identity_case(name="Tail", claimed_meaning="Retained final request byte;no visual semantic assigned")
        declarations, cases, _, _, _, _, _ = INVENTORY.build_index(self.root)
        self.assertFalse(cases[0]["dynamic_eligible_candidate"])
        self.assertEqual(cases[0]["classification"], "unknown")
        self.assertIn("Owner's explicit no-claim", cases[0]["dynamic_eligibility_reason"])
        self.assertEqual(declarations[0]["classification"], "unknown")

    def test_overlapping_raw_wrapper_is_separate_from_its_child_claims(self):
        self.identity_case(claimed_meaning="Retained overlapping raw request bytes;not separate gameplay state")
        declarations, cases, _, _, _, _, _ = INVENTORY.build_index(self.root)
        self.assertEqual(cases[0]["classification"], "supporting-container")
        self.assertFalse(cases[0]["dynamic_eligible_candidate"])
        self.assertEqual(declarations[0]["classification"], "supporting-container")

    def test_unknown_spelling_does_not_discard_an_explicit_consumer_hypothesis(self):
        self.identity_case(
            name="Unknown04", claimed_meaning="unresolved native offset/property",
            meaning_status="native_consumer_claimed_pending_visual",
            units="copy into waypoint Source at003a6c28; native null is separate",
        )
        _, cases, _, _, _, _, _ = INVENTORY.build_index(self.root)
        self.assertTrue(cases[0]["dynamic_eligible_candidate"])
        self.assertEqual(cases[0]["status"], "not-run")
        self.assertIn("waypoint Source", cases[0]["consumer_hypothesis"])
        self.assertEqual(cases[0]["claim_annotation_conflict"]["placeholder_claim"], "unresolved native offset/property")

    def test_root_can_requalify_a_previously_unknown_claim_without_visual_promotion(self):
        self.identity_case(meaning_status="unknown")
        write_lines(self.root / "inventory/root-scope-adjudications.jsonl", [{
            "source_id": FIELD_ID, "proposed_classification": "lane", "review_owner": "identity",
            "reviewer": "root", "reason": "Specific named accessor establishes a pending lifecycle claim.",
        }])
        _, cases, _, _, _, _, _ = INVENTORY.build_index(self.root)
        self.assertTrue(cases[0]["dynamic_eligible_candidate"])
        self.assertEqual(cases[0]["status"], "not-run")
        self.assertIn("Root retains", cases[0]["dynamic_eligibility_reason"])

    def test_consumer_qualified_enum_definition_does_not_inherit_external_result(self):
        self.identity_case(status="verified-causal", evidence=["identity/one-consumer.json"])
        write_json(self.root / "equipment/history-source-case-definitions.json", {"cases": [{
            "case_id": "native.history.values", "source_ids": [FIELD_ID],
            "values": [{"symbol": "KnownFalse", "value": 1}, {"symbol": "KnownTrue", "value": 3}],
            "consumer_context": {"external_case_id": "identity::case"},
        }]})
        declarations, cases, _, _, _, _, _ = INVENTORY.build_index(self.root)
        enum = next(row for row in cases if row["lane"] == "equipment")
        self.assertEqual(enum["case_id"], "equipment::native.history.values")
        self.assertEqual(enum["status"], "not-run")
        self.assertEqual(len(enum["value_claims"]), 2)
        self.assertIn(enum["case_id"], declarations[0]["semantic_case_ids"])

    def test_unnamed_encodable_values_are_retained_outside_named_enum_queue(self):
        write_json(self.root / "presentation/inventory.json", {"enum_values": [{
            "id": "Mode=5", "kind": "encoded_domain", "value": 5,
            "claimed_meaning": "unknown; codec admits value", "dynamic_result": "inconclusive",
            "evidence": ["presentation/raw-value-observation.json"],
        }, {
            "id": "Flags=8", "kind": "generic_mask_bits_requires_controller_declared_choices", "value": 8,
            "claimed_meaning": "unknown; codec admits value",
        }]})
        _, cases, _, _, _, _, _ = INVENTORY.build_index(self.root)
        self.assertTrue(all(not row["dynamic_eligible_candidate"] for row in cases))
        self.assertEqual(cases[0]["status"], "inconclusive")
        self.assertEqual(cases[0]["evidence"], ["presentation/raw-value-observation.json"])
        write_lines(self.root / "inventory/root-result-reviews.jsonl", [{
            "reviewer": "root", "lane": "presentation", "case_ids": ["presentation::Mode=5"],
            "status": "verified-causal", "evidence": ["presentation/scoped-mode5.json"],
            "acceptance_scope": "One scoped diamond suppression effect, no general mode name.",
        }])
        _, cases, _, _, _, _, _ = INVENTORY.build_index(self.root)
        self.assertTrue(cases[0]["dynamic_eligible_candidate"])
        self.assertFalse(cases[1]["dynamic_eligible_candidate"])
        self.assertIn("scoped diamond", cases[0]["accepted_claim"])

    def test_naming_revision_resolves_to_frozen_source_without_count_or_result_promotion(self):
        self.identity_case(ast_ids=[ALIAS_ID])
        write_json(self.root / "equipment/0192-rename-provenance.json", {"source_id_mapping": [{
            "old_id": FIELD_ID, "new_id": ALIAS_ID, "old_symbol": "Old.Member", "new_symbol": "Current.Member",
        }]})
        declarations, cases, _, _, summary, _, _ = INVENTORY.build_index(self.root)
        self.assertEqual(summary["production_go_declarations"], 1)
        self.assertEqual(summary["source_revision_aliases"]["current_id_aliases"], 1)
        self.assertEqual(cases[0]["ast_ids"], [FIELD_ID])
        self.assertEqual(cases[0]["unresolved_source_ids"], [])
        self.assertEqual(cases[0]["status"], "not-run")
        self.assertEqual(declarations[0]["source_revision_aliases"][0]["new_symbol"], "Current.Member")
        self.assertEqual(declarations[0]["direct_result_reviews"], [])

    def test_supporting_cross_domain_case_requires_result_sidecar_and_is_counted_once(self):
        write_json(self.root / "identity/inventory.json", {"supporting_cases": [{
            "id": "identity.fixture.discovery", "canonical_owner": "equipment",
            "source_ast_ids": [FIELD_ID], "scope": "One native primary discovery predicate",
            "receipt": "discovery.json", "root_reviewed": True,
        }]})
        _, cases, _, _, summary, _, _ = INVENTORY.build_index(self.root)
        self.assertEqual(len(cases), 1)
        self.assertEqual(cases[0]["canonical_owner"], "equipment")
        self.assertEqual(cases[0]["ast_ids"], [FIELD_ID])
        self.assertEqual(cases[0]["status"], "not-run")
        write_lines(self.root / "inventory/root-result-reviews.jsonl", [{
            "reviewer": "root", "lane": "identity", "case_ids": ["identity::identity.fixture.discovery"],
            "status": "verified-causal", "evidence": ["identity/discovery.json"],
            "covered_source_ids": [FIELD_ID], "acceptance_scope": "Primary predicate only",
        }])
        declarations, cases, _, unmatched, summary, _, _ = INVENTORY.build_index(self.root)
        self.assertEqual(summary["explicit_domain_cases"], 1)
        self.assertEqual(summary["case_statuses"], {"verified-causal": 1})
        self.assertEqual(unmatched, [])
        self.assertEqual(cases[0]["status"], "verified-causal")
        self.assertEqual(len(declarations[0]["direct_result_reviews"]), 1)

    def test_exact_case_id_resolves_after_cross_owner_handoff_without_result_promotion(self):
        self.identity_case(id="identity.level")
        write_lines(self.root / "equipment/remaining-handoff-review.jsonl", [{
            "id": FIELD_ID, "classification": "transferred", "target_lane": "identity",
            "semantic_case_ids": ["identity.level"],
        }])
        _, cases, _, _, summary, _, unresolved = INVENTORY.build_index(self.root)
        self.assertEqual(unresolved, [])
        self.assertEqual(summary["source_review_case_links"]["resolved"], 1)
        self.assertEqual(cases[0]["status"], "not-run")
        self.assertEqual(cases[0]["source_review_aliases"][0]["case_id"], "identity::identity.level")

    def test_ambiguous_cross_lane_short_case_id_stays_unresolved(self):
        self.identity_case(id="shared-label")
        write_json(self.root / "actors/inventory.json", {"fields": [{"id": "shared-label"}]})
        write_lines(self.root / "equipment/remaining-handoff-review.jsonl", [{
            "id": FIELD_ID, "classification": "transferred", "target_lane": "identity",
            "semantic_case_ids": ["shared-label"],
        }])
        _, _, _, _, _, _, unresolved = INVENTORY.build_index(self.root)
        self.assertEqual(len(unresolved), 1)

    def test_old_label_joins_one_exact_source_case_without_promoting_result(self):
        self.identity_case(id="current-field")
        write_lines(self.root / "equipment/remaining-handoff-review.jsonl", [{
            "id": FIELD_ID, "classification": "transferred", "target_lane": "identity",
            "semantic_case_ids": ["identity.pending.old-field"],
        }])
        declarations, cases, _, _, summary, _, unresolved = INVENTORY.build_index(self.root)
        self.assertEqual(unresolved, [])
        self.assertEqual(summary["source_review_case_links"]["exact_source_case_resolutions"], 1)
        self.assertEqual(cases[0]["status"], "not-run")
        resolution = declarations[0]["source_case_label_resolutions"][0]
        self.assertEqual(resolution["case_reference"], "identity.pending.old-field")
        self.assertEqual(resolution["case_id"], "identity::current-field")
        self.assertEqual(declarations[0]["reviews"][0]["semantic_case_ids"], ["identity.pending.old-field"])

    def test_root_scope_without_lane_owner_keeps_coordinator_and_case_scope_separate(self):
        self.identity_case(id="native-leaf")
        write_lines(self.root / "inventory/root-scope-adjudications.jsonl", [{
            "reviewer": "root", "source_id": FIELD_ID, "proposed_classification": "lane",
            "semantic_case_ids": ["identity::native-leaf"], "reason": "Exact source association only",
        }])
        declarations, cases, _, _, summary, _, unresolved = INVENTORY.build_index(self.root)
        self.assertEqual(unresolved, [])
        self.assertEqual(declarations[0]["root_scope_adjudication"]["review_owner"], "root")
        self.assertEqual(cases[0]["status"], "not-run")
        self.assertEqual(cases[0]["canonical_owner"], "identity")
        self.assertEqual(summary["source_review_case_links"]["resolved"], 1)

    def test_old_label_cannot_choose_between_two_consumers_of_one_source(self):
        self.identity_case(id="self-view")
        write_json(self.root / "presentation/inventory.json", {"fields": [{
            "id": "remote-view", "ast_ids": [FIELD_ID], "claim": "Different native remote consumer",
        }]})
        write_lines(self.root / "equipment/remaining-handoff-review.jsonl", [{
            "id": FIELD_ID, "classification": "transferred", "target_lane": "identity",
            "semantic_case_ids": ["pending.old-view"],
        }])
        _, _, _, _, summary, _, unresolved = INVENTORY.build_index(self.root)
        self.assertEqual(len(unresolved), 1)
        self.assertEqual(summary["source_review_case_links"]["exact_source_case_resolutions"], 0)

    def test_same_field_spelling_on_another_source_cannot_resolve_old_label(self):
        write_lines(self.root / "inventory/go-symbols.jsonl", [
            declaration(FIELD_ID), declaration(ALIAS_ID),
        ])
        self.identity_case(id="different-source", ast_ids=[ALIAS_ID])
        write_lines(self.root / "equipment/remaining-handoff-review.jsonl", [{
            "id": FIELD_ID, "classification": "transferred", "target_lane": "identity",
            "semantic_case_ids": ["pending.old-view"],
        }])
        _, _, _, _, summary, _, unresolved = INVENTORY.build_index(self.root)
        self.assertEqual(len(unresolved), 1)
        self.assertEqual(summary["source_review_case_links"]["exact_source_case_resolutions"], 0)

    def test_source_consumer_group_links_members_without_creating_or_certifying_case(self):
        write_json(self.root / "environment/inventory.json", {"production_fields": [{
            "id": "field.Valid", "ast_ids": [FIELD_ID], "claim": "Unresolved named validity input",
        }]})
        write_json(self.root / "environment/container-case-proposals.json", {
            "root_review": {"scope": "Source associations only; named validity meaning remains open"},
            "case_definitions": [{"case_definition": "environment::proposal.validity",
                "fields": [{"semantic_id": "field.Valid", "ast_id": FIELD_ID}],
                "gap": "Native validity consumer unresolved"}],
        })
        declarations, cases, _, _, summary, _, _ = INVENTORY.build_index(self.root)
        self.assertEqual(len(cases), 1)
        self.assertEqual(cases[0]["status"], "not-run")
        self.assertEqual(cases[0]["classification"], "lane")
        self.assertEqual(summary["source_consumer_groups"]["groups"], 1)
        self.assertEqual(declarations[0]["source_consumer_groups"][0]["remaining_gap"], "Native validity consumer unresolved")

    def test_reviewed_nonvisual_scope_closes_stale_pending_label_without_inventing_case(self):
        write_lines(self.root / "equipment/remaining-handoff-review.jsonl", [{
            "id": FIELD_ID, "classification": "nonvisual", "semantic_case_ids": ["pending.old-view"],
        }])
        declarations, cases, _, _, summary, _, unresolved = INVENTORY.build_index(self.root)
        self.assertEqual(cases, [])
        self.assertEqual(unresolved, [])
        self.assertEqual(summary["source_review_case_links"]["reviewed_scope_resolutions"], 1)
        self.assertEqual(declarations[0]["source_case_label_resolutions"][0]["case_reference"], "pending.old-view")
        self.assertEqual(declarations[0]["reviews"][0]["semantic_case_ids"], ["pending.old-view"])

    def test_exact_http_output_scope_does_not_exclude_api_mutation_input(self):
        location = {"file": "api.go", "line": 1}
        write_json(self.root / "equipment/inventory.json", {"supplement": [{
            "id": "output", "kind": "json_property_occurrence", "visual_scope": "external_display",
            "location": location,
        }, {"id": "input", "kind": "struct_field", "visual_scope": "external_display", "location": location}]})
        write_json(self.root / "inventory/go-file-coverage.json", [{"path": "api.go", "sha256": "frozen"}])
        write_lines(self.root / "inventory/external-display-source-boundary.jsonl", [{
            "case_id": "equipment::" + name, "location": location, "source_sha256": "frozen",
        } for name in ["output", "input"]])
        _, cases, _, _, summary, _, _ = INVENTORY.build_index(self.root)
        by_id = {row["inventory_id"]: row for row in cases}
        self.assertEqual(by_id["output"]["classification"], "external_domain")
        self.assertFalse(by_id["output"]["dynamic_eligible_candidate"])
        self.assertEqual(by_id["input"]["classification"], "lane")
        self.assertTrue(by_id["input"]["dynamic_eligible_candidate"])
        self.assertIn("External output boundary does not match", summary["warnings"][0])

    def test_raw_statistic_indices_do_not_multiply_named_semantic_trials(self):
        write_json(self.root / "presentation/inventory.json", {"statistic_slots": [{
            "id": "Statistics[1]", "slot": 1, "claimed_meaning": "unrecovered statistic meaning",
        }, {"id": "Statistics[10]", "slot": 10, "claimed_meaning": "primary kills"}]})
        _, cases, _, _, _, _, _ = INVENTORY.build_index(self.root)
        self.assertFalse(cases[0]["dynamic_eligible_candidate"])
        self.assertEqual(cases[0]["classification"], "unknown")
        self.assertTrue(cases[1]["dynamic_eligible_candidate"])

    def test_exact_enum_field_binding_preserves_raw_unknownness_and_independent_status(self):
        write_json(self.root / "presentation/inventory.json", {
            "fields": [{"id": "Model.Mode", "ast_id": FIELD_ID, "contract": "P01"}],
            "enum_values": [{"id": "Model.Mode=7", "field": "Model.Mode", "value": 7,
                             "kind": "encoded_domain", "claimed_meaning": "unknown; codec admits value"},
                            {"id": "Model.Mode=0", "field": "Model.Mode", "value": 0,
                             "claimed_meaning": "Named concrete selector"}],
        })
        write_lines(self.root / "inventory/root-scope-adjudications.jsonl", [{
            "source_id": FIELD_ID, "proposed_classification": "lane", "review_owner": "presentation",
            "reviewer": "root", "reason": "Keep the named field claim open",
        }])
        _, cases, _, _, _, _, _ = INVENTORY.build_index(self.root)
        by_id = {row["inventory_id"]: row for row in cases}
        raw = by_id["Model.Mode=7"]
        self.assertEqual(raw["ast_ids"], [FIELD_ID])
        self.assertEqual(raw["scenario"], "P01")
        self.assertFalse(raw["dynamic_eligible_candidate"])
        self.assertTrue(by_id["Model.Mode=0"]["dynamic_eligible_candidate"])
        self.assertTrue(all(row["status"] == "not-run" for row in cases))


if __name__ == "__main__":
    unittest.main()
