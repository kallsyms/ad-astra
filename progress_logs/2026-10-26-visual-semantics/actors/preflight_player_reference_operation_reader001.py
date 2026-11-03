#!/usr/bin/env python3
"""Exercise the new Operation axis with the existing qualified reader fixtures."""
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

    def run(name, operation=0, actual=0, edit=None, qualified=True, ready=False):
        directory = root / name
        memory, deps = common.fixture(directory, "owned")
        memory.put(0x63000160, actual, 1)
        if edit:
            edit(memory, deps)
        output = directory / "observation.json"
        argv = ["--pid", "77", "--start-ticks", "99", "--guardian", hex(common.fixtures.OWNER),
                "--character", hex(common.fixtures.CHARACTER), "--stage", "owned", "--operation", str(operation),
                "--console", str(directory / "console.json"), "--player", str(directory / "player.json"),
                "--tools", str(common.HERE), "--evidence-root", str(root), "--output", str(output)]
        with contextlib.redirect_stdout(io.StringIO()):
            code = common.reader.main(argv, dependency_factory=lambda tools: deps)
        observed = json.loads(output.read_text())
        assert observed["qualified"] is qualified and code == (0 if qualified else 1), (name, observed)
        assert observed.get("ready", False) is ready, (name, observed)
        outcomes.append(dict(case=name, qualified=qualified, ready=ready, refusal=observed.get("refusal")))

    run("include-ready", ready=True)
    run("exclude-ready", operation=1, actual=1, ready=True)
    run("prior-valid-include", operation=1)
    run("prior-valid-exclude", actual=1)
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

    run("operation-transition-unready", operation=1,
        edit=second_snapshot(lambda m: m.put(0x63000160, 1, 1)))
    for name, edit in [
        ("null-reference-refused", lambda m, d: (m.put(0x63000164, 0x811C9DC5), m.put(0x63000168, 255, 1), m.put(0x6300016A, 65535, 2))),
        ("other-reference-refused", lambda m, d: m.put(0x6300016A, 6, 2)),
        ("invalid-operation-refused", lambda m, d: m.put(0x63000160, 2, 1)),
        ("other-callback-refused", lambda m, d: m.put(0x018526A8, 0x002868D8)),
        ("changed-owner-refused", lambda m, d: setattr(d, "process_identity", lambda: (78, 99))),
        ("unrelated-cache-drift", second_snapshot(lambda m: m.put(0x63000128, 9))),
    ]:
        run(name, edit=edit, qualified=False)
    result = dict(status="passed", cases=len(outcomes), outcomes=outcomes,
                  reader_sha256=hashlib.sha256((common.HERE / "read_lair_player_reference.py").read_bytes()).hexdigest(),
                  limit="Synthetic offline guard rehearsal only; no native callback, set construction, prompt or runtime result.")
    (root / "summary.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(cases=len(outcomes), root=str(root))))


if __name__ == "__main__":
    main()
