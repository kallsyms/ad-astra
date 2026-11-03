#!/usr/bin/env python3
"""Stage one reviewable private roster adapter. Never build or launch it."""

import difflib
import hashlib
import json
import shutil
import subprocess
from pathlib import Path


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
SOURCE = ROOT / "material-requirement-source"
TARGET = ROOT / "channel-roster-source"
STAGE = ROOT / "evidence/channel-roster-stage"
BASELINES = {
    "server.go": "82a3a1308ef307d2309c20b110d40b3529c8711de83315ef014912479e8b486c",
    "roster.go": "9a92416b983fb2a8b60cfae77a29edbb44f29d6cc9a239d29ec3f2e9e98d8c22",
    "roster_equipment.go": "d76d207c3022a82573db6764adbc1e5b85c1a3fb82137dc4752d4b2a6dd36506",
}


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def replace_once(text, before, after):
    if text.count(before) != 1:
        raise RuntimeError("exact isolated source anchor changed")
    return text.replace(before, after)


def main():
    for suffix in ("server", "client"):
        state = json.loads(subprocess.check_output([
            "docker", "inspect", "d1-visual-semantics-equipment-20261026-" + suffix]))[0]["State"]
        if state["Running"] or state["Pid"]:
            raise RuntimeError("both owned containers must remain stopped")
    if TARGET.exists():
        raise RuntimeError("private target exists; inspect before any retry")
    for name, expected in BASELINES.items():
        if sha(SOURCE / "v2/internal/bap" / name) != expected:
            raise RuntimeError("qualified material source changed: " + name)
    subprocess.run(["cp", "--reflink=auto", "-a", str(SOURCE), str(TARGET)], check=True)
    package = TARGET / "v2/internal/bap"
    original = {name: (package / name).read_text() for name in BASELINES}
    for name in BASELINES:
        if (package / name).stat().st_ino == (SOURCE / "v2/internal/bap" / name).stat().st_ino:
            raise RuntimeError("source files unexpectedly share an inode")

    text = original["server.go"]
    text = replace_once(text,
        "\t\ts.consumePendingCreateRoster()\n\t\tmessage, err := s.characterRosterMessage(ctx, plain.Context)",
        "\t\ts.consumePendingCreateRoster()\n"
        "\t\tif handled, err := s.visualRosterChannelResponse(ctx, plain.Context); handled || err != nil {\n"
        "\t\t\treturn err\n\t\t}\n"
        "\t\tmessage, err := s.characterRosterMessage(ctx, plain.Context)")
    (package / "server.go").write_text(text)

    text = original["roster.go"]
    signature = "func buildRosterCard(c db.Character, key uint64, items ...db.Item) ([]byte, error) {"
    text = replace_once(text, signature,
        signature + "\n\treturn buildRosterCardWithChannelControl(c, key, nil, items...)\n}\n\n"
        "func buildRosterCardWithChannelControl(c db.Character, key uint64, control *visualRosterChannelControl, items ...db.Item) ([]byte, error) {")
    text = replace_once(text, "writeRosterEquipment(&w, c, items)",
                        "writeRosterEquipmentWithChannelControl(&w, c, items, control)")
    (package / "roster.go").write_text(text)

    text = original["roster_equipment.go"]
    signature = "func writeRosterEquipment(w *SchemaBitWriter, c db.Character, items []db.Item) error {"
    text = replace_once(text, signature,
        signature + "\n\treturn writeRosterEquipmentWithChannelControl(w, c, items, nil)\n}\n\n"
        "func writeRosterEquipmentWithChannelControl(w *SchemaBitWriter, c db.Character, items []db.Item, control *visualRosterChannelControl) error {")
    text = replace_once(text, "\tw.WriteBit(true)\n\tfor _, e := range slots {",
        "\tif err := control.apply(c, &slots); err != nil {\n\t\treturn err\n\t}\n"
        "\tw.WriteBit(true)\n\tfor _, e := range slots {")
    (package / "roster_equipment.go").write_text(text)

    copies = {
        "private-roster-channel-fixture.go.txt": "visual_semantics_roster_channel_fixture.go",
        "private-roster-channel-fixture-test.go.txt": "visual_semantics_roster_channel_fixture_test.go",
        "native-roster-data-fixture.json": "testdata/visual_roster_channel_data.json",
        "native-roster-card-fixture.json": "testdata/visual_roster_channel_original.json",
        "prospective-channel-card-oracle.json": "testdata/visual_roster_channel_oracle.json",
    }
    for name, relative in copies.items():
        target = package / relative
        if target.exists():
            raise RuntimeError("new private file already exists: " + relative)
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(STAGE / name, target)
    go_files = [package / name for name in BASELINES]
    go_files += [package / relative for relative in copies.values() if relative.endswith(".go")]
    subprocess.run(["gofmt", "-w", *map(str, go_files)], check=True)
    changed = []
    patch = []
    for path in sorted(TARGET.rglob("*")):
        if not path.is_file():
            continue
        relative = path.relative_to(TARGET)
        source = SOURCE / relative
        if source.is_file() and sha(source) == sha(path):
            continue
        changed.append({"file": str(relative), "before_sha256": sha(source) if source.is_file() else None,
                        "after_sha256": sha(path)})
        if path.suffix == ".go":
            before = source.read_text().splitlines(keepends=True) if source.is_file() else []
            patch.extend(difflib.unified_diff(before, path.read_text().splitlines(keepends=True),
                                            fromfile="BASE/" + str(relative), tofile="PRIVATE/" + str(relative)))
    expected = {"v2/internal/bap/" + name for name in BASELINES}
    expected |= {"v2/internal/bap/" + relative for relative in copies.values()}
    if {row["file"] for row in changed} != expected:
        raise RuntimeError("unexpected source-copy delta")
    (STAGE / "private-overlay.patch").write_text("".join(patch))
    # Preserve the formatted source artifacts for review; no compiler is invoked.
    for name, relative in copies.items():
        if relative.endswith(".go"):
            shutil.copy2(package / relative, STAGE / name)
    record = {
        "status": "Staged and gofmt parsed only; no focused tests, build or runtime invoked.",
        "qualified_parent_source": str(SOURCE), "private_source": str(TARGET),
        "independent_files": True, "changed_files": changed,
        "patch_sha256": sha(STAGE / "private-overlay.patch"),
        "ordinary_roster_scope": "One typed adapter at the existing native 00ce request branch. A missing private request file follows the unchanged ordinary path.",
        "serving_processes": "Both owned containers remain stopped; no launcher, DB, profile, request or serving binary changed.",
    }
    (STAGE / "stage-receipt.json").write_text(json.dumps(record, indent=2) + "\n")
    print(json.dumps(record, indent=2))


if __name__ == "__main__":
    main()
