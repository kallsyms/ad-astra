#!/usr/bin/env python3
"""One row3 Restoration Phase3/7/3 case, using the existing typed publisher."""
import argparse
import copy
import hashlib
import json
import os
from pathlib import Path
import time


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/environment")
EVIDENCE = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/lifetime-phase-001")
JOURNAL = EVIDENCE.parent / "environment-live-v3/server/probe-receipts.jsonl"
REQUEST = ROOT / "server/environment-probe-request.json"
PREFIX = "ENV-LIFETIME-PHASE-001-"
EMPTY = 0x811C9DC5


def lifetime_fixture():
    return dict(Phase=3, Unknown01=0, Unknown02=False, PhaseIndex=3,
                PhaseHash=EMPTY, MapBubble=-1,
                Parameters=[dict(Key=0x6620573F, Value=dict(Boolean=True))],
                Unknown4C4=0, SpawnOverrideSlice=-1, SpawnPointName=EMPTY,
                Unknown4D0=False, Unknown4D4=0, Unknown4D8=-1,
                Source=dict(Registry=EMPTY, Family=-1, Index=-1),
                Unknown4E4=EMPTY, Unknown4E8=None)


def timer_fixture(sample):
    return dict(Running=True, MinElapsedTicks=0, MaxElapsedTicks=0,
                ElapsedTicks=0, RemainingTicks=0, SampleTick=sample, Rate=1,
                Unknown1C=False, Unknown20=0)


def control(state):
    result = copy.deepcopy(state)
    result["Phase"] = None
    return result


class Trial:
    def __init__(self, send=None):
        self.send = send or self.transport
        self.session = ""

    def transport(self, request):
        preparation = json.loads((EVIDENCE / "setup/preparation.json").read_text())
        prefix = (EVIDENCE / "server/journal-prefix.jsonl").read_bytes()
        assert hashlib.sha256(prefix).hexdigest() == preparation["journal_prefix_sha256"]
        assert JOURNAL.read_bytes()[:len(prefix)] == prefix
        case = request["case_id"]
        encoded = (json.dumps(request, indent=2) + "\n").encode()
        with (EVIDENCE / "server" / (case + ".request.json")).open("xb") as output:
            output.write(encoded)
        pending = ROOT / "server" / (case + ".pending")
        with pending.open("xb") as output:
            output.write(encoded)
        os.replace(pending, REQUEST)
        deadline = time.monotonic() + 7
        while time.monotonic() < deadline:
            data = JOURNAL.read_bytes()
            assert data[:len(prefix)] == prefix
            for line in data[len(prefix):].splitlines():
                try:
                    receipt = json.loads(line)
                except json.JSONDecodeError:
                    continue
                if receipt.get("case_id") != case or receipt.get("status") == "planned":
                    continue
                with (EVIDENCE / "server" / (case + ".receipt.json")).open("x") as output:
                    json.dump(receipt, output, indent=2)
                if receipt.get("status") not in ("observed", "written"):
                    raise RuntimeError("No retry after refusal: " + json.dumps(receipt))
                return receipt["result"]
            time.sleep(0.05)
        raise RuntimeError("No retry: publication outcome is unknown")

    def request(self, label, action, domain="lifetime", baseline="", **extra):
        request = dict(case_id=PREFIX + label, action=action, scope="activity",
                       domain=domain, catalog="restoration",
                       expected_session_id=self.session, registry=0x4786C0E0,
                       family=16 if domain == "lifetime" else 17,
                       sensor_name="lifetime" if domain == "lifetime" else "lifetime_timer",
                       baseline_id=baseline, deadline_unix_milli=int(time.time()*1000)+5000)
        request.update(extra)
        return self.send(request)

    def capture(self, label, domain="lifetime"):
        baseline = PREFIX + "BASE-" + label
        result = self.request("capture-" + label, "capture", domain, baseline)
        assert result["character_key"] == "200000000ef35ec8"
        assert result["current"]["Index"] == 56
        return baseline, result["baseline"], result

    def prepare(self):
        scope = self.request("inspect", "inspect")
        assert scope["catalog"] == "restoration" and scope["character_key"] == "200000000ef35ec8"
        assert scope["current"]["Index"] == 56
        self.session = scope["session_id"]
        life_id, original_life, _ = self.capture("original-life")
        timer_id, original_timer, _ = self.capture("original-timer", "timer")
        timer = timer_fixture(scope["sensor_sequence"])
        self.request("setup-timer", "setup", "timer", timer_id, setup_state=timer)
        self.request("setup-life-playing", "setup", baseline=life_id, setup_state=lifetime_fixture())
        measured_id, life, life_scope = self.capture("prepared-A")
        _, held_timer, _ = self.capture("prepared-timer", "timer")
        expected = lifetime_fixture()
        assert life["MapBubble"] in (-1, 7)
        expected["MapBubble"] = life["MapBubble"]
        assert life == expected and held_timer == timer
        result = self.request("A-control3", "publish", baseline=measured_id, field="/Phase", value=3)
        assert result["committed"] == life
        return dict(session=self.session, original_life_id=life_id, original_timer_id=timer_id,
                    original_life=original_life, original_timer=original_timer,
                    measured_id=measured_id, life=life, timer=held_timer, scope=life_scope)

    def phase(self, saved, label, value):
        self.session = saved["session"]
        _, timer, _ = self.capture(label + "-held-timer", "timer")
        assert timer == saved["timer"], "F17 changed; refuse isolated contrast"
        result = self.request(label, "publish", baseline=saved["measured_id"], field="/Phase", value=value)
        committed = result["committed"]
        assert committed["Phase"] == value and control(committed) == control(saved["life"])
        return result

    def cleanup(self, saved):
        self.session = saved["session"]
        self.request("cleanup-life-original", "restore", baseline=saved["original_life_id"])
        self.request("cleanup-timer-original", "restore", "timer", saved["original_timer_id"])


def offline():
    calls = []
    current = {"lifetime": lifetime_fixture(), "timer": timer_fixture(123)}
    baselines = {}
    context = dict(character_key="200000000ef35ec8", current=dict(Index=56),
                   catalog="restoration", session_id="offline-only", sensor_sequence=123)

    def send(request):
        calls.append(copy.deepcopy(request))
        assert request["scope"] == "activity" and request["registry"] == 0x4786C0E0
        assert request["case_id"].startswith(PREFIX)
        result = copy.deepcopy(context)
        domain, action = request["domain"], request["action"]
        if action == "capture":
            baselines[request["baseline_id"]] = copy.deepcopy(current[domain])
            result["baseline"] = copy.deepcopy(current[domain])
        elif action == "setup":
            current[domain] = copy.deepcopy(request["setup_state"])
        elif action == "publish":
            assert request["field"] == "/Phase"
            current[domain] = copy.deepcopy(baselines[request["baseline_id"]])
            current[domain]["Phase"] = request["value"]
            result["committed"] = copy.deepcopy(current[domain])
        elif action == "restore":
            current[domain] = copy.deepcopy(baselines[request["baseline_id"]])
        return result

    trial = Trial(send)
    saved = trial.prepare()
    trial.phase(saved, "B-results7", 7)
    trial.phase(saved, "A2-playing3", 3)
    trial.cleanup(saved)
    assert [x["value"] for x in calls if x["action"] == "publish"] == [3, 7, 3]
    count = len(calls)
    current["timer"]["SampleTick"] += 1
    try:
        trial.phase(saved, "must-refuse-drift", 7)
        raise AssertionError("uncontrolled timer accepted")
    except AssertionError as error:
        assert "F17 changed" in str(error)
    assert len(calls) == count + 1 and calls[-1]["action"] == "capture"

    current["timer"] = copy.deepcopy(saved["timer"])
    count = len(calls)

    def refused(request):
        if request["action"] == "publish":
            calls.append(copy.deepcopy(request))
            raise RuntimeError("offline unknown publication outcome")
        return send(request)

    trial.send = refused
    try:
        trial.phase(saved, "must-stop-no-retry", 7)
        raise AssertionError("refusal ignored")
    except RuntimeError:
        pass
    assert len(calls) == count + 2
    assert [request["action"] for request in calls[-2:]] == ["capture", "publish"]
    print(json.dumps(dict(status="passed", checks=["actual staged request path3/7/3 and cleanup",
          "F17 drift stops before publication", "publisher failure propagates without retry"],
          runtime=False, build=False)))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("stage", choices=["offline", "prepare", "B", "A2", "cleanup"])
    args = parser.parse_args()
    if args.stage == "offline":
        offline()
        return
    state_path = EVIDENCE / "server/prepared-case.json"
    trial = Trial()
    if args.stage == "prepare":
        assert not state_path.exists()
        result = trial.prepare()
        with state_path.open("x") as output:
            json.dump(result, output, indent=2)
    else:
        saved = json.loads(state_path.read_text())
        if args.stage in ("B", "A2"):
            gate = "A-playable" if args.stage == "B" else "B-results-visible"
            evidence = json.loads((EVIDENCE / "client" / (gate + ".json")).read_text())
            assert evidence["qualified"] is True and evidence["session"] == saved["session"]
            result = trial.phase(saved, "B-results7" if args.stage == "B" else "A2-playing3",
                                 7 if args.stage == "B" else 3)
        else:
            result = trial.cleanup(saved)
    print(json.dumps(result, indent=2))


if __name__ == "__main__":
    main()
