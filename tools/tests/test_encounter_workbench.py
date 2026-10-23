import copy
import json
from pathlib import Path
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import encounter_workbench as workbench

FIXTURE = Path(__file__).resolve().parents[2] / "progress_logs/2026-10-21-encounter-workbench"


class EncounterWorkbenchTests(unittest.TestCase):
    def test_retail_sparse_routing_update_preserves_positive_demand(self):
        rows = json.loads((FIXTURE / "sparse-squad-records.json").read_text())
        self.assertEqual([row["frame"] for row in rows], [58018, 58055])
        initial = workbench.squad_authority(rows[0]["record"], None)
        self.assertEqual(initial, dict(counts=[1, 1], generation=1))
        self.assertEqual(workbench.squad_authority(rows[1]["record"], initial), initial)
        # Without the preceding record there is no evidence of zero demand.
        self.assertEqual(workbench.squad_authority(rows[1]["record"], None), {})
        for bits in [34, 36]:
            with self.assertRaises(ValueError):
                workbench.squad_authority(dict(rows[1]["record"], bits=bits), initial)

    def test_independent_retail_counts_and_stagger_are_preserved(self):
        reference = json.loads((FIXTURE / "retail.json").read_text())
        rows = workbench.positive_requests(reference["timeline"], reference["origin_us"])
        by_name = {event["name"]: event for events in rows.values() for event in events}
        self.assertEqual(by_name["sq_wave_2_b"]["state"]["counts"], [1, 3])
        self.assertEqual(by_name["sq_wave_3_b"]["state"]["counts"], [1, 1, 2])
        self.assertGreater(by_name["sq_miniboss"]["time_us"], by_name["sq_wave_3_b"]["time_us"])
        self.assertNotIn("sq_miniboss_backup2", by_name)

    def test_missing_extra_counts_and_censored_timing_are_distinct(self):
        def expected(key, counts, observation="authority_change"):
            return dict(key=key, name=key, family=1, time_us=2000,
                        state=dict(counts=counts, generation=1), observation=observation)
        reference = dict(origin_us=1000, timeline=[expected("counts", [2]), expected("missing", [1]),
                                                  expected("censored", [1], "first_observed_state")])
        candidate = dict(final_state={}, coverage={}, script_hash="fixture", observations=[
            dict(key=key, name=key, family=1, time_us=3000, input="original-input",
                 state=dict(DesiredMemberCounts=counts, Generation=1))
            for key, counts in [("counts", [1]), ("extra", [3]), ("censored", [1])]])
        report = workbench.compare(reference, candidate)
        self.assertEqual(report["totals"], dict(different_counts=1, missing_request=1,
                                               unobserved_request=1, matched_counts=1))
        censored = next(row for row in report["findings"] if row["key"] == "censored")
        self.assertIsNone(censored["request_time_delta_ms"])
        self.assertEqual(censored["timing_status"], "censored")
        # Repeated publication of identical state must not add spawn credit.
        repeated = copy.deepcopy(candidate)
        repeated["observations"].append(repeated["observations"][-1])
        self.assertEqual(workbench.compare(reference, repeated)["totals"], report["totals"])
        self.assertIn("retail activation predicate", report["unverified_dimensions"])
        self.assertIn("actual actor births and deaths", report["unverified_dimensions"])

    def test_html_keeps_evidence_as_data(self):
        with tempfile.TemporaryDirectory() as folder:
            path = Path(folder) / "index.html"
            workbench.render(dict(note="</script><script>malicious()</script>"), path)
            self.assertNotIn("<script>malicious()", path.read_text())

    def test_matching_counts_do_not_hide_collapsed_wave_order(self):
        expected = {"wave": [dict(name="wave", time_us=10, observation="authority_change")],
                    "boss": [dict(name="boss", time_us=20, observation="authority_change")]}
        together = {"wave": [dict(time_us=10)], "boss": [dict(time_us=10)]}
        self.assertEqual(workbench.request_ordering(expected, together)["totals"], {"collapsed": 1})
        del together["boss"]
        self.assertEqual(workbench.request_ordering(expected, together)["totals"],
                         {"unresolved_missing_request": 1})

    def test_pending_demand_does_not_borrow_an_old_generation(self):
        timeline = [dict(key="squad", name="squad", family=1,
                         state=dict(counts=[1, 2, 2], generation=2))]
        state = dict(final_state=dict(squads={"squad": dict(generation=1, authorityGeneration=1,
                                                         consumedByTemplate=[1, 1, 2])}))
        pending = workbench.pending_demand(timeline, state)["squads"][0]
        self.assertFalse(pending["current_generation_feedback"])
        self.assertIsNone(pending["shortfall"])
        state["final_state"]["squads"]["squad"].update(generation=2, authorityGeneration=2)
        self.assertEqual(workbench.pending_demand(timeline, state)["squads"][0]["shortfall"], [0, 1, 0])


if __name__ == "__main__":
    unittest.main()
