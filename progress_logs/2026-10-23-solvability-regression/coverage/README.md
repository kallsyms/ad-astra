# Current mission and strike coverage

The final v6 [policy ledger](policy-coverage.json) independently joins the
registered inventory to the fresh actual-script replay. All **53 gameplay
activities** have a canonical cold terminal witness: **39 missions and 14
ordinary strikes**. All **11 additional strike policies** also have terminal
witnesses, recorded separately. The [roster](registry-roster.json) retains all
117 exact selections across 72 policies without counting aliases as activities.
The exporter's legacy 50-row primary list is extended with the separately
registered First Firewall, Shadow Call and Dread Patrol.

| Boundary | Final evidence |
| --- | --- |
| Gameplay | 52 primary policies emit completion; Guardian reaches its declared script postgame |
| Five scripted films | Cold ordered owned retirement reaches script postgame; separate earned reopen/replacement controls |
| City Arrival | Adapter-owned movies, retirement, Results and Tower handoff; no invented VM completion goal |
| Additional strike policies | All 11 have a cold terminal witness, including nonquest Taken Undying Mind |
| Outside scope | Normal Crota has a terminal witness; Hard Crota remains prefix-only |

The final [replay](../replay/README.md) collected 1,354 opens, 42,090 events,
111 Drain calls and 26 Reload calls without truncation. It verified 142
baselines across 1,119 bounded trials and 52,780 dispatches, with zero state,
command, complete-snapshot, operation, mandatory-property or unexpected-error
mismatches. Baselines include meaningful prefixes; the ledger separately lists
the terminal witnesses and their exact test names. Every selected baseline's
same-ID retransmission and every-event durable reopen preserve final state,
pending commands and durable receipts.

## Filled gaps

The new [film tests](../../../v2/internal/game/mission_solvability_films_test.go)
use the actual registered definitions, keep complete cold traces separate from
restored lineages, reject premature/foreign retirements, and check the owned
postgame boundary. The [strike seeds](../../../v2/internal/game/mission_solvability_strikes_test.go)
exercise the serving Director definitions for Dust Palace, Blighted Chalice and
Shield Brothers through checkpoint recovery and once-only completion/Results.
Older compatibility-definition fixtures did not supply those canonical seeds.
The separately supported nonquest Taken Undying Mind policy now has its own cold
completion/recovery seed.

Warmind's existing complete helper now includes the captured upstream pipe-room
active-to-newer-clear transition before the terminal. Shrine's helper includes
the independently grounded route-14/Hall of Wisdom arrival before Shrine. The
[door audit](../doors/README.md) preserves omitted-prerequisite negatives;
neither fixture repair manufactures a physical endpoint or proves a whole route.

## Confirmed recovery defect and correction

Producer review found a real Dreadnaught gap behind a passing synthetic
continuation: observation replacement could lose a scanned core's live witness,
then admit its bound-dead getter without either credit or a usable new native
life. Enabled-only restoration retained the old generation. Cores is
unrestricted, so an arbitrary scripted checkpoint retry was not an ordinary
recovery producer. The archived [old-code control](dreadnaught-recovery-pre-fix-control.log.gz)
fails on the missing generation advance.

The [final guarded recovery receipt](dreadnaught-recovery-v6.json) covers actual
owned resource commit, normal Input, source-bound request and whole selected
writer publication of one new F4 lifetime. The old live tuple authorizes
replacement only; fresh current live evidence is still required before death
can count. Earned/sibling state, delayed readiness, partial-write retry,
cancellation, leave/return, newer constructors and ordinary personal respawn
have explicit controls. Authenticated character plus join identity fences the
three opted-in core inputs; two receivers with colliding join/generation/sequence
values keep distinct receipts, reject uncommitted decoded input, and complete
source handoff without borrowing or blocking another receiver's restart.

All 133 final Dread/MissionPresentation cases pass. Group membership and current
readiness are explicit protocol fixtures; native multiplayer allocation and
physical playability are not claimed. The [current mission note](../../../notes/the-dreadnaught.md)
records the serving model and its limits.

## Diagnostic and adapter limits

The [25-case producer review](restart-respawn-producer-review.json) retains exact
cold histories and distinguishes source-declared reactivation, renewed scanner
challenges, trusted cohort premises and unsupported forced recovery. Its
[stronger predecessor proof](restart-respawn-rearmed-predecessor-proof.json.gz)
requires another reconnect before the unearned unavailable Chamber Witch is
explicitly rearmed; it does not claim automatic same-session recovery. The
earlier [weaker proof](restart-respawn-continuations.json) remains historical.
The old Dreadnaught generation9 producer assumption is withdrawn and replaced by
the independently tested guarded writer boundary above.

All personal-respawn diagnostic pairs inject legacy `solo=true` death without
the current production classifier. Their VM continuations do not establish
ordinary native death/revive. The separate checkpoint review qualifies 44 of 48
callbacks under current serving restriction policy; Dread Patrol's two Hunt
attempts and Dreadnaught Cores lack an ordinary wipe producer, while Crota's
diagnostic receives an unsupported strike callback. Fixed suffixes after restart, reordered
events or changed prerequisites do not close the legal action set and are not
automatically deadlocks.

Guardian's terminal is `guardian.effect`/script postgame; five film terminals are
owned retirement/postgame. Completion and result timing belong to their BAP
adapters. The [focused adapter selectors](checks.json) cover Guardian and all six
film handoffs separately. Some adapter suffix tests explicitly prepare prior
earned state; they are not native cold walkthroughs. Offline script admission,
wire publication and reviewed local gates remain distinct from independently
grounded travel, visibility, damage and native callback feasibility.

The [integration receipts](../integration/README.md) preserve the 11,195-pass
full Go predecessor and final changed-scope tests, server build, pinned
staticcheck, formatting and unchanged Python validation. No RPCS3, commit or
push was performed.
