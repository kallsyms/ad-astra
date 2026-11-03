"""Install the fixed trial templates only into the new owned source copy."""

from pathlib import Path
import difflib
import hashlib
import json
import shutil
import subprocess


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
SOURCE = ROOT / "attack-source"
STAGING = ROOT / "evidence/attack-probe-staging-001"
PINNED_METADATA = "4c8e6a4cc78f82ef0452ede52db6384d174d7264ba465fb3d8ed89068a0c0dd1"
WORLD_FIXTURE = ROOT / "evidence/cases/eq-world-stat-provider-source-002/world-frame-52.body.bin"
WORLD_SHA = "9fb7649c6dcda3df7a51d27c8e7ae83a93af43b9d1d8791bc3dc00607128d4a9"


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    if not SOURCE.is_dir() or SOURCE.resolve() != SOURCE:
        raise RuntimeError("expected exact independent owned attack-source")
    target = SOURCE / "v2/internal/bap/stored_metadata.go"
    if digest(target) != PINNED_METADATA:
        raise RuntimeError("World producer differs from frozen baseline")
    if list((SOURCE / "v2/internal/bap").glob("visual_semantics*fixture*")):
        raise RuntimeError("unexpected inherited private probe")
    if digest(WORLD_FIXTURE) != WORLD_SHA:
        raise RuntimeError("original World fixture differs")
    formatter = shutil.which("gofmt")
    if formatter is None:
        raise RuntimeError("native gofmt missing; no source edit or build attempted")
    helper = target.with_name("visual_attack_fixture.go")
    test = target.with_name("visual_attack_fixture_test.go")
    fixture = target.parent / "testdata/visual_attack_world.body"
    receipt = STAGING / "staging-receipt.json"
    if any(path.exists() for path in (helper, test, fixture, receipt)):
        raise RuntimeError("refuse existing installed outputs")
    before = target.read_text()
    prepare_anchor = "\tvar stats SchemaBitWriter\n"
    finish_anchor = "\treturn body, nil\n}\n"
    if before.count(prepare_anchor) != 1 or before.count(finish_anchor) != 1:
        raise RuntimeError("producer anchors are not unique")
    after = before.replace(prepare_anchor,
        "\tpreparedVisualAttack, err := visualAttackTrial.prepare(c, items, talents, weaponStats)\n"
        "\tif err != nil {\n\t\treturn nil, err\n\t}\n" + prepare_anchor)
    after = after.replace(finish_anchor,
        "\tif err := preparedVisualAttack.recordBuilderOutput(body); err != nil {\n"
        "\t\treturn nil, fmt.Errorf(\"Attack trial builder journal: %w\", err)\n\t}\n" + finish_anchor)
    (STAGING / "stored_metadata.before.go.txt").write_text(before)
    target.write_text(after)
    helper.write_bytes((STAGING / "visual_attack_fixture.go.tmpl").read_bytes())
    test.write_bytes((STAGING / "visual_attack_fixture_test.go.tmpl").read_bytes())
    fixture.parent.mkdir(exist_ok=True)
    shutil.copyfile(WORLD_FIXTURE, fixture)
    subprocess.run([formatter, "-w", str(target), str(helper), str(test)], check=True)
    delta = "".join(difflib.unified_diff(before.splitlines(True), target.read_text().splitlines(True),
        fromfile="baseline/v2/internal/bap/stored_metadata.go",
        tofile="private/v2/internal/bap/stored_metadata.go"))
    (STAGING / "stored_metadata.diff").write_text(delta)
    result = {
        "source": str(SOURCE), "baseline_metadata_sha256": PINNED_METADATA,
        "files": [{"path": str(path.relative_to(SOURCE)), "bytes": path.stat().st_size,
                   "sha256": digest(path)} for path in (target, helper, test, fixture)],
        "delta_sha256": digest(STAGING / "stored_metadata.diff"),
        "fixture_original": str(WORLD_FIXTURE), "fixture_sha256": WORLD_SHA,
        "scope": "Typed World stat producer only, exact fixed fixture and5/100/5. "
                 "Builder receipt is not a transport acknowledgement. No production tree, "
                 "server/runtime, DB or guest memory mutation; no Go tests/build attempted.",
    }
    receipt.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(result, indent=2))


if __name__ == "__main__":
    main()
