#!/usr/bin/env python3
"""Freeze the closed, owned Moon capture release trial; never controls a client."""
import hashlib
import json
from pathlib import Path
import shutil
import subprocess


ROOT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001")
HOST_ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/actors")
RUN = ROOT / "probe/capture-reset013"
BASELINE = "380c4073acf966154d2d75dba9fe03954526415df6143dc7d362aca8ba3ef0ab"


def digest(path):
    result = hashlib.sha256()
    with path.open("rb") as source:
        for block in iter(lambda: source.read(1024 * 1024), b""):
            result.update(block)
    return result.hexdigest()


def write_new(path, value):
    if path.exists():
        assert json.loads(path.read_text()) == value, path
        return
    with path.open("x") as out:
        json.dump(value, out, indent=2)
        out.write("\n")


def freeze(source, target):
    if target.exists():
        assert digest(source) == digest(target), target
    else:
        shutil.copyfile(source, target)


def main():
    closure = json.loads((RUN / "automatic-closure.json").read_text())
    assert closure["status"] == "completed"
    assert [step["code"] for step in closure["teardown"]] == [0, 0, 0, 0]
    assert digest(HOST_ROOT / "server/server.sqlite") == BASELINE
    launchers = {
        "start-server.sh": "d22148468730bbd4b209429827f6f2bbef207af55739212c0687c0c68d2526fa",
        "start-game.sh": "7e1a83657d5c63bd6cb016abd467f821687d915cbc75e55e75b6fc07eed73b1e",
    }
    for name, expected in launchers.items():
        assert digest(HOST_ROOT / name) == expected
    states = json.loads(subprocess.check_output([
        "docker", "inspect", "--format", "{{json .State}}",
        "d1-visual-semantics-actors-20261026-server",
    ], text=True))
    client_state = json.loads(subprocess.check_output([
        "docker", "inspect", "--format", "{{json .State}}",
        "d1-visual-semantics-actors-20261026-client",
    ], text=True))
    assert states["Status"] == client_state["Status"] == "exited"
    write_new(RUN / "closed-state-verification.json", dict(
        server=states, client=client_state, baseline_DB_sha256=BASELINE,
        restored_launcher_sha256=launchers,
        limit="Only the two owned slot B containers were inspected and stopped."))

    frozen = RUN / "source-used"
    frozen.mkdir(exist_ok=True)
    fixture = json.loads((RUN / "fixture-launcher.json").read_text())
    for name, expected in fixture["helper_hashes"].items():
        source = ROOT / "tools" / name
        assert digest(source) == expected
        freeze(source, frozen / name)
    for name in ("record_local_docker.py", "route_local_docker.py",
                 "moon_patrol_warsat_approach_after_ground.json"):
        freeze(ROOT / "tools" / name, frozen / name)
    freeze(HOST_ROOT / "client/rpcs3/RPCS3.log", frozen / "runtime-RPCS3.log")
    freeze(HOST_ROOT / "client/rpcs3/config.yml", frozen / "runtime-config.yml")

    requests = RUN / "original-requests"
    requests.mkdir(exist_ok=True)
    for path in sorted((ROOT / "probe/requests").glob("CAPTURE004*.json")):
        freeze(path, requests / path.name)
    assert len(list(requests.iterdir())) == 5
    journal = ROOT / "probe/receipts.jsonl"
    selected = [line for line in journal.read_text().splitlines()
                if json.loads(line).get("case_id", "").startswith("CAPTURE004")]
    assert len(selected) == 9  # One capture, four planned rows, four whole-write rows.
    with (RUN / "original-receipt-journal-extract.jsonl").open("x") as out:
        out.write("\n".join(selected) + "\n")
    write_new(RUN / "receipt-extract-provenance.json", dict(
        source=str(journal), source_sha256=digest(journal),
        selection="Unmodified complete JSONL lines whose case_id begins CAPTURE004.",
        lines=len(selected)))

    rows = [json.loads(line) for line in (RUN / "case001/native.jsonl").read_text().splitlines()]
    assert len(rows) == 34 and all(row["ready"] for row in rows)
    first = rows[0]
    held = ("player", "player_after", "target", "target_after", "identity_after", "source_after")
    for row in rows:
        for key in held:
            assert row[key] == first[key], (row["phase"], key)
        native = row["native"]
        assert native["raw_contact_mask"] == native["effective_contact_mask"] == 1
        assert native["contested"] == 0 and native["owner_team"] == 254
        assert native["revision"] == 1 and native["owner_reset"] == 0
        assert native["filter"] == [0x25211add, 33, 222]
        assert native["elapsed_seconds"] < 18
    phases = {}
    for row in rows:
        native = row["native"]
        summary = phases.setdefault(row["phase"], dict(samples=0, observations=[]))
        summary["samples"] += 1
        summary["observations"].append({key: native[key] for key in (
            "reset_revision", "hold_reset", "remaining_fixed", "rate_selector",
            "capturing_team", "elapsed_seconds", "percent")})
    write_new(RUN / "native-summary.json", dict(
        samples=len(rows), process=first["process"], guardian=first["guardian"],
        player=first["player"], target=first["target"], phases=phases,
        held="Full before/after player, target, component identity and source objects match in all 34 coherent samples; raw/effective contact 1 and uncontested 0.",
        limit="Player vitality was not sampled; no health or immunity inference."))

    paths = sorted(path for path in RUN.rglob("*") if path.is_file())
    paths += [ROOT / "client/capture-reset013-original.mp4",
              ROOT / "client/capture-reset013-stdout.log"]
    paths += sorted(path for path in (ROOT / "server/traces-build11-capture-reset013").rglob("*")
                    if path.is_file())
    manifest = dict(
        status="Completed release-only sequence; awaiting independent root review.",
        root=str(ROOT), source_ids=["sym_a1e9d427ec0e528809123b1b", "sym_48e9707c3217e36d7e8ed67f"],
        canonical_ids=["actors::go.bap.ObjectCaptureArgument.ResetRevision",
                       "actors::go.bap.ObjectCaptureArgument.HoldReset"],
        build_sha256=fixture["binary_sha256"], baseline_DB_sha256=BASELINE,
        baseline_launchers=launchers,
        claim="The complementary release window has ordinary positive progress, a newer true hold, and false plus a sole newer revision followed by resumed progress. Combine only with the separately preserved 011 controls after independent review.",
        limits=["Monotonic cleanup restores HoldReset false; original revision and elapsed time are not restored.",
                "No lower, negative or wrapping comparator claim, global capture Revision behavior, sensed-field control, earned event completion or broader capture modes.",
                "The held capture label disappears; it does not visibly display an explicit zero. The unrelated Level Up overlay and renderer artifacts remain outside this claim."],
        artifacts=[dict(path=str(path.relative_to(ROOT)), sha256=digest(path), bytes=path.stat().st_size)
                   for path in paths])
    write_new(RUN / "sealed-release-manifest.json", manifest)
    print(json.dumps(dict(path=str(RUN / "sealed-release-manifest.json"),
                          sha256=digest(RUN / "sealed-release-manifest.json"),
                          artifacts=len(paths), samples=len(rows))))


if __name__ == "__main__":
    main()
