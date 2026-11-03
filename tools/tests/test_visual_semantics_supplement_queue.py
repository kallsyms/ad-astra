import importlib.util
import json
from pathlib import Path
import tempfile
import unittest


SPEC = importlib.util.spec_from_file_location(
    "supplement_queue", Path(__file__).parents[1] / "build_visual_semantics_supplement_queue.py"
)
QUEUE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(QUEUE)


class SupplementQueueTests(unittest.TestCase):
    def test_pending_name_match_does_not_prove_a_javascript_consumer(self):
        candidate = {
            "id": "jsc_one", "file": "mission.js", "kind": "object_property",
            "binding": "state.deadline", "name": "deadline", "dynamic": False, "values": [],
            "occurrences": [{"id": "jsa_one", "line": 7, "lexical_ids": ["sym_original"]}],
        }
        row = QUEUE.javascript_candidate(candidate, {("mission.js", 7, "deadline"): ["pending/record"]},
                                         {"sym_original": ["presentation::clock"]})
        self.assertEqual(row["classification"], "pending_consumer_semantic_review")
        self.assertEqual(row["review_owner"], "presentation")
        self.assertNotIn("status", row)
        self.assertIn("no result propagation", row["scoped_case_source_links"][0]["scope"])

    def test_json_reader_role_and_repeated_content_keys_stay_distinct_from_live_claims(self):
        pattern = QUEUE.pointer_pattern("/controllers/*/source_hashes/80cb929b")
        self.assertEqual(pattern, "/controllers/[*]/source_hashes/{content_id}")
        raw = {"id": "json_one", "location": {"file": "content.json"}, "json_pointer_pattern": pattern,
               "kind": "content_identity_key", "name": "{content_id}", "occurrences": 100}
        row = QUEUE.json_candidate(raw, {("content.json", pattern): [{
            "reader_disposition": "source_export_metadata_not_read_by_runtime_struct", "source": "review/1"
        }]}, {})
        self.assertEqual(row["classification"], "owner_reviewed_export_metadata_nonvisual")
        self.assertEqual(row["occurrences"], 100)
        self.assertNotIn("dynamic_eligible_candidate", row)

    def test_python_groups_retain_function_context_and_all_source_occurrences(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            inventory = root / "inventory"
            (inventory / "json-expanded").mkdir(parents=True)
            (inventory / "javascript-acorn-candidates.jsonl").write_text("")
            (inventory / "json-expanded/script-schema-symbols.jsonl").write_text("")
            rows = []
            for identifier, owner, line in [("first", "read", 1), ("second", "read", 2), ("third", "write", 9)]:
                rows.append({"id": identifier, "language": "python", "kind": "dictionary_key", "owner": owner,
                             "name": "count", "location": {"file": "tool.py", "line": line, "column": 1}})
            rows.append({"id": "literal", "language": "python", "kind": "scalar_literal"})
            (inventory / "script-schema-symbols.jsonl").write_text("".join(json.dumps(row) + "\n" for row in rows))
            review = root / "review.json"
            review.write_text(json.dumps({"case_source_index": {"first": ["environment::diagnostic.count"]}}))
            output = root / "output"
            summary = QUEUE.build(inventory, review, output)
            groups = list(QUEUE.lines(output / "supplement-review-queue.jsonl"))
            self.assertEqual(len(groups), 2)
            self.assertEqual([row["occurrences"] for row in groups], [2, 1])
            self.assertEqual({item["id"] for row in groups for item in row["source_occurrences"]},
                             {"first", "second", "third"})
            self.assertEqual(summary["direct_case_source_ids_matched"], 1)
            self.assertEqual(summary["python_literal_rows_retained_in_original_census_not_independent_named_groups"],
                             {"scalar_literal": 1})

            (inventory / "script-schema-file-coverage.json").write_text(json.dumps([
                {"path": "tool.py", "sha256": "frozen-file-hash"}
            ]))
            review.write_text(json.dumps({"root_scope_adjudications": [{
                "proposal_id": "offline-file", "namespace": "python_named_syntax_review_group",
                "source_file": "tool.py", "proposed_classification": "offline_analysis_only",
                "review_owner": "infrastructure", "reviewer": "root", "review_status": "accepted-source-only",
                "source_sha256": {"tool.py": "different-revision"},
            }]}))
            summary = QUEUE.build(inventory, review, output)
            self.assertEqual(summary["root_source_review_families_applied"], 0)
            self.assertEqual(len(summary["root_source_review_hash_mismatches"]), 1)
            data = json.loads(review.read_text())
            data["root_scope_adjudications"][0]["source_sha256"]["tool.py"] = "frozen-file-hash"
            review.write_text(json.dumps(data))
            summary = QUEUE.build(inventory, review, output)
            groups = list(QUEUE.lines(output / "supplement-review-queue.jsonl"))
            self.assertEqual(summary["root_source_review_families_applied"], 1)
            self.assertTrue(all(row["classification"] == "offline_analysis_only" for row in groups))
            self.assertTrue(all("status" not in row for row in groups))

    def test_partial_ids_with_file_provenance_do_not_classify_other_bindings(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            inventory = root / "inventory"
            (inventory / "json-expanded").mkdir(parents=True)
            (inventory / "json-expanded/script-schema-symbols.jsonl").write_text("")
            (inventory / "script-schema-symbols.jsonl").write_text("")
            (inventory / "javascript-acorn-file-coverage.json").write_text(json.dumps([
                {"file": "mission.js", "sha256": "frozen"}
            ]))
            candidates = [{
                "id": identifier, "file": "mission.js", "kind": "member_property",
                "binding": binding, "name": binding.split(".")[-1], "dynamic": False, "values": [],
                "occurrences": [{"id": "occurrence-" + identifier, "line": line, "lexical_ids": []}],
            } for identifier, binding, line in [
                ("reviewed", "actor.retired", 1), ("unreviewed", "actor.bodyVitality", 2)
            ]]
            (inventory / "javascript-acorn-candidates.jsonl").write_text(
                "".join(json.dumps(row) + "\n" for row in candidates))
            review = root / "review.json"
            review.write_text(json.dumps({"root_scope_adjudications": [{
                "proposal_id": "partial", "namespace": "javascript_acorn_binding_candidate",
                "source_file": "mission.js", "source_ids": ["reviewed"],
                "proposed_classification": "source_alias", "review_owner": "actors",
                "reviewer": "root", "review_status": "accepted-source-only",
                "source_sha256": {"mission.js": "frozen"},
            }]}))
            summary = QUEUE.build(inventory, review, root / "output")
            rows = {row["id"]: row for row in QUEUE.lines(root / "output/supplement-review-queue.jsonl")}
            self.assertEqual(rows["reviewed"]["classification"], "source_alias")
            self.assertEqual(rows["unreviewed"]["classification"], "pending_consumer_semantic_review")
            self.assertNotIn("root_source_review", rows["unreviewed"])
            self.assertEqual(summary["root_source_review_families_applied"], 1)
            self.assertNotIn("status", rows["reviewed"])


if __name__ == "__main__":
    unittest.main()
