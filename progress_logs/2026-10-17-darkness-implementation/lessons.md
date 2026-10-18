# Darkness and checkpoint implementation lessons

This records findings from the October17 work. Native acceptance is scoped in
the individual receipts; passing an offline model does not establish every
retail boundary or every possible client ordering.

## Protocol and implementation

| Finding | Earlier check that would have helped |
| --- | --- |
| Respawn restriction is an explicit Boolean combined with the native map identity. Changing a lifetime phase or stopping a timer does not clear it. | Trace the native predicate and each input separately; assert explicit clear before reset/unload and fresh rearm afterward. |
| Reset, slice transition, membership load and player readiness advance independently. A transient acquisition State2 need not be transmitted. | Replay sparse, split and coalesced captured reports through the actual planner; recover the producer before requiring every numeric intermediate value. |
| A valid Started report can precede the corresponding Current report. | Test both observed orderings with exact epoch, map and ownership fences; distinguish retaining evidence from consuming it. |
| Native local membership epochs and shared mission scene epochs are different identities. | Use unequal per-player epochs and asynchronous travel in tests, including A→B→A with retained old reports. |
| Scene restoration and final Darkness publication have different readiness requirements. Some scripts establish readiness during scene entry. | Run existing cold admission and explicit Resume tests unchanged, in addition to new Darkness tests. The full suite caught14 regressions missed by the narrow selection. |
| A reporting host can carry another admitted player's Ghost interaction. Reporter and initiator are distinct fields. | Preserve the captured mixed-identity request; verify the admitted initiator and private simulator ownership without relaxing generic ownership checks. |
| One-shot interactions can arrive during publication. | Exercise both input orders and failed writes through the durable event/outbox path; retry delivery without requiring a second client interaction. |
| An auxiliary checkpoint rejoin request can precede primary acquisition and may not be repeated. | Replay the complete multi-connection sequence. A test that manually resends the request after acquisition can hide lost intent. Distinguish authored auxiliary connections from admitted world connections without granting the latter mission-input authority. |
| A fixture can contain the right packets while its test omits a decisive part of their sequence. Queen10 released entities/sensors before withdrawing its world peer. | Feed the captured C20/C19/C0e prefix through actual handlers, and assert the resulting source ownership across release. Merely storing the release rows or starting from an already-withdrawn fixture does not cover that transition. |
| A connection can describe the current scene while owning an adjacent requested scene. Public map slices can also host restricted encounters. | Join the exact source peer owner to the admission token; neither the account identity nor a Current field alone establishes ownership. Keep source ownership, target context and restriction policy separate. |
| Actual deaths can arrive on a world connection before or after corroborating primary player state. | Check both hardware-observed orders, duplicate incidents, stale lives, respawn cancellation and exact current ownership. Do not grant unrelated combat authority from personal lifecycle evidence. |
| Deduplicating scene observations does not make the shared script scene a per-player location. A real peer backtrack can still change it. | Hold one primary stationary while another makes actual crossings; assert local restriction stays correct, then remove the traveler and exercise the remaining player's death, interruption, arm and retry. Presentation and recovery must use coherent targets. |
| A departed participant can remain in group history even when the current admitted roster is solo. | Run the survivor's real checkpoint C20/C19 through the outer routing handler; a group-crossing handler must not intercept an exact active checkpoint's controls merely because the historical participant slice has two entries. |
| A same-room party wipe and deaths split across maps need different recovery handling. | Model the current admitted roster, unknown versus positively dead members, departures, surviving peers and per-member fresh readiness; confirm native control after recovery. |

Meaningful negative controls mattered: the old Ghost rejection and old
acquisition predicate fail the new independent fixtures. A passing implementation
mirror would not demonstrate that. Tests also need the production locking and
catalog initialization contract; correcting those fixtures must not weaken the
behavior assertions or extend operation deadlines to conceal defects.

## Validation and navigation

- Use package Director layout coordinates and two known screen anchors to find
  an activity card. Physical mission geography does not locate its Director
  icon. Cayde's apparent missing-card problem was a navigation inference, not
  an established availability defect. Inspect the actual selected-reference
  projection before changing more progression flags.
- Use qualified floor routes and ordinary movement across triggers. Teleporting
  beyond a closed Ghost door is not evidence that the door interaction worked.
  An unsuccessful fall survey is not a checkpoint test; known enemy positions
  provide a bounded way to obtain an actual death when already accessible.
- Record ordinary public-area deaths separately from restricted-area wipes.
  Total death statistics alone do not identify which recovery path ran.
- A reset test requires explicit restriction clear, completed handshake, fresh
  rearm where intended, and ordinary player control. A false restriction bit or
  a Restarting screenshot alone does not prove recovery.
- Bound live observation by milestones as well as elapsed time. Cayde's exposed
  character went through15 genuine death/reset cycles during an unintended
  long interval without input. A probe should alert or stop at the first
  completed reset or second death so the owner can check control promptly.
  Unique new-life packets distinguish those deaths from replay, but repeated
  unattended cycles do not substitute for an ordinary movement check.
- Rendering and PINE status do not establish gameplay liveness. Use meaningful
  digital and analog input between checks; camera keepalive alone did not
  reliably prevent the gameplay idle watchdog.
- Use SQLite's backup API even after processes stop: committed data can remain
  in WAL. A copied main file or reconstructed inverse is not a complete historic
  preimage. Audit disposable identity changes separately from earned mission
  state and normal login reconciliation.
- Preserve trace files before reusing a harness whose startup truncates them.
  Verify the actual signed RPCN identity rather than guessing its numeric ID.
  Reassign accounts only after the previous owner confirms teardown.
- Use the correct request versus response layout when comparing packet fields.
  A response-shaped one-byte offset initially suggested a C03 token mismatch;
  exact request offsets showed equality. No codec change was needed.
- For native fireteam trials with accounts that are not friends, set the
  leader's Fireteam Privacy to Public. A disabled Join action under Friends
  Only is expected privacy behavior, not evidence of a server admission bug.

The coherent source snapshot, focused race results and independent fixture
reviews make targeted native failures actionable. They do not turn an
uncompleted native recovery into a pass; Queen's candidate9 reset stall remains
under investigation at the time of this entry.

## Later candidate12 follow-up

The earlier candidate9 status above is historical. Candidate12 passed the
combined offline checks, but Queen's targeted native reset still stalled after
progressing farther. Its preserved sequence adds three concrete checks:

- A release acknowledgement can complete a claim published before source
  withdrawal. Retain the original whole-written claim's mask, kind and epoch;
  a later mutable entity epoch is not its provenance. Completing that claim
  does not grant new ownership or prove final scene readiness.
- A coalesced Current/Requested message can carry valid request intent before
  acquisition while its old Current is not reset completion. Exercise the
  exact combined message before and after acquisition: the special pre-acquire
  projection must not swallow a legitimate later Current report.
- Retain an accepted one-shot fact before every fallible preceding publication.
  Retaining it only after an earlier write succeeds still loses the input when
  that write fails. Test the full chain through the actual frozen write receipt.

The paired trial also exposed harness preflight gaps. A supervisor consuming
an append-only view cannot be paired with a mirror that atomically replaces that
view at each poll. Exercise multiple mirror refreshes before live control. Check
local space as well as remote space: local ENOSPC stopped the mirror while the
remote game and canonical trace continued. Resume only from a verified complete
record boundary, and do not replay a guarded teleport whose write may already
have committed. Inactive reference media was archived with per-file hash checks;
active session logs and native evidence were not removed.

The failed paired wipe disproved another fixture assumption: two admitted views
of one scene do not each privately simulate it. The host owns simulation; the
guest remains a view with its own identity and readiness. The earlier synthetic
fixture enabled both local owners and suppressed the real membership publisher,
hiding a fatal guest-arm error. Future party fixtures must exercise actual
writer/membership/canonical-owner reconciliation, or state their narrower scope
and pair it with an integration regression. Preflight the whole cohort before
publishing a countdown; a valid input encountering not-yet-ready server state
must not leave half a group counting down while disconnecting the other half.

## Candidate13/14 integration follow-up

A client prefix stopped by a server failure shows only the next response the
client could send. The Queen12 prefix contained one purge because the server
never acknowledged it. Queen13 then exposed a second already-delivered claim.
Enumerate all outstanding server-written obligations, and compare ordinary
same-run exchanges, before treating a captured failed prefix as complete. Keep
that obligation set separate from the first claim that gates scene readiness.

Name-filtered tests also require a coverage boundary. The paired ownership fix
passed 183 selected top-level tests, but the complete BAP package found six
additional failures under Scoped, Promoted and DevilsCheckpoint names. A shared
acquisition/identity helper affects callers outside its feature's naming prefix.
Use selected tests for fast iteration and the complete affected package before
claiming integration closure. Diagnose omitted failures independently; stronger
preconditions may reveal invalid fixtures or real continuation regressions.

The paired14c failure adds an envelope-level fixture requirement. Its real release
requests used nonzero outer C08 header values; earlier tests reused captured
bodies inside newly constructed zero-header requests. The bytes inside the body
were genuine, but the test bypassed the actual routing decision. Retain and parse
the full request envelope, including headers, connection role and packet ordering,
when claiming native-prefix coverage. Derive unknown header semantics before
loosening scope checks. Also join the exact journal timestamps: later reconnect
reconstruction events were initially mistaken for causes of the earlier stall.
