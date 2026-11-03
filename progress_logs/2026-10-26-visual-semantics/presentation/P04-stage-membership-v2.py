#!/usr/bin/env python3
"""Preserve the first source and stage only membership correction + namespace."""

import difflib
import hashlib
import json
from pathlib import Path
import shutil
import subprocess

BASE = Path("/tmp/d1-visual-semantics-20261026")
OLD = BASE / "presentation-rewards-source"
NEW = BASE / "presentation-rewards-v2-source"
PACKAGE = Path("v2/internal/bap")
OUT = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/trial-001/server/P04-fixture-001")


def once(text, before, after):
    assert text.count(before) == 1
    return text.replace(before, after, 1)


assert not NEW.exists()
shutil.copytree(OLD, NEW)
name = "visual_semantics_rewards_fixture.go"
path = NEW / PACKAGE / name
text = path.read_text()
text = once(text, '''	for _, peer := range baseline.Activity.sockets[1:] {
		if peer != nil {
			return fmt.Errorf("Rewards trial does not admit another participant")
		}
	}''', '''	// Four sockets are this account's replication roles. Solo admission is
	// defined by the primary's committed membership and exact native identity,
	// using the same source as admittedCheckpointSolo, under Session.mu.
	membership := core.Membership
	bit := uint32(1) << core.MissionGroupSlot
	if membership.Counters[0] == nil || *membership.Counters[0] != bit ||
		membership.Counters[1] == nil || *membership.Counters[1] != bit ||
		membership.Counters[2] != nil && *membership.Counters[2]&^bit != 0 {
		return fmt.Errorf("Rewards trial requires exactly its admitted/reserved primary member")
	}
	member := membership.Slots[core.MissionGroupSlot]
	identity, err := ParseSelectedAccountJoinIdentity(member.Identity)
	if err != nil || identity != core.Join.Identity ||
		member.DisconnectReason != nil && *member.DisconnectReason != towerDisconnectNone {
		return fmt.Errorf("Rewards membership no longer owns the exact admitted character identity")
	}''')
# Avoid shadowing the identity parse's err at the terminal timer validation.
text = once(text, '\t_, err := terminalMissionCountdown(timer.ActivityTimerState)', '\t_, err = terminalMissionCountdown(timer.ActivityTimerState)')
path.write_text(text)
test = NEW / PACKAGE / "visual_semantics_rewards_fixture_test.go"
text = test.read_text().replace('"none", "current", "epoch", "owner", "participant", "playing", "timer", "counter", "rewards"',
                                '"none", "same_owner_roles", "current", "epoch", "owner", "participant", "reserved_peer", "unknown_membership", "member_identity", "playing", "timer", "counter", "rewards"')
text = once(text, '\t\t\tcore.Join.Identity.AccountKey, core.Join.Identity.CharacterKey = visualRewardsAccountKey, visualRewardsCharacterKey',
            '\t\t\tcore.Join.Identity.AccountKey, core.Join.Identity.CharacterKey = visualRewardsAccountKey, visualRewardsCharacterKey\n\t\t\tcore.Membership = initialSelectedAccountMembership(core.Join)')
text = once(text, '\t\t\tswitch change {\n\t\t\tcase "current":', '''			switch change {
			case "same_owner_roles":
				for role := 1; role < len(activity.sockets); role++ {
					activity.sockets[role] = &Session{activity: activity, restorationSocket: role + 1,
						selectedCore: &selectedAccountCore{Join: core.Join}}
				}
			case "current":''')
text = once(text, '\t\t\tcase "participant":\n\t\t\t\tactivity.sockets[1] = &Session{}', '''			case "participant":
				other := core.Join.Identity
				other.CharacterKey++
				core.Membership.Slots[1].Identity = other.Marshal()
				core.Membership.Counters[0], core.Membership.Counters[1] = resourcePointer(uint32(3)), resourcePointer(uint32(3))
			case "reserved_peer":
				core.Membership.Counters[1] = resourcePointer(uint32(3))
			case "unknown_membership":
				core.Membership.Counters[0] = nil
			case "member_identity":
				other := core.Join.Identity
				other.CharacterKey++
				core.Membership.Slots[0].Identity = other.Marshal()''')
text = once(text, '\t\t\tif change == "none" && err != nil || change != "none" && err == nil {',
            '\t\t\twant := change == "none" || change == "same_owner_roles"\n\t\t\tif want && err != nil || !want && err == nil {')
test.write_text(text)
gofmt = "/home/nickgregory/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.26.3.linux-amd64/bin/gofmt"
subprocess.run([gofmt, "-w", str(path), str(test)], check=True)
patch = ""
for filename in [name, test.name]:
    patch += "".join(difflib.unified_diff((OLD / PACKAGE / filename).read_text().splitlines(True),
                                       (NEW / PACKAGE / filename).read_text().splitlines(True),
                                       fromfile="approved001/" + str(PACKAGE / filename), tofile="corrected/" + str(PACKAGE / filename)))
with (OUT / "membership-v2-semantic.patch").open("x") as stream:
    stream.write(patch)
# Namespace substitutions are separate from the semantic correction and keep
# every prior source, intent, request, screenshot and receipt path untouched.
for filename in ["visual_semantics_probe_fixture.go", "visual_semantics_results_fixture.go", name, test.name]:
    target = NEW / PACKAGE / filename
    target.write_text(target.read_text().replace("P04-REWARDS-001", "P04-REWARDS-002")
                      .replace("visual-probe-rewards-001", "visual-probe-rewards-002")
                      .replace("results-fixture-rewards-001", "results-fixture-rewards-002"))
    subprocess.run([gofmt, "-w", str(target)], check=True)
digest = lambda path: hashlib.sha256(path.read_bytes()).hexdigest()
report = {"old_source_preserved": str(OLD), "new_source": str(NEW), "semantic_patch_sha256": digest(OUT / "membership-v2-semantic.patch"),
          "semantic_patch_lines": len(patch.splitlines()), "namespace": "002 (separate substitution only)",
          "changed_file_hashes": {str(p.relative_to(NEW)): digest(p) for p in (NEW / PACKAGE).glob("visual_semantics*go")},
          "status": "staged_for_review_no_build_or_runtime"}
with (OUT / "membership-v2-source-receipt.json").open("x") as stream:
    stream.write(json.dumps(report, indent=2) + "\n")
print(json.dumps(report))
