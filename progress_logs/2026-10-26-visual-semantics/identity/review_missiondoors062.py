"""Independently check a proposed door-contract fingerprint refresh.

Only temporary contract copies are patched. Source files are read, and gofmt
receives reversed naming edits through stdin; no shared files are changed.
"""

import hashlib
import json
from pathlib import Path
import re
import shutil
import subprocess
import tempfile


ROOT = Path(__file__).resolve().parents[3]
BASE = ROOT / "progress_logs/2026-10-26-visual-semantics/infrastructure/missiondoors-fingerprint-review005"


def digest(data):
    return hashlib.sha256(data).hexdigest()


def reverse_names(text):
    text = re.sub(r"\bParameterIndex\b", "Operation", text)
    return re.sub(r"\bSpawnGroupName\b", "SpawnPointName", text)


def formatted(text):
    return subprocess.check_output(["gofmt"], input=text.encode())


def main():
    review = json.loads((BASE / "review005.json").read_text())
    mechanical = []
    source_pins = []
    for change in review["changes"]:
        path = change["path"]
        current = (ROOT / path).read_bytes()
        old = subprocess.check_output([
            "git", "show", review["baseline_git_commit"] + ":" + path], cwd=ROOT)
        assert digest(current) == change["current_sha256"], path
        assert digest(old) == change["expected_sha256"], path
        source_pins.append(dict(path=path, sha256=digest(current)))
        if change["partition"] == "mechanical-approved-name-migration":
            assert formatted(reverse_names(current.decode())) == old, path
            mechanical.append(path)
    assert len(mechanical) == 11

    path = "v2/internal/bap/guardian_effect_commands.go"
    text = (ROOT / path).read_text()
    text, removed = re.subn(
        r"^\s*Cinematic:\s+cinematic(?:Start|Stop|Clear),\n", "", text,
        flags=re.MULTILINE)
    assert removed == 4
    # Restrict the field reversal to the cinematic type; ActorCommandChanges
    # has a distinct Revision field that must remain unchanged.
    text, renamed = re.subn(
        r"\bRevision:\s+CinematicRevision\(", "Phase: CinematicPhase(", text)
    assert renamed == 4
    old = subprocess.check_output([
        "git", "show", review["baseline_git_commit"] + ":" + path], cwd=ROOT)
    assert formatted(reverse_names(text)) == old

    differences = []

    def compare(before, after, contract, path=()):
        assert type(before) is type(after), path
        if isinstance(before, dict):
            assert list(before) == list(after), path
            for key in before:
                if key == "sha256" and before[key] != after[key]:
                    differences.append(dict(
                        contract=contract, source=before["path"],
                        before=before[key], after=after[key]))
                else:
                    compare(before[key], after[key], contract, path + (key,))
        elif isinstance(before, list):
            assert len(before) == len(after), path
            for index, (left, right) in enumerate(zip(before, after)):
                compare(left, right, contract, path + (index,))
        else:
            assert before == after, path

    outputs = []
    with tempfile.TemporaryDirectory(prefix="d1-door-review062-") as temporary:
        target = Path(temporary)
        for change in review["candidate_contracts"]:
            path = Path(change["path"])
            (target / path).parent.mkdir(parents=True, exist_ok=True)
            shutil.copy2(ROOT / path, target / path)
        applied = subprocess.run([
            "patch", "-s", "-p1", "-d", str(target), "-i",
            str(BASE / "contract-refresh-candidate005.patch")],
            capture_output=True, text=True)
        assert applied.returncode == 0, (applied.stdout, applied.stderr)
        for change in review["candidate_contracts"]:
            path = Path(change["path"])
            before = (ROOT / path).read_bytes()
            after = (target / path).read_bytes()
            assert digest(before) == change["before_sha256"]
            assert digest(after) == change["candidate_sha256"]
            pattern = rb'("sha256": ")[0-9a-f]{64}("\s*)'
            assert re.sub(pattern, rb"\1SHA\2", before) == re.sub(pattern, rb"\1SHA\2", after)
            compare(json.loads(before), json.loads(after), str(path))
            outputs.append(dict(path=str(path), candidate_sha256=digest(after)))
    assert len(differences) == 110
    expected = {change["path"]: (change["expected_sha256"], change["current_sha256"])
                for change in review["changes"]}
    assert {change["source"] for change in differences} == set(expected)
    assert all((change["before"], change["after"]) == expected[change["source"]]
               for change in differences)
    catalog = json.loads((ROOT / "v2/internal/missiondoors/testdata/story-doors.json").read_text())
    guardian = next(activity for activity in catalog["activities"]
                    if activity["kind"] == "guardian-intro")
    assert guardian["review_status"] == "unresolved" and len(guardian["gates"]) == 1
    gate = guardian["gates"][0]
    assert gate["commands"] == [] and gate["far_side_events"] == []
    assert gate["controller_keys"] == ["fc0e45a3:4:0"]
    print(json.dumps(dict(
        status="passed independent read-only fingerprint controls",
        mechanical_reverse_exact=mechanical,
        guardian_four_intents_reverse_exact=True,
        changed_digest_occurrences=len(differences), unique_source_paths=len(expected),
        non_digest_contract_bytes_held=True, guardian_unresolved_held=True,
        outputs=outputs, source_pins=source_pins,
        review_sha256=digest((BASE / "review005.json").read_bytes()),
        checker_sha256=digest(Path(__file__).read_bytes())), indent=2))


if __name__ == "__main__":
    main()
