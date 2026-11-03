"""Stage the authorized narrow roster arrangement control in its owned clean copy."""

import difflib
import hashlib
import json
import shutil
import subprocess
from pathlib import Path


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
SOURCE = ROOT / "roster-arrangement-source"
STAGE = ROOT / "evidence/roster-arrangement-stage001"
BASE = {
    "server.go": "652f4e67e8272882e7ff1860053aa90e4e12f877c0637455e3d9a23d467b105c",
    "roster.go": "9a92416b983fb2a8b60cfae77a29edbb44f29d6cc9a239d29ec3f2e9e98d8c22",
    "roster_equipment.go": "d76d207c3022a82573db6764adbc1e5b85c1a3fb82137dc4752d4b2a6dd36506",
}


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def replace_once(text, before, after):
    assert text.count(before) == 1, before
    return text.replace(before, after)


def main():
    for suffix in ("server", "client"):
        state = json.loads(subprocess.check_output([
            "docker", "inspect", "d1-visual-semantics-equipment-20261026-" + suffix]))[0]["State"]
        assert not state["Running"] and state["Pid"] == 0
    package = SOURCE / "v2/internal/bap"
    original = {}
    for name, expected in BASE.items():
        assert sha(package / name) == expected, name
        original[name] = (package / name).read_text()
    server = replace_once(
        original["server.go"],
        "\t\ts.consumePendingCreateRoster()\n\t\tmessage, err := s.characterRosterMessage(ctx, plain.Context)",
        "\t\ts.consumePendingCreateRoster()\n"
        "\t\tif handled, err := s.visualRosterArrangementResponse(ctx, plain.Context); handled || err != nil {\n"
        "\t\t\treturn err\n\t\t}\n"
        "\t\tmessage, err := s.characterRosterMessage(ctx, plain.Context)")
    roster = replace_once(
        original["roster.go"],
        "func buildRosterCard(c db.Character, key uint64, items ...db.Item) ([]byte, error) {",
        "func buildRosterCard(c db.Character, key uint64, items ...db.Item) ([]byte, error) {\n"
        "\treturn buildRosterCardWithArrangementControl(c, key, nil, items...)\n}\n\n"
        "func buildRosterCardWithArrangementControl(c db.Character, key uint64, control *visualRosterArrangementControl, items ...db.Item) ([]byte, error) {")
    roster = replace_once(
        roster,
        "writeRosterEquipment(&w, c, items)",
        "writeRosterEquipmentWithArrangementControl(&w, c, items, control)")
    equipment = replace_once(
        original["roster_equipment.go"],
        "func writeRosterEquipment(w *SchemaBitWriter, c db.Character, items []db.Item) error {",
        "func writeRosterEquipment(w *SchemaBitWriter, c db.Character, items []db.Item) error {\n"
        "\treturn writeRosterEquipmentWithArrangementControl(w, c, items, nil)\n}\n\n"
        "func writeRosterEquipmentWithArrangementControl(w *SchemaBitWriter, c db.Character, items []db.Item, control *visualRosterArrangementControl) error {")
    equipment = replace_once(
        equipment,
        "\tw.WriteBit(true)\n\tfor _, e := range slots {",
        "\tif control != nil {\n"
        "\t\trecord, err := control.record(c, slots[3])\n"
        "\t\tif err != nil {\n\t\t\treturn err\n\t\t}\n"
        "\t\tslots[3] = record\n\t}\n"
        "\tw.WriteBit(true)\n\tfor _, e := range slots {")
    additions = {
        "private-roster-arrangement-fixture.go.txt": "visual_semantics_roster_arrangement_fixture.go",
        "private-roster-arrangement-fixture-test.go.txt": "visual_semantics_roster_arrangement_fixture_test.go",
        "data.json": "testdata/visual_roster_arrangement_data.json",
        "original-card.json": "testdata/visual_roster_arrangement_original.json",
        "native-oracle.json": "testdata/visual_roster_arrangement_oracle.json",
    }
    for target in additions.values():
        assert not (package / target).exists(), target
    (package / "server.go").write_text(server)
    (package / "roster.go").write_text(roster)
    (package / "roster_equipment.go").write_text(equipment)
    for source, target in additions.items():
        shutil.copy2(STAGE / source, package / target)
    goroot = subprocess.check_output(["go", "env", "GOROOT"], text=True).strip()
    files = [package / name for name in BASE]
    files += [package / name for name in additions.values() if name.endswith(".go")]
    subprocess.run([goroot + "/bin/gofmt", "-w", *map(str, files)], check=True)
    changes, patch = [], []
    for name in list(BASE) + list(additions.values()):
        path = package / name
        before = original.get(name, "")
        changes.append({"path": "v2/internal/bap/" + name,
                        "before_sha256": BASE.get(name), "after_sha256": sha(path)})
        if name.endswith(".go"):
            patch.extend(difflib.unified_diff(before.splitlines(keepends=True), path.read_text().splitlines(keepends=True),
                                            fromfile="BASE/v2/internal/bap/" + name,
                                            tofile="PRIVATE/v2/internal/bap/" + name))
    (STAGE / "private-overlay001.diff").write_text("".join(patch))
    for source, target in additions.items():
        if target.endswith(".go"):
            shutil.copy2(package / target, STAGE / source)
    receipt = {"baseline_source_digest": "c3faedefcc58f0a0f5ae0cef5f372ff08af4d67a7598bc02b76adf0d3bbd1659",
               "changes": changes, "patch_sha256": sha(STAGE / "private-overlay001.diff"),
               "status": "Staged/gofmt only; no tests, build or runtime yet.",
               "scope": "Exact owned00ce roster response. Private typed chest arrangement197/780/197, no DB mutation, no generic endpoint. Missing request uses ordinary handler."}
    (STAGE / "stage-receipt001.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps(receipt, indent=2))


if __name__ == "__main__":
    main()
