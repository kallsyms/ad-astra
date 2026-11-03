#!/usr/bin/env python3
"""Stage the previously proven earned-admission leaf over exact current source."""

import argparse
import hashlib
import json
import shutil
import subprocess
from pathlib import Path


REPO = Path(__file__).resolve().parents[4]
HERE = Path(__file__).resolve().parent
OLD = REPO / "captures/rpcs3/analysis/20261015-dread-race-policy-rearm-continuation/source-proof"


def sha(path):
    return hashlib.sha256(Path(path).read_bytes()).hexdigest()


def replace_once(text, old, new):
    if text.count(old) != 1:
        raise ValueError("current insertion point changed: " + old[:100])
    return text.replace(old, new, 1)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--base", type=Path, required=True)
    parser.add_argument("--destination", type=Path, required=True)
    args = parser.parse_args()
    assert not args.destination.exists()
    before = {str(path.relative_to(args.base)): sha(path) for path in args.base.rglob("*")
              if path.is_file() and not path.is_symlink()}
    shutil.copytree(args.base, args.destination, symlinks=True)
    package = args.destination / "v2/internal/bap"
    leaf = (OLD / "earned_dread_patrol_restore.go.txt").read_text()
    replacements = {
        "88d0784bb5798c5e0fdbc0f778ad95e7c25c318c9b5bc0e41a3addd9f90f75a6": "6e50d1b055cfc8d1c222d6c207b797a3a1edfcce1f17789535748d4f44e99e39",
        "a402229fef93b10302be81aa4c7cf6e5f0499d347d47d8326fd1d1809f998ae0": "bd374ad118b49964d84573befaac7ba63bd19d3f9eec2b0e937b0e87e764739d",
        "a30037e4b62db24c56039e64aeae2064a766139b25499eb0b1634877e0fb6266": "bd374ad118b49964d84573befaac7ba63bd19d3f9eec2b0e937b0e87e764739d",
        "1658e2d0d21bf555307534cc68484d1c2aa15916ead9b2b5fd34c815e5ea4952": "f66e06cbf943234e487107ce063418cf78a036bc4562b7b28ef3a1b86bc303f7",
        "saved.Revision != 67": "saved.Revision != 68",
        '{"game_events", 67}': '{"game_events", 68}',
        "original Scout snapshot": "prepared current-reducer earned snapshot",
        "original earned beacon0/1 and Scout with expired zero race checkpoint": "explicit migrated beacon0/1 and Scout continuation",
    }
    for old, new in replacements.items():
        assert old in leaf, old
        leaf = leaf.replace(old, new)
    anchor = '\t\t{67, "75984e1b22809ca1f89fa6db1f75ffdee9a7f396841d4c3d7dc2fee89398720c"},\n'
    leaf = replace_once(leaf, anchor, anchor + '\t\t{68, "2fc95506b891d861441e1f196cd8d1d8e7a8b4e700472e520d883a3cba9d527f"},\n')
    leaf = leaf.replace("// Only the random launch ID is substituted. The original state, commands,\n// complete source journal, once receipts and rewards are never recreated.",
                        "// Only the launch selector is substituted here. The explicit fixture migration\n// was prepared offline from current reducer replay; all original67 events and25\n// receipts remain unchanged. No claim is made that offline outputs reached RPCS3.")
    (package / "earned_dread_patrol_restore.go").write_text(leaf)
    old_test = (OLD / "earned_dread_patrol_restore_test.go.txt").read_text()
    helpers = old_test[:old_test.index("func expectedDreadPatrolObservationState")]
    helpers = helpers.replace("c783e5d7f1fad121a8115a7f0b793ae46e2f77cf1e2bc38232e4208052f8ae2e",
                              "90801257ea78817b3802d09f5574e76b770dd9fe311972ae3d9437b52995c1e9")
    helpers = helpers.replace("revision<=67", "revision<=68")
    tests = (HERE / "adapter_tests085.go.txt").read_text()
    (package / "earned_dread_patrol_restore_test.go").write_text(helpers + tests)
    edits = {
        "activity.go": ('\t\tid := kind + "-" + hex.EncodeToString(nonce[:])\n',
                        '\t\tid := kind + "-" + hex.EncodeToString(nonce[:])\n'
                        '\t\tid, err := s.earnedDreadPatrolLaunchID(ctx, selection, owner, id)\n'
                        '\t\tif err != nil { return err }\n'
                        '\t\tif id == earnedDreadPatrolInstanceID { definition.Mission = earnedDreadPatrolAdapter(definition.Mission) }\n'),
        "mission_adapter.go": ('\tif definition, ok := activityDefinitions[core.Selection]; ok && definition.Catalog == core.Catalog {\n',
                               '\tif definition, ok := activityDefinitions[core.Selection]; ok && definition.Catalog == core.Catalog {\n'
                               '\t\tif core.earnedDreadPatrolRestore && definition.Kind == "dread-patrol" && core.Role == SelectedAccountPrimaryStream {\n'
                               '\t\t\treturn earnedDreadPatrolAdapter(definition.Mission)\n\t\t}\n'),
    }
    for name, (old, new) in edits.items():
        path = package / name
        path.write_text(replace_once(path.read_text(), old, new))
    path = package / "selected_account_core.go"
    text = replace_once(path.read_text(), "type selectedAccountCore struct {\n",
                        "type selectedAccountCore struct {\n"
                        "\tearnedDreadPatrolRestore bool // Private prepared rev68 continuation only.\n"
                        "\tearnedDreadPatrolStats missionStats\n"
                        "\tearnedDreadPatrolInitialized bool\n")
    anchor = '\tglobal, err := definition.State(ActivityGlobalInputs{Role: s.selectedAccountStreamRole(), InstanceTime: time.Now(), CharacterGlobals: variables})\n'
    text = replace_once(text, anchor, '\trestoredDreadPatrol, restoredStats, err := s.earnedDreadPatrolAdmission(selection, &definition)\n'
                        '\tif err != nil { return nil, err }\n' + anchor)
    anchor = '\tcore.combatAdmissionIdentity = missionCombatAdmissionIdentity(join)\n'
    text = replace_once(text, anchor, '\tcore.earnedDreadPatrolRestore, core.earnedDreadPatrolStats = restoredDreadPatrol, restoredStats\n' + anchor)
    path.write_text(text)
    path = package / "generated_mission_binding.go"
    anchor = '\t\treturn fmt.Errorf("mission primary was not transferred by validated admission")\n\t}\n\ta.sockets[0] = s\n'
    text = replace_once(path.read_text(), anchor,
                        '\t\treturn fmt.Errorf("mission primary was not transferred by validated admission")\n\t}\n'
                        '\tif err := s.restartEarnedDreadPatrolObservations(a, core); err != nil { return err }\n\ta.sockets[0] = s\n')
    anchor = '\tcore.Definition = old.Definition\n'
    text = replace_once(text, anchor, '\tcore.earnedDreadPatrolRestore = old.earnedDreadPatrolRestore\n'
                        '\tcore.earnedDreadPatrolStats = old.earnedDreadPatrolStats\n'
                        '\tcore.earnedDreadPatrolInitialized = old.earnedDreadPatrolInitialized\n' + anchor)
    path.write_text(text)
    changed = ["activity.go", "mission_adapter.go", "selected_account_core.go", "generated_mission_binding.go",
               "earned_dread_patrol_restore.go", "earned_dread_patrol_restore_test.go"]
    subprocess.run(["gofmt", "-w", *[str(package / name) for name in changed]], check=True)
    entries = [{"path": str(path.relative_to(args.destination)), "bytes": path.stat().st_size, "sha256": sha(path)}
               for path in sorted(args.destination.rglob("*")) if path.is_file() and not path.is_symlink()]
    delta = [row["path"] for row in entries if before.get(row["path"]) != row["sha256"]]
    assert sorted(delta) == sorted("v2/internal/bap/" + name for name in changed), delta
    for name in changed:
        shutil.copyfile(package / name, HERE / ("frozen085-" + name + ".txt"))
    (HERE / "adapter-source085.json").write_text(json.dumps({
        "scope": "Isolated current source plus exact6-file earned-admission overlay; no production files changed.",
        "base": str(args.base), "source": str(args.destination), "exact_delta": delta, "files": entries,
        "historical_leaf": {"path": str(OLD / "earned_dread_patrol_restore.go.txt"), "sha256": sha(OLD / "earned_dread_patrol_restore.go.txt")},
    }, indent=2) + "\n")


if __name__ == "__main__":
    main()
