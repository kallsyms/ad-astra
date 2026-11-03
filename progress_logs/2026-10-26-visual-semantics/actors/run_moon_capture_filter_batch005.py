#!/usr/bin/env python3
"""Short owned Capture.Filter control/B/A using the reviewed public batch."""
import argparse
import copy
import json
from pathlib import Path
import time

import moon_capture_public_batch as common
import moon_capture_filter_context as references
import read_moon_capture_filter as reader
import read_crota_volume_source as resources
import player_filter_source_reader as players


A = dict(key=0x25211ADD, variant=33, index=222)
B = dict(key=0x25211ADD, variant=33, index=226)


class FilterBatch(common.CaptureBatch):
    def __init__(self, *args, filter_context, character):
        super().__init__(*args)
        self.case_prefix = "CAPTURE_FILTER005"
        self.filter_context = filter_context
        self.character = character
        self.setup_written = False
        self.setup_settled = False
        self.original_B_cache = None
        self.filters_held = None
        self.candidate_held = None
        self.reference_held = None
        self.actual_team = None
        self.allowed_filters = {222}
        self.desired_filter = 222
        self.measurement_started = None

    def journal(self, name, value):
        with (self.output / name).open("a") as out:
            out.write(json.dumps(dict(time=time.time(), phase=self.phase, value=value)) + "\n")

    def read_native(self):
        before = references.observe(self.client, self.filter_context, resources.resource)
        self.journal("source-context.jsonl", dict(stage="before", context=before))
        candidate = players.read_player_candidates(self.client, self.qualification["guardian"], self.character)
        selectors = players.read_selectors(self.client)
        unready = None

        def native(index):
            for attempt in range(3):
                try:
                    return reader.read_capture(self.client, self.entry, self.held["component_handle"],
                        int(self.held["target"]["entity_handle"], 16), self.held["target"]["sensed_generation"],
                        self.held["native"]["configured_fixed"], self.qualification["defense_reset_revision"], False,
                        expected_filter=index, expected_revision=self.qualification["occurrence"])
                except reader.CaptureReadRace as error:
                    self.journal("native-read-races.jsonl", dict(attempt=attempt, sample=error.sample))
                    retry_player, retry_owner = reader.player_snapshot(self.client, self.qualification["guardian"])
                    retry_context = references.observe(self.client, self.filter_context, resources.resource)
                    retry_candidate = players.read_player_candidates(self.client, retry_owner, self.character)
                    error.sample.update(retry_player=retry_player, retry_owner=retry_owner,
                                        retry_context=retry_context, retry_candidate=retry_candidate)
                    self.journal("native-read-race-requalification.jsonl", dict(attempt=attempt, sample=error.sample))
                    if (tuple(reader.process_identity()) != tuple(self.qualification["process"]) or
                            self.client.query_string("uuid") != reader.UUID or
                            retry_owner != self.qualification["guardian"] or
                            references.held_identity(retry_context) != references.held_identity(before) or
                            retry_candidate != candidate or
                            any(retry_player[key] != self.qualification["player"][key]
                                for key in ("position", "angles", "quaternion")) or
                            self.client.read("read32", self.client.read("read32", 0x01ABC8AC) + 0x90) != 8):
                        raise common.reader.CaptureObservationRejected("owner/pose/source changed across discarded storage read", error.sample) from error
                    if attempt == 2:
                        raise common.reader.CaptureReadRace("three discarded capture storage samples", error.sample) from error
                    time.sleep(0.05)

        try:
            result = native(self.desired_filter)
        except reader.CaptureObservationUnready as error:
            # A coherent unchanged prior state is allowed while a known A/B
            # publication is applying. Reread it completely; never accept the
            # incoherent observation or suppress an identity/source rejection.
            prior = error.sample.get("native", {}).get("filter", [None, None, None])[2]
            if prior in self.allowed_filters and prior != self.desired_filter:
                try:
                    result = native(prior)
                except reader.CaptureObservationUnready as second:
                    result, unready = second.sample, second
            else:
                result, unready = error.sample, error
        except reader.CaptureObservationRejected as error:
            raise common.reader.CaptureObservationRejected(str(error), error.sample) from error
        filter_pair = None
        if self.setup_written:
            try:
                filter_pair = reader.read_filter_pair(self.client, before["entries"], resources.resource)
            except reader.CaptureObservationUnready as error:
                result["filter_pair_unready"] = error.sample
                unready = error
            except reader.CaptureObservationRejected as error:
                before_B = error.sample.get("filters", {}).get("226", {}).get("cache_words")
                if (not self.setup_settled and self.original_B_cache is not None and
                        str(error) == "F33 pair differs from fixed Include / Include-Exclude fixture" and
                        before_B == self.original_B_cache[:28]):
                    # The completed server write may precede native F33 copy.
                    # This exact observed unused-B state is setup-only; it
                    # never qualifies the B treatment or a membership claim.
                    result["unused_B_prior_cache"] = error.sample
                    unready = error
                else:
                    raise common.reader.CaptureObservationRejected(str(error), dict(result, filter_pair=error.sample)) from error
        after_candidate = players.read_player_candidates(self.client, self.qualification["guardian"], self.character)
        after = references.observe(self.client, self.filter_context, resources.resource)
        result.update(filter_references_before=before, filter_references_after=after,
                      player_candidates=candidate, player_candidates_after=after_candidate,
                      predicate_selectors=selectors, filter_pair=filter_pair)
        self.journal("source-context.jsonl", dict(stage="after", context=after, candidates=after_candidate,
                                                  filter_pair=filter_pair))
        if references.held_identity(before) != references.held_identity(after) or candidate != after_candidate:
            raise common.reader.CaptureObservationRejected("source reference or owned candidate changed within read", result)
        index = result["native"]["filter"][2]
        if index not in self.allowed_filters:
            raise common.reader.CaptureObservationRejected("native Filter outside this phase's allowed A/B states", result)
        identity = references.held_identity(after)
        candidate_identity = {key: candidate[key] for key in ("guardian", "candidates", "player_index")}
        if self.reference_held is None:
            self.reference_held, self.candidate_held = identity, candidate_identity
        elif identity != self.reference_held or candidate_identity != self.candidate_held:
            raise common.reader.CaptureObservationRejected("held reference or owned candidate identity changed", result)
        if self.filters_held is not None and filter_pair is not None:
            if {key: value["cache_words"] for key, value in filter_pair.items()} != self.filters_held:
                raise common.reader.CaptureObservationRejected("held A/B predicate vector changed", result)
        if self.measurement_started is not None and time.monotonic() - self.measurement_started >= 20:
            raise common.reader.CaptureObservationRejected("Filter block exceeded its measured wall bound", result)
        if unready is not None:
            raise common.reader.CaptureObservationUnready(str(unready), result)
        return result

    def request(self, phase, action, allowed, field=None, value=None):
        self.phase = phase
        before = copy.deepcopy(self.authority)
        request = dict(case_id=self.case_prefix + "-" + phase, action=action, scope="activity",
            domain="public_capture_filter", expected_session_id=self.session, catalog="moon_world",
            registry=0x25211ADD, family=4,
            sensor_name="pf_event_countdown_dropship[0].o_event_countdown_object_spawner",
            baseline_id=self.case_prefix,
            parameters=dict(occurrence=self.qualification["occurrence"],
                object_generation=self.held["target"]["sensed_generation"],
                expected_reset_revision=self.qualification["defense_reset_revision"], expected_hold_reset=False),
            deadline_unix_milli=int((time.time() + 4) * 1000))
        if field is not None:
            request.update(field=field, value=value)
        result = self.send_request(request, allowed)
        if (result["player_character_key"] != f"{self.character:016x}" or
                result["player_team"] != self.last_native["native"]["capturing_team"]):
            raise RuntimeError("actual F12 character/team differs from owned native capture")
        if self.actual_team is None:
            self.actual_team = result["player_team"]
        if result["player_team"] != self.actual_team:
            raise RuntimeError("owned F12 team changed")
        if action == "capture":
            self.authority = result["before"]
            if self.authority["arguments"][1]["capture"]["Filter"] != A:
                raise RuntimeError("capture baseline is not authored A")
            self.original = copy.deepcopy(self.authority)
        elif action == "setup":
            expected = dict(Predicates=[dict(Operation=0), dict(Operation=1)])
            if (result["before"] != before or result["target"] != B or
                    any(result[key] != expected for key in ("requested", "prepared", "committed"))):
                raise RuntimeError("fixed B setup changed another authority")
            self.setup_written = True
            self.publication_in_flight = False
        else:
            desired = copy.deepcopy(before)
            desired["arguments"][1]["capture"]["Filter"] = value
            if (field != "/Filter" or value not in (A, B) or result["before"] != before or
                    result["target"] != dict(key=0x25211ADD, variant=4, index=41) or
                    any(result[key] != desired for key in ("requested", "prepared", "committed"))):
                raise RuntimeError("Filter writer changed another authority field")
            self.authority = desired
            self.publication_in_flight = False
        return result

    def applied(self, index):
        deadline = time.monotonic() + 2
        r = self.qualification["defense_reset_revision"]
        while True:
            observed = self.observe({(r, False)}, deadline=deadline)
            if observed["native"]["filter"][2] == index:
                self.allowed_filters = {index}
                return observed
            if time.monotonic() >= deadline:
                raise RuntimeError("native Filter application deadline expired; no resend")
            time.sleep(0.05)

    def select(self, label, index):
        current = self.authority["arguments"][1]["capture"]["Filter"]["index"]
        self.allowed_filters, self.desired_filter = {current, index}, index
        self.request(label, "publish", {(self.qualification["defense_reset_revision"], False)}, "/Filter", A if index == 222 else B)
        return self.applied(index)

    def cleanup_after_failure(self, error):
        value = dict(error=repr(error), authority=self.authority, request=self.last_request,
                     receipt=self.last_receipt, publication_in_flight=self.publication_in_flight)
        try:
            if self.authority is None or self.publication_in_flight:
                value["disposition"] = "No write: no baseline or publication uncertain."
            elif self.authority == self.original:
                value["disposition"] = "Known authority already equals original A; no extra write."
            else:
                self.select("finally-original-A", 222)
                value["disposition"] = "Known completed treatment restored exactly to A with native eligibility."
                value["native"] = self.last_native
            if not self.publication_in_flight:
                value["final_authority"] = self.authority
                value["final_native"] = self.last_native
        except BaseException as failure:
            value.update(disposition="Cleanup refused; no further request or retry.", refusal=repr(failure))
        value["B_cleanup"] = "Unused B scaffold retires with the owned activity; no invented default reset."
        (self.output / "failure-cleanup.json").write_text(json.dumps(value, indent=2) + "\n")
        return value

    def run(self):
        r = self.qualify_post_ghost()
        self.request("capture-original", "capture", {(r, False)})
        current = references.observe(self.client, self.filter_context, resources.resource)
        unused, = [entry for entry in current["entries"] if entry["index"] == 226]
        self.original_B_cache = resources.words(self.client, unused["resource_address"] + 0x110, 28)
        self.journal("unused-B-before-setup.jsonl", dict(context=current, cache_words=self.original_B_cache,
            limit="Recorded original two-slot cache prefix only; no prior set semantics or exact default restoration claim."))
        self.request("setup-unused-B", "setup", {(r, False)})
        read_started = time.monotonic()
        ready = self.observe({(r, False)})
        self.journal("native-read-cost.jsonl", dict(seconds=time.monotonic() - read_started,
            native_elapsed_seconds=ready["native"]["elapsed_seconds"] if "elapsed_seconds" in ready["native"] else None))
        self.setup_settled = True
        self.filters_held = {key: value["cache_words"] for key, value in ready["filter_pair"].items()}
        self.measurement_started = time.monotonic()
        self.select("N-original-control", 222)
        self.window("A-linked-one", (r, False), 1.2, True)
        self.select("B-excluded", 226)
        start, end = self.window("B-linked-zero", (r, False), 1.5, False)
        if start["native"]["remaining_fixed"] != end["native"]["remaining_fixed_end"]:
            raise RuntimeError("coherent excluded native capture did not pause")
        self.select("C-original", 222)
        self.window("C-linked-one-restored", (r, False), 2, True)
        if self.authority != self.original:
            raise RuntimeError("primary authority not restored exactly")
        result = dict(context=self.context, actual_team=self.actual_team,
            character_key=f"{self.character:016x}", original=self.original, final_authority=self.authority,
            final_native=self.last_native, wall_seconds=time.monotonic() - self.measurement_started,
            B_cleanup="Retire scaffold with activity lifetime; exact original B reset not claimed.",
            scope="Original UI/wire/native review required. ServerPercent plateau is not native pause evidence.")
        (self.output / "completed.json").write_text(json.dumps(result, indent=2) + "\n")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("qualification", "binding", "held-baseline", "recording", "filter-context", "output"):
        parser.add_argument("--" + name, type=Path, required=True)
    for name in ("session", "binary-sha"):
        parser.add_argument("--" + name, required=True)
    parser.add_argument("--character", type=lambda value: int(value, 0), required=True)
    args = parser.parse_args()
    root = Path("/run/evidence")
    if root not in args.output.resolve().parents:
        raise RuntimeError("output outside owned evidence mount")
    qualification, binding, held, recording, context = [json.loads(path.read_text()) for path in
        (args.qualification, args.binding, args.held_baseline, args.recording, args.filter_context)]
    common.check_recording(recording)
    batch = FilterBatch(root, args.output, qualification, binding, held, args.session, args.binary_sha,
                        recording, filter_context=context, character=args.character)
    common.run_batch_with_cleanup(batch)


if __name__ == "__main__":
    main()
