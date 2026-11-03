"""Stage only the fixed typed Primary-pattern control in a clean owned copy."""

import difflib
import hashlib
import json
from pathlib import Path
import shutil
import subprocess


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
SOURCE = ROOT / "world-weapon-pattern-source"
STAGE = ROOT / "evidence/world-weapon-pattern-stage001"
BASE = {
    "resource_state.go": "b8e7dac12e1f7b93b991fd1e639af2bf3529a099b77ff2589d3bf805934c5319",
    "equipment_projection.go": "96f7f8b0d5409d727e844e5754eae9340a0946f192b2d3b4aaf15b8b47deb988",
}


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def once(text, before, after):
    assert text.count(before) == 1, before
    return text.replace(before, after)


def main():
    for role in ("server", "client"):
        state = json.loads(subprocess.check_output([
            "docker", "inspect", "d1-visual-semantics-equipment-20261026-" + role]))[0]["State"]
        assert not state["Running"] and state["Pid"] == 0
    package = SOURCE / "v2/internal/bap"
    original = {}
    for name, digest in BASE.items():
        assert sha(package / name) == digest
        original[name] = (package / name).read_text()
    resource = once(
        original["resource_state.go"],
        "func (s WorldCharacterState) Marshal() ([]byte, error) {",
        "func (s WorldCharacterState) Marshal() ([]byte, error) {\n"
        "\treturn visualWeaponPatternTrial.world(s)\n}\n\n"
        "func (s WorldCharacterState) marshalWithWeaponPatternControl(control *visualWeaponPatternControl) ([]byte, error) {")
    resource = once(
        resource,
        "buildGameplayEquipmentBody(s.Investment.Items, s.Investment.Character.Class)",
        "buildGameplayEquipmentBodyWithPatternControl(s.Investment.Items, control, s.Investment.Character.Class)")
    equipment = once(
        original["equipment_projection.go"],
        "func buildGameplayEquipmentBody(items []db.Item, classes ...string) ([]byte, error) {",
        "func buildGameplayEquipmentBody(items []db.Item, classes ...string) ([]byte, error) {\n"
        "\treturn buildGameplayEquipmentBodyWithPatternControl(items, nil, classes...)\n}\n\n"
        "func buildGameplayEquipmentBodyWithPatternControl(items []db.Item, control *visualWeaponPatternControl, classes ...string) ([]byte, error) {")
    start = equipment.index("func buildGameplayEquipmentBodyWithPatternControl")
    equipment = equipment[:start] + once(
        equipment[start:],
        "\tvar w SchemaBitWriter\n",
        "\tif control != nil {\n"
        "\t\tprimary, ok := slots[6]\n"
        "\t\tif !ok {\n\t\t\treturn nil, fmt.Errorf(\"fixed Primary slot is absent\")\n\t\t}\n"
        "\t\tprojected, err := control.record(primary)\n"
        "\t\tif err != nil {\n\t\t\treturn nil, err\n\t\t}\n"
        "\t\tslots[6] = projected\n\t}\n"
        "\tvar w SchemaBitWriter\n")
    additions = {
        "private-world-weapon-pattern.go.txt": "visual_weapon_pattern_fixture.go",
        "private-world-weapon-pattern-test.go.txt": "visual_weapon_pattern_fixture_test.go",
        "original-context.json": "testdata/visual_weapon_pattern_context.json",
        "original-world.body": "testdata/visual_weapon_pattern_world.body",
    }
    for name in additions.values():
        assert not (package / name).exists(), name
    (package / "resource_state.go").write_text(resource)
    (package / "equipment_projection.go").write_text(equipment)
    for name, target in additions.items():
        shutil.copy2(STAGE / name, package / target)
    goroot = subprocess.check_output(["go", "env", "GOROOT"], text=True).strip()
    paths = [package / name for name in [*BASE, *additions.values()] if name.endswith(".go")]
    subprocess.run([goroot + "/bin/gofmt", "-w", *map(str, paths)], check=True)
    patch = []
    changes = []
    for name in [*BASE, *additions.values()]:
        path = package / name
        changes.append({"path": "v2/internal/bap/" + name,
                        "before_sha256": BASE.get(name), "after_sha256": sha(path)})
        if name.endswith(".go"):
            patch.extend(difflib.unified_diff(original.get(name, "").splitlines(keepends=True),
                                            path.read_text().splitlines(keepends=True),
                                            fromfile="BASE/v2/internal/bap/" + name,
                                            tofile="PRIVATE/v2/internal/bap/" + name))
    (STAGE / "private-overlay001.diff").write_text("".join(patch))
    for name, target in additions.items():
        if target.endswith(".go"):
            shutil.copy2(package / target, STAGE / name)
    receipt = {
        "baseline_source_digest": "c3faedefcc58f0a0f5ae0cef5f372ff08af4d67a7598bc02b76adf0d3bbd1659",
        "changes": changes, "overlay_sha256": sha(STAGE / "private-overlay001.diff"),
        "status": "Staged/gofmt only; tests/build/runtime not yet started.",
        "scope": "Typed owned World Primary pattern5/8/5. Full ordinary and treatment body hashes pin all other fields. Missing request uses ordinary construction. Builder journal explicitly does not claim delivery; original traffic/native application remain mandatory before real input.",
    }
    (STAGE / "stage-receipt001.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps(receipt, indent=2))


if __name__ == "__main__":
    main()
