#!/usr/bin/env python3
"""Reuse root179 memory fixtures for the new exact-reference reader guards."""
import contextlib
import hashlib
import importlib.util
import io
import json
from pathlib import Path
import sys


HERE = Path(__file__).resolve().parent


def load(name, path):
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


reader = load("player_reference_reader", HERE / "read_lair_player_reference.py")
fixtures = load("old_filter_fixture", HERE.parent / "identity/filter-operation-reader-offline-check.py")


def fixture(directory, stage):
    memory, deps = fixtures.fixture(directory, "original" if stage == "original" else "include")
    # Source-qualified exact schema/callback, replacing the old all-player row.
    memory.put(0x64000004, 0x808005F2)
    memory.put(0x64000008, 0x018526A8)
    memory.put(0x018526A8, 0x00286A28)
    if stage != "original":
        memory.put(0x63000150, 0x808005F2)
        memory.put(0x63000160, 1, 1)
        key, family, index = (0x811C9DC5, 0xFF, 0xFFFF) if stage == "null" else (0x4786C0E0, 12, 5)
        memory.put(0x63000164, key)
        memory.put(0x63000168, family, 1)
        memory.put(0x6300016A, index, 2)
    storage, context, cache = 0x61004000, 0x61004100, 0x61005000
    for address, value, width in [
        (0x01A1DEC0, 1, 2), (0x01917100, storage - 0x01917100, 4),
        (0x01917108, 0x100, 4), (context + 0x30, cache, 4),
        (cache + 4, 1, 4), (cache + 0x0C, 0, 4), (cache + 0x10, 0x4786C0E0, 4),
        (cache + 0x59C, 0x40000033, 4), (cache + 0x5A0, 0, 4),
        (cache + 0x5A4, 0, 4), (0x01896D50, 0x61006000, 4),
        (0x61006000, 0x61007000, 4), (0x61007010, 0x633F3400, 4),
        (0x61007030, 0x400, 4), (0x61007034, 0, 4),
        (0x63400000, 0x80CD0D12, 4), (0x63400004, 0x27C, 4),
        (0x63400008, 0x8080295E, 4), (0x6340001C, 0x40000033, 4),
        (0x63400130, 0x40000002, 4),
    ]:
        memory.put(address, value, width)
    return memory, deps


def main():
    root = Path(sys.argv[1]).resolve()
    root.mkdir(parents=True, exist_ok=False)
    outcomes = []

    def run(name, stage="null", actual=None, edit=None, qualified=False, ready=False):
        directory = root / name
        memory, deps = fixture(directory, actual or stage)
        if edit:
            edit(memory, deps)
        output = directory / "observation.json"
        argv = ["--pid", "77", "--start-ticks", "99", "--guardian", hex(fixtures.OWNER),
                "--character", hex(fixtures.CHARACTER), "--stage", stage,
                "--console", str(directory / "console.json"), "--player", str(directory / "player.json"),
                "--tools", str(HERE), "--evidence-root", str(root), "--output", str(output)]
        with contextlib.redirect_stdout(io.StringIO()):
            status = reader.main(argv, dependency_factory=lambda tools: deps)
        result = json.loads(output.read_text())
        assert result["qualified"] == qualified and status == (0 if qualified else 1), (name, result)
        assert result.get("ready", False) == ready, (name, result)
        outcomes.append(dict(case=name, qualified=qualified, ready=ready, reads=memory.reads,
                             refusal=result.get("refusal"), observed=bool(result.get("observations"))))

    for stage in ("original", "null", "owned"):
        run("ready-" + stage, stage=stage, qualified=True, ready=True)
    run("prior-valid-unready", stage="owned", actual="null", qualified=True)
    run("dispatch-pending", edit=lambda m, d: m.put(0x63100042, 1, 1), qualified=True)
    negatives = [
        ("wrong-process", lambda m, d: setattr(d, "process_identity", lambda: (78, 99))),
        ("wrong-current", lambda m, d: m.put(0x65000090, 153)),
        ("wrong-callback", lambda m, d: m.put(0x018526A8, 0x002868D8)),
        ("wrong-filter-operation", lambda m, d: m.put(0x63000160, 0, 1)),
        ("foreign-reference", lambda m, d: m.put(0x6300016A, 6, 2)),
        ("changed-first-hash", lambda m, d: m.put(0x63000134, reader.TOKEN + 1)),
        ("wrong-reference-selector", lambda m, d: m.put(0x63000150, 0x808008F2)),
        ("wrong-reference-class", lambda m, d: m.put(0x63400008, 0x8080295F)),
        ("stale-resource-handle", lambda m, d: m.put(0x6340001C, 0x40000034)),
        ("different-player-slot", lambda m, d: m.put(0x63400130, 0x40000003)),
        ("changed-owned-character", lambda m, d: m.put(0x62000378, fixtures.CHARACTER + 1, 8)),
        ("changed-console-reference", lambda m, d: m.put(0x632001C0, 32, 1)),
    ]
    for name, edit in negatives:
        run(name, edit=edit)

    def during_second_snapshot(change):
        def edit(memory, deps):
            original, calls = deps.catalog, [0]

            def catalog(client):
                calls[0] += 1
                if calls[0] == 2:
                    change(memory)
                return original(client)

            deps.catalog = catalog
        return edit

    def apply_owned(memory):
        memory.put(0x63000164, 0x4786C0E0)
        memory.put(0x63000168, 12, 1)
        memory.put(0x6300016A, 5, 2)

    run("reference-transition-unready", stage="owned", actual="null",
        edit=during_second_snapshot(apply_owned), qualified=True)
    run("unrelated-filter-drift", edit=during_second_snapshot(lambda m: m.put(0x63000128, 9)))
    summary = dict(status="passed", cases=len(outcomes), outcomes=outcomes,
                   reader_sha256=hashlib.sha256((HERE / "read_lair_player_reference.py").read_bytes()).hexdigest(),
                   fixture_source=str(HERE.parent / "identity/filter-operation-reader-offline-check.py"),
                   limit="Synthetic offline guard fixtures only; no runtime, set construction or visual result.")
    (root / "summary.json").write_text(json.dumps(summary, indent=2) + "\n")
    print(json.dumps(dict(cases=len(outcomes), root=str(root))))


if __name__ == "__main__":
    main()
