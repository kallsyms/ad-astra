# Public handoff and global registration — October 2, 2026

Bounded offline follow-up to the mission-entry gate audit. No RPCS3, client
patch, progression edit, capture replay, commit or push was performed. The
pre-existing dirty tree was preserved. Root owns the overall parity plan.

## Corrections

Lair's primary registers all 106 authored activity globals before its first
Current: July27 stream1/frame1051 contains exactly this roster; July29
stream2/frame1757 contains the same roster plus six local `4e11ec55` records.
The Sepiks sequences/filter and Blast filter therefore are not merely globals
from previously visited scenes. The existing checkpoint definition collector
already selects only the three authored strike encounter states, not unrelated
Cosmodrome states. Its duplicate definitions agree exactly, including role
metadata. The collector is now `devilsLairGlobalDefinitions`; ordinary primary
snapshot generation supplements its current scene with these definitions.
Fresh constructors, retained authority and checkpoint resets remain separate.
Auxiliary filtering and local placement lifetime are unchanged. Conflicting
future duplicate definitions fail explicitly.

An actual heartbeat failure probe exposed a separate existing delivery bug:
C0f materialized first primary initialization and set `Published`; its failed
whole write left no baseline, so a later C0f returned no initialization. The
unowned heartbeat path now allocates the existing baseline receipt while
holding the exact admission lock. Its existing frozen rows survive failure and
are cleared only by the successful matching receipt. Other production callers
of the locked builder already have surrounding owned publication plans; no
second mandatory baseline was added there. `Published` and `Visited*` remain
materialization metadata, not newly asserted successful-write evidence.

`TestLairGlobalRegistrationSurvivesAdmissionFailureAndLocalTravel` exercises
actual C0f dispatch, writer failure, frozen same-admission retry, replacement,
stale old receipt, preserved newer load observation, subsequent silent
heartbeat, and retained live sequence state through Rocketyard/Refinery/Blast
Current and refresh. The earlier broad allocation experiment was rejected
because it introduced another baseline into already-owned producers; it is not
in the final source.

## Public handoff classification

The existing opt-in audit now checks delivered membership semantics as well as
reporting packet differences. Reconstructed prior state plus actual input
windows preserve latest C16 identity and final Current, and keep source and
target world ownership distinct. Ishtar14258→14277 generates all89 committed
sensor identities without extras; its restored music state from14213 survives
unchanged. No packet-count or byte normalization is used as acceptance.

The nine generated/four retail Ishtar rows classify as follows:

- C20 generates source-map withdrawal; retail's idle sample14268 is independent
  status, followed by its withdrawal14272.
- C11 generates a retained17-record preload refresh; this adds no target locals.
- C15 State4 generates membership; C16 generates its observed identity update.
- C15 Current224/Requested80 generates membership, target ownership and the
  complete89-record scene, followed by current globals/world data. Retail
  groups ownership and scene together. Its identity-bearing rev7 S0b is14299,
  outside this window, not evidence that generated C16 should be discarded.

Retail also publishes sparse old Current ordinal−1/index80 at14272. The
existing empty-C20 policy does not generate that intermediate membership
withdrawal. C11 reports loaded map28 while the last Current is80/map10, and
State4 precedes final Current224. Neither this single compound window nor the
independent Patrol preload establishes a general empty-abdication or
three-condition server policy. Final Current/identity and source/target
ownership are correct in the audited windows; the precise intermediate
retirement ordering remains unresolved. No fitted delay or new guessed gate
was added. Current80's accepted397-second native proof already exceeds the
historical pre-removal Ishtar run; this audit does not invent a new224 gameplay
acceptance baseline.

## Open registration and activation questions

The four Restoration/Dark/Warmind globals `51f665ba:33:30`,
`6071a5f0:17:17`, `bdf3e29c:17:26` and `bdf3e29c:17:30` already occur on the
first primary initialization (June16 frames1932,44769,54890), before any Current.
They do not appear on the scanned companion streams. Their catalog placements
are global but group1-only and attached to other scene entries. This disproves
the previous-visit explanation. They are confirmed missing first-primary
records; their correct authored registration dependency remains a follow-up.
There are hundreds of other group1 globals, so no blanket union or role-filter
relaxation was made. Historical revision
`69fe05b9b800e02674244abc00c8de62729898c1` both replayed them at startup and
explicitly retained these four in its generated Dock path; irrelevance is not
established.

A bounded package inspection found an untraversed scenario+0x30 dependency:
Restoration80cb8042, Dark80cb8062, Warmind80cb8081. These are80800341 named tables
with808005d7 entries, pointing to80800734 script resources. They are **not** a
proven global registration list. Current extracted scene metadata begins at
scenario+0x34. This lead needs native/script dependency interpretation before
any production policy change. Existing read-only native registration/scope and
sequence-constructor decompilations were reviewed; none establishes a new
primary/group1 rule. ELF provenance remains
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`,
SHA256 `c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
No new semantic name is claimed for that script table.

Fresh Ishtar music `726e51de:5:19` is Start0/Marker0 at first target preload14213
and at independent companion18890; later14277 and14594 retain it. The cold
constructor uses stopped−1/255. This is an unresolved fresh activation policy,
not a lost retained command. Existing native00c8dd40→00c8e478/00c8e164 findings
and mixed active/inactive sequence assets do not justify a hash-specific start.

The running ambient timer `bdf3e29c:17:30` independently rearms every300 native
samples in retail. The old server's explicit startup selectors and generated
mission paths have no periodic rearm scheduler; unmatched gameplay sense input
only emits idle status. Incidental timer values included in selected captured
bursts do not establish a general periodic behavior. Restoration/Dark/Warmind
first timer registration is still part of the missing-global question above;
retail periodic scheduling is not established as pre-removal functionality.

## Evidence and checks

Compact decoded lifetime evidence and input hashes:
`captures/ps3/analysis/public-handoff-globals-20261002/residency.json`.
The two July strike decoded files use the verified extraction under
`.d1/runlogs/strike-matchmaking-20260914/<run>/decrypted_bap.jsonl`; hashes in the
artifact match the prior entry-gate evidence. They are offline inputs only.
The opt-in command is:

```
go test -tags offlineaudit ./v2/internal/bap -run '^(TestOfflineAuxiliaryHandoff|TestOfflineResidentSceneHistory)$' -count=1 -v
```

This passed locally in1.541s. Exact final-source checks and manifest are appended
below after remote validation; the earlier pre-hardening local full BAP14.013s
is not claimed as the final tree's check.

Final validation used1283 manifested source files, all independently checked
against the local tree. Manifest SHA256:
`7d0ccee1873e7a3a6ae01ef498d1ac48f9fd6040a614f44e9353c9b07a0afa0a`.
Manifest basename: `source-public-handoff-globals-final-20261002-manifest.json`,
preserved under `.d1/runlogs/generated-acceptance-20260926/` and the a3950x
`check-peer-parity` snapshot. This exact source includes the final admission
lock and duplicate-definition conflict check.

- Full BAP on a3950x:21.765s; log SHA256
  `6afa0cecae317137568eed409e8428b31c9d1245759a40e7ad66c070cb9b49e7`.
- Focused race (global registration, phase scenes, startup load writes,
  selected-account publication, destination retirement/replacement and public
  ownership scope):13.775s; log SHA256
  `426495520a468f2d7f9cb1d23249c8c8f84db8510058a1a6f2cf1291041bb127`.
- Offline prior-state audit:1.541s; log SHA256
  `6b9c6d92ea46e03d9d44bd16099a49e385355949cc153519b3fea838aee83dcd`.
- Go edits formatted; `git diff --check` passes.

Ignored check logs are named `public-handoff-globals-final-{full,race,offline}.log`
in the same local runlog directory. Durable protocol evidence is the decoded
JSON above. Repository-wide CI and native matrix acceptance remain root work.
The locking convenience wrapper is now test-only; the production heartbeat calls the
locked builder inside its exact admission guard, while the existing owned
coordinators call that locked builder under their own locks/publication owners.
