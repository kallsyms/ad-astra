# Current assumed-door solvability audit

October 23, 2026. Selective port from script-verification `9385bce9` to current
`321cf163`, with no mission production edits or RPCS3 work. The exact reviewed
source contracts and provenance are under `v2/internal/missiondoors/testdata/`.

The repaired format-2 collection passed and was untruncated: 1,352 opens and
42,055 events, including observed Drain and Reload. The compact current result
is [audit-compact.json](audit-compact.json); its full ignored NAS report is
fingerprinted there. The [coverage table](audit-summary.md) accounts for all
59 rows: 53 gameplay activities and six films.

- 116 exact original VM histories verify across 58 script rows. City Arrival's
  canonical inert script is explicitly adapter-owned, without a VM baseline.
- 121 gate groups, 178 controller keys and 69 source-bound event contracts.
  106 assumed-open checks across 31 activities; zero ordering candidates and
  zero unknown event checks in the selected repaired histories.
- 65 gate groups have no exercised event prerequisite; 60 have no event
  contract; all 121 have no geometry partition in this run; 25 retain a
  checkpoint ownership/scope gap. No whole-route physical pass follows.

[The original findings](pre-fix-candidates.json) preserve two Warmind terminal
histories missing the upstream pipe-room clear and two Shrine histories missing
intervening Wisdom publication. Both existing completion helpers were repaired
with independently sourced inputs. Production policy, door requirements and
endpoint assumptions were retained. Actual-script omission negatives remain in
the door package; the corrected histories produce the expected upstream releases.

The port also corrects three audit assumptions: wildcard story encounter commands
could mistake music/recovery for a door projection; Regicide's shared cohort
retirement is intercepted before its activity projector; Sword of Crota's old
`princes` encounter name was obsolete. Tests preserve the historical wildcard
false pass, enforce exact command capabilities, distinguish transport reentry
from accepted checkpoint resets, and keep unreviewed reset conditions unknown.
The actual Shadow withheld-upstream-release mutation still detects circularity.

[The 41-case reorder review](reorder-diagnostic-review.json) retains exact actual
perturbation indices after skipped candidates, swapped events and source hashes.
Eighteen swaps invalidate the old scene's event, sixteen move reports before
stage producers, and seven reverse dependent trigger/interaction enablement.
A fixed original suffix is not a closed set of legal continuations.

[The checkpoint source review](checkpoint-source-review.json) initially scopes
30 cases outside replay's separate 18 executed continuations. It distinguishes
29 accepted stage resets with incomplete suffixes from Crota's unsupported
`strike.checkpoint.retry` input (the raid uses `raid.checkpoint.retry`). Later
executed continuation proofs, where present, must be read separately from those
source-only dispositions. They do not validate native allocation or endpoints.

`go test -p=2 ./v2/internal/missiondoors ./v2/cmd/mission-door-audit -count=1 -v`
passed on the approved offline a3950x host; [tests.log](tests.log) retains the
focused controls. The exact frozen-source CLI build and repaired audit exited
successfully. Root integration owns broader checks. No commit or push was made.

Eight of those source-reviewed checkpoint cases subsequently received
[bounded domain continuation witnesses](checkpoint-continuations-compact.json):
Nexus twice, Echo once, Shadow once and Shield Brothers four times. Every case
reproduces its exact cold diagnostic snapshot before additional events, then
emits exactly one new completion and Results. Fourteen fresh actor observations
retain the exact earlier activation command/event, plus the current BAP function
that requests an enabled restarted actor. The illustrative generation9 remains
a synthetic fixture; actual native allocation/publication is unproved. Echo
includes owned-carry/deposit/open-window prerequisites; Shadow releases the depot
upstream; Shield's joint stage preserves wounded actor lifetimes.
[The retained probe](checkpoint-continuation-probe.go.txt) assigns no state and
can be copied into an isolated missionexplore test package for reproduction.

The later [48-case producer review](checkpoint-producer-source-review.json)
qualifies the ordinary-death callback separately from those domain continuations.
All cases use the state immediately before the injected death. Forty-four have
a declared restriction and matching checkpoint phase/callback under the stated
receiver-Current fixture; three Dread Patrol/Cores injections occur in ordinary
unrestricted intervals, and Crota uses the wrong retry type. The VM collection
contains no actual primary Current or successful native restriction publication,
so it cannot establish those additional serving prerequisites for any case.
The three unrestricted injections count as neither viable ordinary recovery nor
playability failures. Dread Patrol's separate race/scout failures remain distinct.

## October 23 addendum: guarded core recovery, v5

The initial no-production-edit audit above predates the separately approved
Dreadnaught observer-core recovery fix. The old Enabled-only projection retained
an already dead native F4 lifetime after observation invalidated its live
witness. Cores is unrestricted; its injected checkpoint continuation was domain
behavior, not an available ordinary-death recovery. The fix retains prior live
generation only as replacement permission and requires a new admitted dead
getter before one guarded restart. Current live/dead evidence still earns credit;
prior permission and replacement do not. Owned departure retires obsolete plans,
and returning to the retained dead life can request a fresh replacement.

Independent review found a stale failed-write plan could otherwise block the
outbox after departure. The final v5 path retires that exact source, restores only
matching speculative authority, preserves written stages/newer constructors and
prevents a cancelled ID reviving on return. Coverage's focused serving controls
exercise actual ingress, outbox, whole writer, Started holds, immutable write
retry, backtrack/return and earned siblings. Native allocation/endpoint behavior
remains unproved.

The exact v5 collection passed untruncated with 1,354 opens and 42,090 events.
[V5 audit compact](v5-audit-compact.json), [coverage table](v5-audit-summary.md)
and [focused tests](v5-tests.log) retain the successful audit: 59 rows, 116 exact
histories, 106 assumed-open checks, zero candidates/unknown event checks, with
the same 65 unexercised/60 no-contract/25 reset/121 geometry gaps. The full NAS
report is SHA256 `d9c22c143c84072020eca26aff7bed6b8d6be776f67af22ad1bc513854ca4e51`.
[Exact v5 contract inputs](v5-contract-inputs.json.gz) preserve the semantic
review and source pins before the subsequent participant-provenance refinement.

## October 23 final addendum: participant-qualified v6

The final source adds an explicit `ObjectSourceIdentity` opt-in only to the three
primary Dreadnaught core F4 bindings. Accepted committed getters retain the
authenticated character and resource join, and their event identity includes the
character. A qualified producer handoff clears transient sequence/live witness
and terminal correlation, preserving earned facts and noncrediting prior
permission. Only the originating receiver qualifies a replacement; another
participant's room/readiness cannot hold the source outbox or restart its life.
The default-false path preserves other activities' existing behavior. Shared
source receipts were refreshed after that bounded semantic review; no door
mapping, endpoint assumption or unknown boundary changed.

Current results are [audit-compact.json](audit-compact.json) and
[audit-summary.md](audit-summary.md). The separate v5 result and exact contracts
above remain unchanged. Final v6 collected 1,354 opens and 42,090 events,
untruncated and passed, with 111 Drain and 26 Reload operations. The final audit
again verifies 116 exact histories across 58 script rows plus adapter-owned
City, and 106 assumed-open checks across 31 activities, with zero ordering
candidates and zero unknown event checks. It retains 65 unexercised groups,
60 groups without event contracts, 25 reset gaps and 121 groups without geometry
partition. These totals do not establish whole-route/native playability.

[Final focused tests](final-v6-tests.log), exact CLI build and audit all passed
on the approved offline host. The full NAS report `doors/final-v6-audit.json`
is SHA256 `ed6c6d443aa530da45af3c2efd9ffcb8d7210c050bbf03ce9c8edaa09f6c065b`.
The final reviewed source ledger is SHA256
`36c648d507d5c1b88213311f1bd744778d7b9bccb195b1a2456067c5838b26a0`.
The 48-row producer table remains predecessor domain evidence: its restriction
policies are unchanged, with 44 conditionally eligible cases, three unrestricted
ordinary-death injections and one wrong raid callback. Native Current/admission
and successful restriction publication remain additional prerequisites.
