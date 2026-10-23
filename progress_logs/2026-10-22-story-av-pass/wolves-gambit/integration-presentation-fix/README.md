# Wolves220 integration presentation fixture correction

The final integrated game run exposed three outdated Wolves test inputs. This
supplement changes only two Wolves table entries in
`v2/internal/game/venus_mars_presentation_test.go`. There is no production delta.
Queen's Ransom and every other test byte remain identical to the assigned
baseline, including the already accepted Queen changes relative to Git HEAD.

The accepted Wolves source deliberately retired `raid_bridge_enter_dialog`:
its previous progression trigger lies beyond the finite speech controller's
required slab. The generic accepted-event test was still expecting that retired
cue. It now exercises `oracle_1_dialog`, emitted at earned Oracle-round admission
by the existing `wolvesOracleTrial`. Its strict count remains one before and
after observation restart, activity readiness and scene restoration.

The landing test still jumped straight to Ruins and expected landing there.
Accepted source and the original Current24 native admission identify Headlands
as the normal first scene. The fresh fixture now admits Headlands. The earned
fixture admits Headlands, then follows existing Ruins/Vault arrival, opening
quotas and Oracle-round progression; it explicitly asserts the Oracle phase.
The legacy return target is Headlands. Both branches still require one initial
landing, delete the old presentation journal, reopen the persisted snapshot,
restart observations and require zero invented landing commands on return.
No new cue emitter, special state flag or relaxed assertion was added.

The isolated source was copied from root's frozen
`/tmp/d1-story-av-20261022/integration-final/source` into
`/tmp/d1-story-av-20261022/integration-wolves-fix/source`. The unmodified file
hash matched the assigned local baseline `bf8a5ce3…`. The baseline run
reproduced exactly the three Wolves leaf failures reported by integration.
After the bounded patch, all five `TestVenusMarsPresentation` functions and
35 cases pass, including Queen and all other mission rows. This is script-level
game regression coverage, not a new client-adapter or native gameplay claim.

Commands used the warm local cache, owned `go-tmp`, `GOMAXPROCS=4`, and
`go test ./v2/internal/game -count=1 -json`. The baseline selected the two
failing parent functions; the final selection was
`-run '^TestVenusMarsPresentation'`. Go formatting and scoped `git diff --check`
also pass. Root owns the subsequent full coherent retry.

`wolves-only.patch` is relative to the assigned before-file, rather than stale
Git HEAD. `test-summary.json` pins the exact tested source and both complete
compressed JSON logs. `validation.json` verifies patch scope and preserves the
accepted mission's original evidence manifests. This supplemental directory
does not rewrite those accepted receipts or the original failed full-suite
receipt. No RPCS3, commit or push occurred.
