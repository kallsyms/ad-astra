# Current-script deterministic solvability regression

User requested adapting and running the prior deterministic simulation on all
current missions/strikes, including the work retained on `script-verification`.
Current serving baseline is `321cf163`; pre-existing uncommitted notes/research
are preserved. Main remains checked out, with selective adaptation of branch
`9385bce9` tooling rather than a stale whole-tree merge.

## Final result

The current source completes the offline pass, including the Dreadnaught recovery
fix discovered during producer review. No RPCS3, commit or push was performed.

| Check | Final result |
| --- | --- |
| Gameplay roster | All 53 have a canonical terminal witness: 52 issue completion, Guardian reaches script postgame with separate adapter completion checks. |
| Film handoffs | Five scripts reach postgame; City Arrival is explicitly adapter-owned with separate lifecycle controls. |
| Actual-VM replay | 142 verified baselines; 1,119 trials; 52,780 dispatches across 72 policies; zero baseline, mandatory-property or unexpected-error mismatches. |
| Door audit | 116 exact histories; 106 assumed-open checks; zero ordering candidates or unknown checks on the sampled routes. |
| Final source checks | 133 focused recovery/presentation tests, 2,021 Go files formatted, production build and pinned staticcheck v0.8.1 pass. |
| Broader validation | The v5 predecessor passes 11,195 Go cases, with two skips. The final ownership successor has the focused checks above and a fresh complete game-test collection/all-policy replay. Unchanged Python discovery: 644 pass, 14 skip. |

The [final replay](replay/final-v6/final-v6-summary.json) and
[final validation receipts](integration/README.md) distinguish exact
successor evidence from inherited checks. The complete collection contains
1,354 opens, 42,090 dispatch records, 111 Drain calls and 26 Reload calls,
passes its original game tests and is untruncated.

All 128 original lost-goal diagnostic identities remain present. They were
investigated separately instead of being silently suppressed or declared traps.
The final roster still lacks exhaustive native producer and geometry coverage:
65 catalogued gates are unexercised, 60 have no event contract, 25 reset scopes
are incomplete, and no geometry partition is joined in this run. Those limits
prevent an unconditional claim that every possible gameplay sequence is solvable.

The replay worker owns collection and actual-VM operations; the coverage worker
owns current roster and legitimate cold-route seeds; the door worker owns the
assumed-barrier audit and source contracts. The [coordination ledger](coordination.json)
records leases and scope. No RPCS3, commit or push is requested.

Acceptance distinguishes:

- Verified deterministic baseline completion under declared input assumptions.
- Duplicate/reorder/reconnect/wipe/checkpoint results with valid prerequisites,
  recovery continuations and explicit unresolved frontiers.
- Independent finite physical/door contracts versus source-route assumptions
  and missing coverage.
- Harness/fixture omissions versus actual serving-policy regressions.

A reached terminal is an existential witness under the supplied model. An
unmodeled client/map input cannot be declared feasible, and an incomplete search
cannot establish absence of every soft lock. The final report must identify all
roster gaps and bound the claim instead of presenting a conditional pass as an
unconditional game-playability guarantee.

## Confirmed production defect and correction

The producer review found an unearned dead-core recovery gap in The Dreadnaught.
Observation replacement clears the current live witness. A subsequent admitted
bound-dead report could then be correctly refused destruction credit while the
ordinary enabled-only restoration retained that dead F4 lifetime. Cores is an
unrestricted area: a forced script checkpoint callback was not evidence of an
available ordinary wipe recovery.

The correction retains a separate non-crediting prior-live tuple. A matching,
current, scanned but unearned dead core requests a source-bound restart through
the existing core-state effect. The projector checks actual owned scene,
readiness, latest accepted getter and published authority generation. It does
not grant a kill or reset earned siblings. Failed writes retain one immutable
plan; stale scope cancels through the existing compare-and-restore publication
retirement logic. A later return can recover the retained dead lifetime, while
cancelled commands and newer constructors remain protected.

The negative control runs the new actual-ingress/whole-writer test against the
old Dreadnaught script and adapter: it fails because the requested new lifetime
remains generation 1 instead of advancing. The corrected implementation passes
129 focused Dreadnaught/presentation cases, including delayed readiness, newer
getters, failed writes, ordinary personal respawn, backtracking, revisit and
newer-constructor preservation. Final combined checks and a fresh all-policy
replay are recorded separately from the preserved predecessor. Authenticated
producer identity also prevents colliding peer counters from suppressing or
borrowing recovery requests; shared-outbox and source-handoff controls exercise
that boundary through committed sensor input.

## Evidence index

- [Canonical roster and adapter checks](coverage/registry-roster.json)
- [Replay, operation fidelity and diagnostic dispositions](replay/README.md)
- [Door audit and independently reviewed route prerequisites](doors/README.md)
- [Checkpoint producer qualification](doors/checkpoint-producer-summary.md)
- [Combined predecessor checks](integration/checks.json)

The 128 original lost-goal diagnostic suffixes remain recorded, not suppressed.
There are 47 forced-domain checkpoint continuations, but only 44 checkpoint
attempts are permitted by the actual policy under the declared receiver Current.
The three unrestricted-area attempts and Crota's unsupported strike callback
are excluded from actual wipe-recovery claims. Three personal-respawn cases
also used legacy, unqualified wipe inputs; ordinary current inputs are distinct.
The 41 reordered histories were reviewed against source scope, stage-enabled
producers and dependent actions. Native publication, allocation and physical
travel remain additional assumptions even where a domain continuation succeeds.
