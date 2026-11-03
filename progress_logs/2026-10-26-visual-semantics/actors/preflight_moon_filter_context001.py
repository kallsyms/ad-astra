#!/usr/bin/env python3
"""Exact registry-to-resource integration fixtures; no emulator access."""
import copy
import hashlib
import json
from pathlib import Path

import moon_capture_filter_context as context
from preflight_moon_capture_reader import Memory


def source_headers():
    # Independent full installed blobs, never values taken from the guard.
    receipt = json.loads((Path(__file__).parent / 'capture-filter-source-header-join008.json').read_text())
    import struct
    headers = {}
    for row in receipt['bindings']:
        raw = Path(row['path']).read_bytes()
        assert hashlib.sha256(raw).hexdigest() == row['sha256']
        headers[row['index']] = list(struct.unpack_from('>III', raw, 0x40))
    return headers


def fixture():
    memory = Memory()
    registry, span_address = 0x61000000, 0x61000008
    for address, value, size in ((0x01A1DEC0, 1, 2), (0x01917100, 0, 4),
                                 (0x01917108, 0x40, 4), (0x01917170, registry, 4),
                                 (registry + 4, 1, 4), (span_address, 240, 4),
                                 (span_address + 4, 0, 4), (span_address + 8, context.REGISTRY, 4)):
        memory.put(address, value, size)
    entries, allocations = [], {}
    headers = source_headers()
    for index, handle, resource, sensor_handle, sensor in (
            (222, 0x40000011, 0x62100000, 0x50000011, 0x63100000),
            (226, 0x40000022, 0x62200000, 0x50000022, 0x63200000)):
        pair = registry + 0x510 + 28 * index
        memory.put(pair, handle)
        for offset, value in ((0, headers[index][0]), (4, headers[index][1]), (8, headers[index][2]), (0x104, sensor_handle)):
            memory.put(resource + offset, value)
        for offset, value in enumerate((context.REGISTRY, (33 << 24) | index, 0xFFFFFFFF, 0x80800750)):
            memory.put(sensor + 4 * offset, value)
        memory.put(sensor + 0x3C, 1)
        allocations[handle] = dict(address=resource, handle=handle)
        allocations[sensor_handle] = dict(address=sensor, handle=sensor_handle)
        entries.append(dict(key="25211add", variant=33, index=index, activity=1,
                            auth_schema="80800750", sense_schema=None, resource_handle=handle,
                            resource_address=resource, sensor_address=sensor))
    def resolve(client, handle):
        return copy.deepcopy(allocations[handle])
    return memory, entries, allocations, resolve


def main():
    cases = []
    memory, entries, allocations, resolve = fixture()
    baseline = context.qualify(memory, entries, resolve)
    first = context.observe(memory, baseline, resolve)
    # Global placement and resource group are distinct from the native map word.
    # Pin the exact observed association, including a legitimate global value.
    for raw in (0xFFFFFFFF, 1, 128):
        m, e, a, resolve_map = fixture()
        for row in e:
            row["activity"] = raw
            m.put(row["sensor_address"] + 0x3C, raw)
        qualified = context.qualify(m, e, resolve_map)
        observed = context.observe(m, qualified, resolve_map)
        assert all(row["map_slice"] == raw for row in observed["bindings"].values())
        cases.append(dict(case="qualified-pinned-map-%08x" % raw, qualified=True))
        # A different still-eligible value is nevertheless held-identity drift.
        m.put(e[1]["sensor_address"] + 0x3C, 1 if raw != 1 else 0xFFFFFFFF)
        try:
            context.observe(m, qualified, resolve_map)
        except context.FilterContextRejected as error:
            assert error.sample
            cases.append(dict(case="changed-eligible-map-%08x" % raw, qualified=False))
        else:
            raise AssertionError("accepted association changed after qualification")
    for raw in (0, 2, 127):
        m, e, a, resolve_map = fixture()
        e[1]["activity"] = raw
        m.put(e[1]["sensor_address"] + 0x3C, raw)
        try:
            context.qualify(m, e, resolve_map)
        except context.FilterContextRejected as error:
            assert error.sample
            cases.append(dict(case="ineligible-map-%08x" % raw, qualified=False))
        else:
            raise AssertionError("accepted association ineligible for held map1")
    import tempfile
    for raw in (2,):
        m, e, a, resolve_map = fixture()
        e[1]["activity"] = raw
        m.put(e[1]["sensor_address"] + 0x3C, raw)
        with tempfile.TemporaryDirectory() as temporary:
            journal = Path(temporary) / 'comparison.jsonl'
            def retain(stage, **values):
                with journal.open('a') as output:
                    output.write(json.dumps(dict(stage=stage, **values)) + '\n')
            try:
                context.qualify_with_journal(m, e, resolve_map, retain)
            except context.FilterContextRejected as error:
                records = [json.loads(line) for line in journal.read_text().splitlines()]
                assert records[0]["entries"][1]["activity"] == raw
                assert records[-1]["stage"] == 'filter-context-rejected'
                assert records[-1]["sample"] == error.sample
                cases.append(dict(case='journal-actual-comparison-before-refusal', qualified=False,
                    retained=records))
            else:
                raise AssertionError('bad source association accepted')
    # Actual002 A header/map/candidate reference facts are regression input.
    # B uses its separately hashed installed descriptor, not an invented class.
    actual = json.loads((Path(__file__).parent / 'capture-filter002-early-context-decoded.json').read_text())
    sample = actual['records'][-1]['sample']['bindings']['222']
    m, e, a, resolve_actual = fixture()
    for row in e:
        row['activity'] = 0xFFFFFFFF
        m.put(row['sensor_address'] + 0x3C, 0xFFFFFFFF)
    for offset, value in enumerate(sample['header']):
        m.put(e[0]['resource_address'] + 4 * offset, value)
    qualified = context.qualify(m, e, resolve_actual)
    assert qualified['bindings']['222']['resource_header'] == sample['header']
    cases.append(dict(case='actual002-A-header-and-global-map', qualified=True,
        actual_header=sample['header'], limit='Synthetic transport addresses; source facts taken from actual002A and independently hashed B descriptor.'))
    m.put(e[0]['resource_address'] + 8, 0x80802750)
    try:
        context.observe(m, qualified, resolve_actual)
    except context.FilterContextRejected as error:
        assert error.sample['bindings']['222']['header'][2] == 0x80802750
        cases.append(dict(case='old-synthetic-definition-schema-refuses', qualified=False))
    else:
        raise AssertionError('old ungrounded schema accepted')
    # Coherent relocation preserves full source and controller handles.
    for handle, allocation in allocations.items():
        old, new = allocation["address"], allocation["address"] + 0x10000
        for offset in range(0x180):
            memory.data[new + offset] = memory.data.get(old + offset, 0)
        allocation["address"] = new
    relocated = context.observe(memory, baseline, resolve)
    assert context.held_identity(first) == context.held_identity(relocated)
    assert first["entries"] != relocated["entries"]
    cases.append(dict(case="same-handles-coherent-relocation", qualified=True))
    for name, edit in {
        "namespace": lambda m, b, a: m.put(0x01917170, 0x61010000),
        "source-span": lambda m, b, a: m.put(b["span_address"], 239),
        "source-full-handle": lambda m, b, a: m.put(b["bindings"]["226"]["pair_address"], 0x40000023),
        "source-adjustment": lambda m, b, a: m.put(b["bindings"]["226"]["pair_address"] + 4, 4),
        "controller-full-handle": lambda m, b, a: m.put(0x62200104, 0x50000023),
        "resource-class": lambda m, b, a: m.put(0x62200008, 0x8080069F),
        "sensor-schema": lambda m, b, a: m.put(0x6320000C, 0x80800751),
        "map-slice": lambda m, b, a: m.put(0x6320003C, 2),
    }.items():
        memory, entries, allocations, resolve = fixture()
        baseline = context.qualify(memory, entries, resolve)
        edit(memory, baseline, allocations)
        try:
            context.observe(memory, baseline, resolve)
        except context.FilterContextRejected as error:
            assert error.sample
            cases.append(dict(case=name, qualified=False, refusal=str(error)))
        else:
            raise AssertionError(name)
    memory, entries, allocations, resolve = fixture()
    memory.put(0x61000510 + 28 * 226, 0xFFFFFFFF)
    try:
        context.qualify(memory, entries, resolve)
    except context.FilterContextRejected as error:
        assert error.sample["pair"][0] == 0xFFFFFFFF
        cases.append(dict(case="absent-B-refuses-before-resolve", qualified=False))
    else:
        raise AssertionError("absent B accepted")
    for label, address, value in (("sensor-schema-after-read", 0x6320000C, 0x80800751),
                                  ("map-after-read", 0x6320003C, 2)):
        memory, entries, allocations, resolve = fixture()
        baseline = context.qualify(memory, entries, resolve)
        original, visits = memory.read, [0]
        def changing_read(operation, target):
            result = original(operation, target)
            if operation == "read32" and target == address:
                visits[0] += 1
                if visits[0] == 1:
                    memory.put(address, value)
            return result
        memory.read = changing_read
        try:
            context.observe(memory, baseline, resolve)
        except context.FilterContextRejected as error:
            tail = error.sample["bindings"]["226"]["tail"]
            if "schema" in label:
                assert tail["sensor_header"][3] == value
            else:
                assert tail["map_slice"] == value
            cases.append(dict(case=label, qualified=False, actual_rejected_tail=tail))
        else:
            raise AssertionError(label)
    here = Path(__file__).resolve().parent
    print(json.dumps(dict(status="passed", cases=cases,
        context_sha256=hashlib.sha256((here / "moon_capture_filter_context.py").read_bytes()).hexdigest(),
        test_sha256=hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
        limit="Offline native registry/resource integration only; no new live allocation or eligibility claim."), indent=2))


if __name__ == "__main__":
    main()
