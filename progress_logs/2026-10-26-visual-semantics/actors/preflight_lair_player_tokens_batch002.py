#!/usr/bin/env python3
"""Run the complete token batch against host/native command stubs."""
import copy
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import tempfile
from unittest.mock import patch

import run_lair_player_tokens002 as runner


HERE = Path(__file__).resolve().parent
BINARY = "1" * 64


def exercise(failure=None, merge=False):
    with tempfile.TemporaryDirectory(prefix="lair-player-tokens-offline-") as temporary:
        root = Path(temporary)
        out = root / "probe/player-tokens002"
        out.mkdir(parents=True)
        pose = dict(position=[32, -136, 6.8], angles=[2.5, 0], quaternion=[0, 0, 1, 0])
        context = dict(qualified=True, pid=3, start_ticks=5, guardian=7, current=152, player=pose,
                       player_after=pose, component_handle=11, target=dict(entity_handle="03fb802e"),
                       controller=dict(generation=1, enabled=1, sensed=[1, 0]),
                       native_filter=dict(required=1, key="4c63792c", family=33, index=67))
        native = dict(tokens=[11, runner.TOKEN, 22], player_resource_handle=31, provider_handle=32,
                      provider_offset=0x180, character_key="200000000ef35ec8", sensor_handle=33,
                      sensor_header=[0x4786C0E0, 0x0C000005, 0x80802C30, 0x808022A5],
                      selector=0x80800952, non_token_authority_words=[0, 1, 2])
        (out / "qualified-console.json").write_text(json.dumps(context))
        token_context = copy.deepcopy(context)
        token_context["native"] = copy.deepcopy(native)
        (out / "qualified-tokens.json").write_text(json.dumps(token_context))
        (root / "oracle.png").write_bytes(b"offline image stub")
        (out / "positive-oracle.json").write_text(json.dumps(dict(prompt="Deploy Ghost", session="owned",
            image="oracle.png", sha256=hashlib.sha256((root / "oracle.png").read_bytes()).hexdigest())))
        player = dict(CharacterKey=0x200000000EF35EC8, Core=dict(ContentOrdinal=19), Level=53.5,
                      ObjectTokens=[11, runner.TOKEN, 22], Team=2)
        state = dict(retained=copy.deepcopy(player), effective=copy.deepcopy(player),
                     console=dict(generation=1, enabled=True), filter=dict(Predicates=[dict(Hash=runner.TOKEN)]))
        if merge:
            state["retained"]["Level"] = 40
        original = copy.deepcopy(state)
        baselines, requests, images, reads = {}, [], [], []

        def stub(command, **kwargs):
            nonlocal state
            if command[0] == sys.executable:
                item = json.loads(kwargs["input"])
                requests.append(copy.deepcopy(item))
                assert item["expected_session_id"] == "owned" and item["domain"] == "player_tokens"
                assert (item["registry"], item["family"], item["sensor_name"]) == (0x4786C0E0, 12, "players[0]")
                result = dict(session_id="owned", catalog="devils-lair", activity="owned-activity", generation=1,
                              occurrence=2, epoch=0, current=dict(Index=152), character_key="200000000ef35ec8")
                if item["action"] == "capture":
                    assert item["baseline_id"] not in baselines
                    baselines[item["baseline_id"]] = copy.deepcopy(state)
                    result["baseline"] = copy.deepcopy(state)
                    status = "observed"
                else:
                    if failure == "uncertain" and "B-remove" in item["case_id"]:
                        return subprocess.CompletedProcess(command, 2, stderr="offline publication refusal")
                    result["before"] = copy.deepcopy(state)
                    saved = baselines[item["baseline_id"]]["effective"]["ObjectTokens"]
                    desired = saved if item["action"] == "restore" or item["value"] else [token for token in saved if token != runner.TOKEN]
                    state["effective"]["ObjectTokens"] = copy.deepcopy(desired) or None
                    state["retained"] = copy.deepcopy(state["effective"])
                    if failure == "unrelated" and "B-remove" in item["case_id"]:
                        state["retained"]["Team"] = state["effective"]["Team"] = 4
                    result["committed"] = copy.deepcopy(state["retained"])
                    status = "written"
                json.dump(dict(binary_sha256=BINARY, status=status, result=result), kwargs["stdout"])
                return subprocess.CompletedProcess(command, 0, stderr="")
            assert command[:2] == ["docker", "exec"]
            if "--output" in command:
                path = root / command[command.index("--output") + 1].removeprefix("/run/evidence/")
                value = copy.deepcopy(context)
                if "read_lair_player_tokens.py" in " ".join(command):
                    expected = state["effective"]["ObjectTokens"] or []
                    assert json.loads(command[command.index("--tokens") + 1]) == expected
                    assert command[command.index("--character") + 1] == "0x200000000ef35ec8"
                    value["native"] = copy.deepcopy(native)
                    value["native"]["tokens"] = expected
                    if failure == "native drift" and path.parent.name == "B-removed":
                        value["native"]["non_token_authority_words"][0] = 99
                else:
                    assert command[command.index("--required") + 1] == "1"
                    assert command[command.index("--reference") + 1] == "authored"
                if failure == "pose" and path.parent.name == "B-removed":
                    value["player_after"]["position"][0] += 1
                path.write_text(json.dumps(value))
                reads.append(str(path))
            else:
                assert "screenshot" in command
                path = root / command[command.index("screenshot") + 1].removeprefix("/run/evidence/")
                path.write_bytes(b"offline screenshot stub")
                images.append(str(path))
            return subprocess.CompletedProcess(command, 0)

        failed = False
        with patch.object(runner, "ROOT", root), patch.object(runner, "OUT", out), \
                patch.object(runner.subprocess, "run", side_effect=stub), patch.object(runner.time, "sleep"), \
                patch.object(sys, "argv", ["batch", "--session", "owned", "--binary-sha", BINARY]):
            try:
                runner.main()
            except RuntimeError:
                failed = True
        assert failed == (failure is not None)
        if failed:
            assert (out / "case001/failure.json").exists()
            assert not any("C-restore" in item["case_id"] for item in requests)
        else:
            assert state["retained"] == original["effective"] and state["effective"] == original["effective"]
            assert len(requests) == 5 and len(images) == 4 and len(reads) == 16
            assert (out / "case001/completed.json").exists()
        return dict(failure=failure, merge=merge, rejected=failed, requests=len(requests), images=len(images), native_reads=len(reads))


if __name__ == "__main__":
    result = dict(scope="Full host batch executed with stubs only; no native/server/controller actions.",
                  runner_sha256=hashlib.sha256((HERE / "run_lair_player_tokens002.py").read_bytes()).hexdigest(),
                  outcomes=[exercise(), exercise(merge=True)] + [exercise(failure) for failure in (
                      "uncertain", "unrelated", "native drift", "pose")])
    with (HERE / "player-tokens-batch-offline-preflight004.json").open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    print(json.dumps(result))
