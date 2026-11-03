#!/usr/bin/env python3
"""One source-triggered requested-world acquisition read; never an Orbit poll.

No avatar prerequisite, guest call, input or write. The owner retains its full
C03/account/character/connection guard. This reads only after trigger107 has
decoded an explicit matching membership and requested-group generation.
"""
import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import sys
import time
from types import SimpleNamespace


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def pointer(value, size):
    require(value % 4 == 0 and 0x10000 <= value <= 0x70000000 - size,
            "unqualified acquisition pointer")
    return value


def signed(value):
    return value - 0x100000000 if value & 0x80000000 else value


def words(client, address, count):
    return client.read_many([("read32", address + index * 4) for index in range(count)])


class LimitedPine:
    def __init__(self, client, clock=time.monotonic):
        self.client, self.clock = client, clock
        self.deadline = clock() + 2
        self.calls = self.values = 0

    def call(self, name, *args, values=1):
        require(self.clock() < self.deadline and self.calls < 128
                and self.values + values <= 1024, "one acquisition read budget expired")
        self.calls += 1
        self.values += values
        value = getattr(self.client, name)(*args)
        require(self.clock() < self.deadline, "one acquisition read deadline expired")
        return value

    def read(self, operation, address):
        require(operation in ("read8", "read16", "read32"), "read-only scalar required")
        return self.call("read", operation, address)

    def read_many(self, requests):
        require(all(operation in ("read8", "read16", "read32") for operation, _ in requests),
                "read-only scalars required")
        return self.call("read_many", requests, values=len(requests))

    def query_string(self, name):
        return self.call("query_string", name)

    def status(self):
        return self.call("status")


def creator(client):
    roots = words(client, 0x01ABC79C, 1) + words(client, 0x01ABC8A4, 1) + words(client, 0x01ABCA14, 1)
    table, manager, external = [pointer(value, 0x10) for value in roots]
    mapping = words(client, table, 4)
    selected = [signed(mapping[index]) for index in (0, 3)]
    # A deliberately narrow supported mapping domain, not a claim that all
    # native managers have four allocations. Unused table entries are retained.
    require(all(0 <= index < 4 for index in selected), "mapped primary/target index outside qualified domain")
    addresses = [pointer(manager + index * 0x170 + 0x4E0, 4) for index in selected]
    states = [signed(client.read("read32", address)) for address in addresses]
    active = client.read("read8", external)
    require(active != 0, "external controller manager is not active")
    record = pointer(external + 2 * 0x12208, 0x12208)
    selector = client.read("read32", record + 8)
    require(selector in (0, 1), "external controller bank selector outside qualified domain")
    bank = pointer(record + (selector ^ 1) * 0x9100 + 0x10, 0x846C)
    mode = signed(client.read("read32", bank + 0x8468))
    require(0 <= mode <= 10, "external controller mode outside supported numeric range")
    require(words(client, table, 4) == mapping
            and roots == words(client, 0x01ABC79C, 1) + words(client, 0x01ABC8A4, 1) + words(client, 0x01ABCA14, 1)
            and client.read("read32", record + 8) == selector,
            "creator mapping/root/selector changed")
    return dict(table=table, manager=manager, external=external, mapping=mapping,
                selected_indices=selected, state_addresses=addresses, primary_state=states[0],
                target_state=states[1], external_active=active, selector=selector,
                external_bank=bank, external_mode=mode,
                direct_creation_gates=states == [6, -1] and mode not in (8, 10))


def snapshot(client, trigger, prior):
    observed = {}
    try:
        outer = pointer(client.read("read32", 0x01ABC8AC), 0x568)
        head = dict(group_selector=client.read("read32", outer + 0x3B4),
                    requested_index=client.read("read32", outer + 0x138),
                    generation=client.read("read8", outer + 0x1D0))
        observed["projection_head"] = head
        require(head == {name: trigger[name] for name in head},
                "actual requested membership selector/Index/generation does not match original trigger")
        acquisition = prior.snapshot(client)
        observed["acquisition"] = acquisition
        values = acquisition["values"]
        member_group = client.read("read8", outer + 0x49A)
        member_group = member_group - 256 if member_group & 128 else member_group
        observed["member_group"] = member_group
        require(values["requested_index"] == values["cached_index"] == trigger["requested_index"]
                and values["requested_generation"] == values["cached_group_generation"] == trigger["generation"]
                and values["cached_owner"] == trigger["member_owner"]
                and member_group == trigger["member_group"]
                and values["cached_ready"] == int(trigger["ready"]),
                "cached requested member does not match complete original membership projection")
        observed["creator"] = creator(client)
        # These two bytes are diagnostics only; no Mode gameplay role follows.
        observed["reference_mode_bytes"] = dict(
            current=client.read("read8", outer + 0x9D),
            requested=client.read("read8", outer + 0x13D))
        require(client.read("read32", 0x01ABC8AC) == outer, "outer acquisition manager changed")
        observed.update(qualified=True,
                        sensitive_false_baseline=bool(values["possible_ready_interval"]
                                                      and values["cached_ready"] == 0
                                                      and observed["creator"]["direct_creation_gates"]))
    except Exception as error:
        observed.update(qualified=False, refusal=type(error).__name__ + ": " + str(error))
    return observed


def dependencies(root, pid_file):
    sys.path.insert(0, str(root / "tools"))
    import rpcs3ctl
    from rpcs3_assist_probe import process_identity
    from rpcs3_transition_state import verify_peer
    rpcs3ctl.PID_FILE = pid_file  # Private CLI binding; existing file is never written.
    spec = importlib.util.spec_from_file_location("ready104_frozen", root / "read_ready104.py")
    prior = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(prior)
    return SimpleNamespace(prior=prior, PineClient=rpcs3ctl.PineClient,
                           process_identity=process_identity, verify_peer=verify_peer)


def validate_trigger(trigger, unix):
    require(trigger["schema"] == "ready107-trigger-v1" and 0 <= trigger["group_selector"] < 20
            and trigger["requested_index"] >= 0 and 1 <= trigger["generation"] <= 255,
            "explicit requested-member acquisition trigger required")
    require(isinstance(trigger["ready"], bool) and -1 <= trigger["member_owner"] <= 2
            and -1 <= trigger["member_group"] < 20 and 0 <= trigger["member_slot"] < 40
            and trigger["connection"] >= 0 and trigger["frame_order"] >= 0
            and trigger["decoded_memberships"] > 0 and trigger["prefix_bytes"] > 0
            and trigger["complete_bits_with_padding"] % 8 == 0
            and 0 <= trigger["padding_zero_bits"] < 8,
            "complete native membership trigger metadata required")
    for name in ("membership_payload_sha256", "trace_prefix_sha256"):
        digest = trigger[name]
        require(isinstance(digest, str) and len(digest) == 64
                and all(character in "0123456789abcdef" for character in digest),
                "original source digest is invalid")
    require(-0.1 <= unix - trigger["unix"] <= 3,
            "original membership trigger is not fresh; no PINE or polling")


def run(args, source, trigger, deps, unix=time.time):
    validate_trigger(trigger, unix())
    expected = (args.pid, args.start)
    require(int(args.pid_file.read_text().strip()) == args.pid
            and deps.process_identity() == expected, "owned process differs before PINE")
    deps.verify_peer(28012, args.pid)
    client = LimitedPine(deps.PineClient(28012, timeout=0.15))
    guard_words = [(int(row["address"], 16), int(row["word"], 16)) for row in source["guard_words"]]

    def guard():
        deps.prior.guard(client, expected, deps.process_identity, deps.verify_peer)
        require(client.read_many([("read32", address) for address, _ in guard_words])
                == [word for _, word in guard_words], "native acquisition source differs")

    result = dict(writes=0, guest_calls=0, trigger=trigger, process=expected)
    try:
        guard()
        first = snapshot(client, trigger, deps.prior)
        result["before"] = first
        require(first["qualified"], first.get("refusal", "unqualified first observation"))
        second = snapshot(client, trigger, deps.prior)
        result["after"] = second
        require(first == second, "acquisition advanced during one double-read; no retry")
        guard()
        result.update(qualified=True, sensitive_false_baseline=second["sensitive_false_baseline"],
                      limit="One source-triggered prerequisite, no Ready publication or causal/visual result. Mode bytes retain unresolved semantics. The caller's full original C03/account/character ownership join is separate.")
    except Exception as error:
        result.update(qualified=False, refusal=type(error).__name__ + ": " + str(error))
    result.update(calls=client.calls, values=client.values)
    return result


def main(argv=None, dependency_factory=dependencies):
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("input", "expected", "pid-file", "output"):
        parser.add_argument("--" + name, type=Path, required=True)
    for name in ("source-sha256", "expected-sha256"):
        parser.add_argument("--" + name, required=True)
    for name in ("pid", "start"):
        parser.add_argument("--" + name, type=int, required=True)
    args = parser.parse_args(argv)
    source_bytes = (args.input / "source107.json").read_bytes()
    expected_bytes = args.expected.read_bytes()
    require(hashlib.sha256(source_bytes).hexdigest() == args.source_sha256
            and hashlib.sha256(expected_bytes).hexdigest() == args.expected_sha256,
            "source or original trigger bytes differ")
    source, trigger = json.loads(source_bytes), json.loads(expected_bytes)
    for name, digest in source["dependencies"].items():
        require(hashlib.sha256((args.input / name).read_bytes()).hexdigest() == digest,
                "frozen dependency differs: " + name)
    with args.output.open("x") as stream:
        try:
            result = run(args, source, trigger, dependency_factory(args.input, args.pid_file))
        except Exception as error:
            result = dict(qualified=False, refusal=type(error).__name__ + ": " + str(error), writes=0, guest_calls=0)
        json.dump(result, stream, indent=2)
        stream.write("\n")
    return 0 if result["qualified"] else 2


if __name__ == "__main__":
    raise SystemExit(main())
