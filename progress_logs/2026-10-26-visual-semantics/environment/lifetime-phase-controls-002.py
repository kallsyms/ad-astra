#!/usr/bin/env python3
"""One row3 F16-only Restoration Phase3/7/3 case, using the existing typed publisher."""
import argparse
import copy
import hashlib
import json
import os
from pathlib import Path
import time


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/environment")
EVIDENCE = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/lifetime-phase-002")
JOURNAL = EVIDENCE.parent / "environment-live-v3/server/probe-receipts.jsonl"
REQUEST = ROOT / "server/environment-probe-request.json"
PREFIX = "ENV-LIFETIME-PHASE-002-"
EMPTY = 0x811C9DC5


def lifetime_fixture():
    return dict(Phase=3, Unknown01=0, Unknown02=False, PhaseIndex=3,
                PhaseHash=EMPTY, MapBubble=-1,
                Parameters=[dict(Key=0x6620573F, Value=dict(Boolean=True))],
                Unknown4C4=0, SpawnOverrideSlice=-1, SpawnPointName=EMPTY,
                Unknown4D0=False, Unknown4D4=0, Unknown4D8=-1,
                Source=dict(Registry=EMPTY, Family=-1, Index=-1),
                Unknown4E4=EMPTY, Unknown4E8=None)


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

    def require_no_owned_timer(self, label):
        result = self.request(label, "inspect")
        assert result["session_id"] == self.session
        assert result["character_key"] == "200000000ef35ec8" and result["current"]["Index"] == 56
        assert "4786c0e0:17:2" not in result["states"], "F17 gained retained authority"
        return result

    def prepare(self):
        scope = self.request("inspect", "inspect")
        assert scope["catalog"] == "restoration" and scope["character_key"] == "200000000ef35ec8"
        assert scope["current"]["Index"] == 56
        self.session = scope["session_id"]
        assert "4786c0e0:17:2" not in scope["states"]
        life_id, original_life, _ = self.capture("original-life")
        desired = lifetime_fixture()
        desired["MapBubble"] = 7
        self.request("setup-life-playing", "setup", baseline=life_id, setup_state=desired)
        measured_id, life, life_scope = self.capture("prepared-A")
        # Empty [] and null vectors serialize identically; the private Go
        # guard independently requires equality of the entire native record.
        comparison = copy.deepcopy(life)
        assert comparison["Unknown4E8"] in (None, [])
        comparison["Unknown4E8"] = None
        assert comparison == desired
        self.require_no_owned_timer("A-held-no-owned-timer")
        result = self.request("A-control3", "publish", baseline=measured_id, field="/Phase", value=3)
        assert result["committed"] == life
        return dict(session=self.session, original_life_id=life_id,
                    original_life=original_life, measured_id=measured_id,
                    life=life, scope=life_scope)

    def phase(self, saved, label, value):
        self.session = saved["session"]
        self.require_no_owned_timer(label + "-held-no-owned-timer")
        result = self.request(label, "publish", baseline=saved["measured_id"], field="/Phase", value=value)
        committed = result["committed"]
        assert committed["Phase"] == value and control(committed) == control(saved["life"])
        return result

    def cleanup(self, saved):
        self.session = saved["session"]
        self.request("cleanup-life-original", "restore", baseline=saved["original_life_id"])


def offline():
    calls = []
    current = {"lifetime": lifetime_fixture()}
    baselines = {}
    context = dict(character_key="200000000ef35ec8", current=dict(Index=56),
                   catalog="restoration", session_id="offline-only", sensor_sequence=123, states={})

    def send(request):
        calls.append(copy.deepcopy(request))
        assert request["scope"] == "activity" and request["registry"] == 0x4786C0E0
        assert request["domain"] == "lifetime" and request["family"] == 16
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
    context["states"]["4786c0e0:17:2"] = {"Running": True}
    try:
        trial.phase(saved, "must-refuse-drift", 7)
        raise AssertionError("new retained timer accepted")
    except AssertionError as error:
        assert "F17 gained retained authority" in str(error)
    assert len(calls) == count + 1 and calls[-1]["action"] == "inspect"

    context["states"].clear()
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
    assert [request["action"] for request in calls[-2:]] == ["inspect", "publish"]
    print(json.dumps(dict(status="passed", checks=["actual staged request path3/7/3 and cleanup",
          "new owned F17 stops before publication", "publisher failure propagates without retry"],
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
