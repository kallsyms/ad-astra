#!/usr/bin/env python3
"""Exercise the actual narrow host helper with preserved generic receipt shapes."""
import copy
import hashlib
import json
from pathlib import Path
import sys

import run_patrol_available as trial


def main():
    fixtures = Path(sys.argv[1])
    capture = json.loads((fixtures / "capture.json").read_text())["result"]
    written = json.loads((fixtures / "written.json").read_text())["result"]
    assert "baseline" in capture and {"before", "committed"} <= written.keys()
    baseline = dict(generation=1, enabled=True, arguments=[
        dict(filter=dict(field0=2, field2=1, field3=False)),
        dict(patrol=dict(Available=True, Reference=None, Unknown0C=-1,
                         Unknown10=0x811C9DC5, Unknown14=0, Unknown18=0, Unknown1C=0)),
        dict(fields={"field" + str(index): value for index, value in
                     enumerate([0, 0, 1, 0, 0, 0, 1, 0, 1])})])
    context = {key: copy.deepcopy(capture[key]) for key in trial.IDENTITY_KEYS}
    context.update(session_id="offline-patrol", catalog="patrol")
    context["current"]["Index"] = context["current"]["Ordinal"] = 56
    results = []

    for mode in ("success", "wrong-current", "unrelated-before-B", "uncertain-B",
                 "B-image-failure", "owner-after-B", "bad-commit", "restore-uncertain"):
        state = copy.deepcopy(baseline)
        calls, cleanup = [], []
        changed = False

        def request(phase, action, value):
            nonlocal state, changed
            calls.append((phase, action))
            if action == "capture":
                result = copy.deepcopy(capture)
                result.update(copy.deepcopy(context))
                result["baseline"] = copy.deepcopy(state)
                if mode == "wrong-current":
                    result["current"]["Index"] = 8
                if mode == "unrelated-before-B" and phase == "B-false-before":
                    result["baseline"]["arguments"][0]["filter"]["field0"] = 1
                return result
            if mode == "uncertain-B" and phase == "B-false":
                raise RuntimeError("actual writer outcome unavailable")
            if mode == "restore-uncertain" and phase == "C-restored":
                raise RuntimeError("restore outcome unavailable")
            result = copy.deepcopy(written)
            result.update(copy.deepcopy(context))
            result["before"] = copy.deepcopy(state)
            state["arguments"][1]["patrol"]["Available"] = value
            result["committed"] = copy.deepcopy(state)
            changed = changed or value is False
            if mode == "bad-commit" and phase == "B-false":
                result["committed"]["generation"] += 1
            return result

        def guard(phase):
            if mode == "owner-after-B" and changed:
                raise RuntimeError("new owned lifetime; raw value retained")

        def measure(phase):
            if mode == "B-image-failure" and phase == "B-false":
                raise RuntimeError("image failed after complete known write")

        failed = False
        try:
            trial.execute("offline-patrol", request, guard, measure, lambda seconds: None, cleanup.append)
        except RuntimeError:
            failed = True
        assert failed == (mode != "success"), mode
        publishes = [phase for phase, action in calls if action in ("publish", "restore")]
        if mode == "success":
            assert publishes == ["N-true", "B-false", "C-restored"] and state == baseline
        if mode in ("uncertain-B", "bad-commit", "restore-uncertain", "owner-after-B"):
            assert "cleanup" not in publishes, mode
        if mode == "B-image-failure":
            assert publishes == ["N-true", "B-false", "cleanup"] and state == baseline
        if mode == "unrelated-before-B":
            assert publishes == ["N-true"]
        if mode == "wrong-current":
            assert publishes == []
        results.append(dict(case=mode, outcome="passed", publication_sequence=publishes))
    print(json.dumps(dict(cases=results,
                          capture_receipt_sha256=hashlib.sha256((fixtures / "capture.json").read_bytes()).hexdigest(),
                          writer_receipt_sha256=hashlib.sha256((fixtures / "written.json").read_bytes()).hexdigest(),
                          limit="Real generic receipt shapes, with only offline admission/state adapted to the patrol fixture. No wire, native application or visual proof."), indent=2))


if __name__ == "__main__":
    main()
