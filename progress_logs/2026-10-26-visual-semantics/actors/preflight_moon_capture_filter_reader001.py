#!/usr/bin/env python3
"""Exercise only the new Filter phase/coherence branches with retained reader fixtures."""
import hashlib
import importlib.util
import json
from pathlib import Path

import preflight_moon_capture_reader as existing
from preflight_moon_filter_context001 import source_headers


HERE = Path(__file__).resolve().parent


def main():
    existing.install_stubs()
    spec = importlib.util.spec_from_file_location("moon_capture_filter", HERE / "read_moon_capture_filter.py")
    reader = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(reader)
    cases = []

    def run(name, actual=222, expected=222, edit=None, outcome="ready"):
        memory, entry, handle, owner, component, asset, clock, target = existing.fixture(reader)
        if actual == 226:
            memory.put(component + 0x46, 226, 2)
            memory.put(component + 0x24, 0)
            memory.put(component + 0x2C, 0, 1)
        if edit:
            edit(memory, entry, component, asset, clock, target)
        try:
            value = reader.read_capture(memory, entry, handle, owner, 1, 108000, 3, False,
                                        expected_filter=expected, expected_revision=1)
        except reader.CaptureObservationUnready as error:
            value, actual_outcome = error.sample, "unready"
        except reader.CaptureObservationRejected as error:
            value, actual_outcome = error.sample, "rejected"
        except RuntimeError as error:
            # Existing source-definition guards are terminal RuntimeErrors.
            # This is only an offline assertion, never a live retry wrapper.
            value, actual_outcome = dict(refusal=str(error)), "rejected"
        else:
            actual_outcome = "ready"
        assert actual_outcome == outcome, (name, actual_outcome)
        if outcome != "ready":
            assert value
        cases.append(dict(case=name, expected=outcome, actual=actual_outcome, reads=memory.reads))

    run("A-ready")
    run("B-ready", actual=226, expected=226)
    run("C-ready-after-progress", edit=lambda m, e, c, a, k, t: m.put(c + 0x28, 108000 - 6 * 600))
    run("prior-A-while-awaiting-B", expected=226, outcome="unready")
    run("prior-B-while-awaiting-C", actual=226, outcome="unready")
    run("reference-applied-before-recalculation", expected=226,
        edit=lambda m, e, c, a, k, t: m.put(c + 0x46, 226, 2), outcome="unready")
    run("dispatch-pending", edit=lambda m, e, c, a, k, t: m.put(e["sensor_address"] + 0x42, 1, 1), outcome="unready")

    def transition(memory, entry, component, *unused):
        original = memory.read_many
        count = [0]
        def read_many(requests):
            result = original(requests)
            if len(requests) == 12 and requests[0] == ("read32", component + 0x20):
                count[0] += 1
                if count[0] == 1:
                    memory.put(component + 0x46, 226, 2)
                    memory.put(component + 0x24, 0)
                    memory.put(component + 0x2C, 0, 1)
            return result
        memory.read_many = read_many
    run("filter-transition-during-compact-read", expected=226, edit=transition, outcome="unready")

    def after_late(kind):
        def edit(memory, entry, component, asset, clock, target):
            original, count = memory.read_many, [0]
            def read_many(requests):
                result = original(requests)
                if len(requests) == 12 and requests[0] == ("read32", component + 0x20):
                    count[0] += 1
                    if count[0] == 2:
                        if kind == "owner":
                            target["entity_handle"] = "6afb8003"
                        elif kind == "handle":
                            memory.put(component + 0x14, 0x19FACB83)
                        else:
                            memory.put(asset + 0x240, 0x43350000)
                return result
            memory.read_many = read_many
        return edit
    for kind in ("owner", "handle", "source"):
        run("identity-tail-after-late-" + kind, edit=after_late(kind), outcome="rejected")
    for name, edit in {
        "unknown-filter": lambda m, e, c, a, k, t: m.put(c + 0x46, 230, 2),
        "reset-changed": lambda m, e, c, a, k, t: m.put(c + 0x38, 4),
        "capture-revision-changed": lambda m, e, c, a, k, t: m.put(c + 0x3C, 2),
        "unexpected-hold": lambda m, e, c, a, k, t: m.put(c + 0x31, 1, 1),
        "raw-contact-lost": lambda m, e, c, a, k, t: m.put(c + 0x4C, 0),
        "second-contact": lambda m, e, c, a, k, t: m.put(c + 0x24, 3),
        "owner-changed": lambda m, e, c, a, k, t: t.update(entity_handle="6afb8003"),
        "source-duration": lambda m, e, c, a, k, t: m.put(a + 0x240, 0x43350000),
        "contested": lambda m, e, c, a, k, t: m.put(c + 0x30, 1, 1),
        "elapsed-expired": lambda m, e, c, a, k, t: m.put(c + 0x28, 108000 - 18 * 600),
    }.items():
        run(name, edit=edit, outcome="rejected")

    def pair():
        memory = existing.Memory()
        entries, pointers = [], {}
        headers = source_headers()
        for index, count, resource, sensor, link in ((222, 1, 0x62100000, 0x63100000, 0x50000011),
                                                      (226, 2, 0x62200000, 0x63200000, 0x50000022)):
            entries.append(dict(key="25211add", variant=33, index=index, activity=1,
                                auth_schema="80800750", sense_schema=None,
                                resource_address=resource, sensor_address=sensor,
                                initial_pending=False, update_pending=False))
            for offset, value in ((0, headers[index][0]), (4, headers[index][1]), (8, headers[index][2]), (0x104, link),
                                  (0x110, count), (0x120, 0x808008F2)):
                memory.put(resource + offset, value)
            if count == 2:
                memory.put(resource + 0x150, 0x808008F2)
                memory.put(resource + 0x160, 1, 1)
            for offset, value in enumerate((0x25211ADD, (33 << 24) | index, 0xFFFFFFFF, 0x80800750)):
                memory.put(sensor + 4 * offset, value)
            memory.put(sensor + 0x3C, 1)
            pointers[link] = dict(address=sensor, full_handle=link)
        return memory, entries, pointers

    for name, outcome, edit in (
        ("pair-ready", "ready", lambda m, e, p: None),
        ("pair-global-map-ready", "ready", lambda m, e, p: [(row.update(activity=0xFFFFFFFF), m.put(row["sensor_address"] + 0x3C, 0xFFFFFFFF)) for row in e]),
        ("pair-eligible-map-changed", "rejected", lambda m, e, p: m.put(e[1]["sensor_address"] + 0x3C, 0xFFFFFFFF)),
        ("pair-not-initialized", "unready", lambda m, e, p: m.put(e[1]["sensor_address"] + 0x15, 1, 1)),
        ("pair-wrong-controller-link", "rejected", lambda m, e, p: p[0x50000022].update(address=0x63300000)),
        ("pair-wrong-map", "rejected", lambda m, e, p: m.put(e[1]["sensor_address"] + 0x3C, 2)),
        ("pair-wrong-player-selector", "rejected", lambda m, e, p: m.put(e[1]["resource_address"] + 0x150, 0x80800952)),
        ("pair-not-excluded", "rejected", lambda m, e, p: m.put(e[1]["resource_address"] + 0x160, 0, 1)),
    ):
        memory, entries, pointers = pair()
        edit(memory, entries, pointers)
        try:
            reader.read_filter_pair(memory, entries, lambda client, link: dict(pointers[link]))
        except reader.CaptureObservationUnready:
            actual = "unready"
        except reader.CaptureObservationRejected:
            actual = "rejected"
        else:
            actual = "ready"
        assert actual == outcome, (name, actual)
        cases.append(dict(case=name, expected=outcome, actual=actual))

    print(json.dumps(dict(status="passed", cases=cases,
                          reader_sha256=hashlib.sha256((HERE / "read_moon_capture_filter.py").read_bytes()).hexdigest(),
                          test_sha256=hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
                          scope="Offline new phase/coherence/filter-pair branches only; retained read-only fixtures and resource callback. No actual runtime, set-builder call or visible claim."), indent=2))


if __name__ == "__main__":
    main()
