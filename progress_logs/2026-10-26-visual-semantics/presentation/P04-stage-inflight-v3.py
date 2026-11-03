#!/usr/bin/env python3
"""Stage the ordinary-projector in-flight distinction and real-path checks."""

import difflib
import hashlib
import json
from pathlib import Path
import shutil
import subprocess

BASE = Path("/tmp/d1-visual-semantics-20261026")
OLD = BASE / "presentation-rewards-v2-source"
NEW = BASE / "presentation-rewards-v3-source"
PACKAGE = Path("v2/internal/bap")
OUT = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/trial-001/server/P04-fixture-002")
assert not NEW.exists()
shutil.copytree(OLD, NEW)
helper = NEW / PACKAGE / "visual_semantics_rewards_fixture.go"
text = helper.read_text()
assert text.count("!visualProbeReady(session, core)") == 1
text = text.replace("!visualProbeReady(session, core)", "!visualRewardsPublicationReady(session, core)")
marker = "// Caller holds the session lock, including at the real queued writer boundary."
assert text.count(marker) == 1
text = text.replace(marker, '''// Ingress still calls visualProbeReady, which refuses any existing publisher.
// The ordinary projector sets MissionPublishing and stages requested authority
// before its delivery and writer guards run. Preserve every other readiness
// condition here; the guard below checks the exact expected phase of authority.
func visualRewardsPublicationReady(session *Session, core *selectedAccountCore) bool {
	if session.closed.Load() || core == nil || core.Role != SelectedAccountPrimaryStream || !core.Published ||
		!core.ClientSceneInitialized || core.PeerWithdrawn {
		return false
	}
	wire := session.restorationWire()
	if wire.current == nil || wire.current.Index < 0 || wire.current.Ordinal < 0 || wire.pendingScene != nil || wire.handoff && !wire.purgeReceived {
		return false
	}
	player := core.Senses[core.primaryPlayerSensorKey()]
	if player.Sequence == 0 || player.LoadEpoch != wire.sensorEpoch || player.PlayerState == nil ||
		player.PlayerState.Core.ContentOrdinal != wire.current.Index>>3 || !player.PlayerState.Core.Ready() || !player.PlayerState.Core.Started() {
		return false
	}
	clock, world := core.publicationGameplayClock()
	return clock.started && !clock.stopped && world != 0 && clock.worldID == world
}

''' + marker)
text = text.replace("\tBefore   ActivityScoreboard\n", "\tBefore   ActivityScoreboard\n\tAfter    ActivityScoreboard\n", 1)
assert text.count("return visualRewardsControlled(guard.Before, current, true)") == 1
text = text.replace("return visualRewardsControlled(guard.Before, current, true)", '''// Before preparation, only the captured authority is valid. Once this
	// projector owns delivery, it has already staged the requested authority.
	// A publishing flag with unrelated/prior authority does not pass.
	expected := guard.Before
	if core.MissionPublishing {
		expected = guard.After
	}
	return visualRewardsControlled(expected, current, true)''')
assert text.count("visualRewardsPublicationGuard{Baseline: baseline, Before: current}") == 1
text = text.replace("visualRewardsPublicationGuard{Baseline: baseline, Before: current}", "visualRewardsPublicationGuard{Baseline: baseline, Before: current, After: desired}")
helper.write_text(text)
test = NEW / PACKAGE / "visual_semantics_rewards_projector_test.go"
shutil.copyfile(BASE / "P04-rewards-projector-test.go.tmpl", test)
gofmt = "/home/nickgregory/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.26.3.linux-amd64/bin/gofmt"
subprocess.run([gofmt, "-w", str(helper), str(test)], check=True)
patch = ""
for path in [helper, test]:
    old = OLD / path.relative_to(NEW)
    patch += "".join(difflib.unified_diff(old.read_text().splitlines(True) if old.exists() else [], path.read_text().splitlines(True),
                                       fromfile="v2/" + str(path.relative_to(NEW)) if old.exists() else "/dev/null",
                                       tofile="v3/" + str(path.relative_to(NEW))))
with (OUT / "inflight-v3-semantic.patch").open("x") as stream:
    stream.write(patch)
for path in (NEW / PACKAGE).glob("visual_semantics*go"):
    path.write_text(path.read_text().replace("P04-REWARDS-002", "P04-REWARDS-003")
                    .replace("visual-probe-rewards-002", "visual-probe-rewards-003")
                    .replace("results-fixture-rewards-002", "results-fixture-rewards-003"))
digest = lambda path: hashlib.sha256(path.read_bytes()).hexdigest()
report = {"source": str(NEW), "old_source_preserved": str(OLD), "semantic_patch_sha256": digest(OUT / "inflight-v3-semantic.patch"),
          "semantic_patch_lines": len(patch.splitlines()), "namespace": "003 exact case/path substitution only",
          "private_file_hashes": {str(p.relative_to(NEW)): digest(p) for p in (NEW / PACKAGE).glob("visual_semantics*go")},
          "status": "staged_before_actual_projector_offline_checks; server build not started"}
with (OUT / "inflight-v3-source-receipt.json").open("x") as stream:
    stream.write(json.dumps(report, indent=2) + "\n")
print(json.dumps(report))
