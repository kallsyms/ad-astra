# Restoration staged reinforcement follow-up — October17

The coordinator's guide review identified an overlooked narrow fix. The
September18 Restoration notes stopped at an unresolved actor getter, but the
later shared native vitality work already closed that interpretation. The
legacy Restoration adapter still filtered out every F2 input. That adapter
shape was not a reason to keep omitting the two documented reinforcement rounds.

The independent fixture is
`v2/internal/bap/testdata/restoration-reinforcement-hardware.json`, SHA256
`f8e306090bca51770bfe48bea984016e602a8baa2b192ef2a61ef0d85f86d5f9`.
Its32 complete selected schema bodies come from the June16 hardware capture
named inside it, parent SHA256
`f2c98a8cb8e38ae4b87e1236e587d40cf514a71d3223fce2994ede1d78e52099`.
Transport headers/tokens are omitted. Mixed C06 frame4107 supplies the received
generation1 of Riksis `b41e2f1d:F2:3`; body14 follows at4132. Positive BODY10,
sequence88 at4514 precedes boss routing update4518 by0.594783seconds. BODY6,
sequence222 at4884 precedes update4898 by0.726800seconds. Both windows have all
three supporting squads already clear. Tests decode all selected bodies,
verify hashes, the current seed and the source ordering independently.

The [contemporary guide](https://primagames.com/eguides/destiny-signature-series-strategy-guide/earth/restoration)
identifies70%/40% health reinforcement and separates Heroic additions. Existing
native getter proof in `notes/earth-strikes.md` supplies the BODY interpretation;
the mission reuses `committedStrikeActorSenses`, `actorVitalityData` and
`AuthoredStrikeCommon.observeActor`. The four-bit interior quantizer is
`(k-.5)/14`, so raw10/6 approximate the first samples below the guide thresholds
at67.86%/39.29%. No new per-mission health interpretation is introduced.

The initial Riksis plus three Vandals remain unchanged. Positive qualified
crossings earn at most two optional refills of the same fixed Vandals5/7/9 and
parents4/6/8. A skipped threshold earns both flags, but one round waits until
all current supports are clear before restarting only their free parent/actor
lifetimes. This free-slot queue reconstructs the observed ordering; it is not a
recovered full retail scheduler. No unused fourth–seventh Vandal or dynamic
quota is enabled. Individual optional clears disable their exact F2 authority
without restarting it, so cold replacement snapshots preserve earned deaths.

Initial required clear facts stay separate from optional round observations.
Riksis is never restarted. His ordinary clear cancels unreleased rounds and
retires optional survivors, while the original four initial groups retain the
completion/reward gate. In a single committed native batch, boss observations
precede support and health observations so a boss clear cancels before another
optional release. No new required optional kill count is added.

Reentry and personal respawn reset health observations, preserve earned flags
and optional clears, and require fresh active witnesses for unfinished support
groups. Stale/future/unseeded F1 or F2 reports cannot borrow planned generation.
Legacy Archon snapshots lack optional history and suppress both future refills;
their original required progression remains playable. No missing history is
invented, and no full-wipe checkpoint policy is claimed.

Only named Restoration code/tests/notes changed, plus the approved single
`RestorationScript` wrapper line in `runtime.go` and exact Restoration cases in
`story_effect_commands.go`. The current source/test/fixture hashes and actual
pure-builder output are in `restoration-builder-followup.json`; the original
full-lane builder snapshot remains separately preserved. `review.py` merges
that sidecar when reproducing the complete roster reports. Unique activated
source rows remain six F1/four F2; refills reuse controllers, not new roster rows.

On the isolated epyc2 lane, the latest focused command
`GOMAXPROCS=4 go test ./v2/internal/bap ./v2/internal/game -run "Restoration|LastArray|ShrineOryx" -count=1`
passed: bap7.105seconds, game1.540seconds. The exact current Restoration builder
probe passed with zero unresolved requests. Tests cover hardware seed/crossings,
wrong stream/scene/readiness/publication, duplicate/stale generations, skipped
thresholds, occupied slots, terminal cancellation, individual authority cleanup,
cold/reset snapshots, conservative legacy restore and personal respawn/reentry.
Affected-package `staticcheck@v0.8.1` also passed with its required Go1.26.9
toolchain. Owned Go formatting, every lane JSON, all10 current source hashes,
the4,748-row source accounting and `git diff --check` passed.
No local Go build, native process, commit or push was performed. Candidate2
native lanes remain unaffected; candidate3 integration and targeted new refill
allocation/timing acceptance belong to the coordinator.

## October17 independent-review correction

Review found three missing boundaries in the first handoff: original fixed
support parents have nil generation after the actual constructor, unfinished
original groups kept their old active/sequence state across observation scopes,
and a replacement session retains the same activity/resource-join generation.
The first adapter test had supplied generation0 manually, hiding the constructor
failure. That fixture now builds the real story initializer, cold snapshot and
original effects without manually supplying parent or actor authority.

The final fix preserves the original constructor and initial wire omission.
Only exact parents4/6/8 with retained nil generation and an initial/legacy
encounter accept freshly committed initial-constructor observations, with an
omitted field0 or actual zero. Metadata says `initialConstructor:true`; it does
not claim a received0 or modify native fields. Once a real refill Restart gives
the parent generation1+, the unchanged strict shared seed path applies and an
omitted pre-seed report cannot advance. No shared constructor change remains.

The complete original primary C06 sequence3664..4391 now runs through the real
cold constructor, initial effects and this adapter, clearing all three initial
supports with no synthesized seed. The scope contains `Session.id` in addition
to the retained activity generation and scene occurrence/ordinal. Two actual
Session objects with distinct IDs and identical retained generation/current
prove a new scope: cleanup2 cannot inherit old active witnesses or release a
refill; fresh low-sequence4→2 then progresses while preserving an earlier clear.
Tracked and legacy domain regressions also reset unfinished original groups'
sequence and active state, preserving earned initial clears.

Latest isolated checks pass with
`-run "Restoration|LastArray|ShrineOryx|Warmind" -count=1`: bap12.989seconds,
game4.257seconds. Affected staticcheck0.8.1 passes with Go1.26.9. Current source
hashes are refreshed in the builder sidecar; the pure effect builders themselves
are unchanged by these input/scope corrections. Formatting and diff review pass.

The initial-constructor route has no received generation witness. In the shared
nil-generation core path, a future-generation packet may advance raw sequence
highwater before this adapter rejects its mission fact; this separate hardening
is not implemented or claimed covered. No broad shared admission rewrite or
native validation was performed. Native refill allocation/timing and same-session
reentry behavior remain unverified, with candidate3 held for independent review.
