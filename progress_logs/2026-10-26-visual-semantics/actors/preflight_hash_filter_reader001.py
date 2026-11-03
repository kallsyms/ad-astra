#!/usr/bin/env python3
"""Rehearse the exact singleton Hash cache path without native calls or writes."""
import contextlib
import hashlib
import io
import json
from pathlib import Path
import sys

import preflight_player_reference_reader001 as common


def main():
    root = Path(sys.argv[1]).resolve()
    root.mkdir(parents=True, exist_ok=False)
    outcomes = []

    def run(name, wanted=common.reader.TOKEN, actual=None, edit=None, qualified=True, ready=False):
        directory = root / name
        memory, deps = common.fixture(directory, "original")
        memory.put(0x63000134, wanted if actual is None else actual)
        if edit:
            edit(memory, deps)
        output = directory / "observation.json"
        argv = ["--pid", "77", "--start-ticks", "99", "--guardian", hex(common.fixtures.OWNER),
                "--character", hex(common.fixtures.CHARACTER), "--stage", "original" if wanted else "zero",
                "--hash-value", str(wanted), "--console", str(directory / "console.json"),
                "--player", str(directory / "player.json"), "--tools", str(common.HERE),
                "--evidence-root", str(root), "--output", str(output)]
        with contextlib.redirect_stdout(io.StringIO()):
            code = common.reader.main(argv, dependency_factory=lambda tools: deps)
        observed = json.loads(output.read_text())
        assert observed["qualified"] is qualified and code == (0 if qualified else 1), (name, observed)
        assert observed.get("ready", False) is ready, (name, observed)
        outcomes.append(dict(case=name, qualified=qualified, ready=ready, refusal=observed.get("refusal")))

    run("authored-ready", ready=True)
    run("zero-ready", wanted=0, ready=True)
    run("prior-authored-unready", wanted=0, actual=common.reader.TOKEN)
    run("prior-zero-unready", actual=0)
    run("pending-dispatch", edit=lambda m, d: m.put(0x63100042, 1, 1))

    def second_snapshot(change):
        def edit(memory, deps):
            original, calls = deps.catalog, [0]
            def catalog(client):
                calls[0] += 1
                if calls[0] == 2:
                    change(memory)
                return original(client)
            deps.catalog = catalog
        return edit

    run("hash-transition-unready", wanted=0,
        edit=second_snapshot(lambda m: m.put(0x63000134, common.reader.TOKEN)))

    def compact_transition(memory, deps):
        original, reads = memory.read, [0]
        def read(operation, address):
            value = original(operation, address)
            if operation == "read32" and address == 0x63000134:
                reads[0] += 1
                if reads[0] == 1:
                    memory.put(address, 0)
            return value
        memory.read = read
    run("compact-hash-transition-unready", wanted=0, actual=common.reader.TOKEN, edit=compact_transition)
    for name, edit in [
        ("other-hash-refused", lambda m, d: m.put(0x63000134, 7)),
        ("other-operation-refused", lambda m, d: m.put(0x63000130, 1, 1)),
        ("extra-predicate-refused", lambda m, d: m.put(0x63000110, 2)),
        ("wrong-callback-refused", lambda m, d: m.put(0x018526A0, 0x00286A28)),
        ("wrong-owner-refused", lambda m, d: setattr(d, "process_identity", lambda: (78, 99))),
        ("wrong-current-refused", lambda m, d: m.put(0x65000090, 153)),
        ("unrelated-cache-refused", second_snapshot(lambda m: m.put(0x63000128, 9))),
        ("wrong-console-reference-refused", lambda m, d: m.put(0x632001C0, 32, 1)),
    ]:
        run(name, edit=edit, qualified=False)
    result = dict(status="passed", cases=len(outcomes), outcomes=outcomes,
                  reader_sha256=hashlib.sha256((common.HERE / "read_lair_player_reference.py").read_bytes()).hexdigest(),
                  limit="Offline source-qualified reader guard rehearsal only; no native callbacks, prompt or runtime result.")
    (root / "summary.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(cases=len(outcomes), root=str(root))))


if __name__ == "__main__":
    main()
