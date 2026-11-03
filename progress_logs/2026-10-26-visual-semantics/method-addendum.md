# Visual audit method addendum

October 26, 2026. These findings arose during the current audit; they do not
replace the individual result scopes or original receipts.

- Preserve every experiment image under a unique case/phase/attempt name and
  verify its hash before review. Snapshot accepted originals separately. A reused
  filename erased some timer controls; the loss and an explicitly reviewed
  alternative baseline are recorded in the presentation results.
- Check original image hashes/pixels before inferring a UI transition from a tool
  preview. Equipment previews appeared black although the saved images were
  identical. PINE replies and BAP heartbeats alone did not establish responsive UI.
- Qualify actual controller effects. This PS3 setup uses R1 to fire. Direct pad
  pulses and a preconnected YAML flow have different connection/release behavior;
  a stalled client prevented isolating that difference. No shared helper defect
  has been established.
- Between short in-world experiment blocks, verify a real walk/jump on known
  safe floor, then restore the viewing baseline. Firing alone did not prevent
  inactivity returns. Measured movement is evidence of input, not yet proof of
  the native inactivity threshold.
- Inspect effective runtime configuration. Unquoted YAML `Null` was null, not
  the audio enum string. The equipment client actually selected Cubeb. Accepted
  comparisons held that effective configuration; disabled audio was not an assist.
- An omitted optional field retains client state. Restoring a Go nil pointer
  does not reset a native timer/display field to its constructor default.
- Timer remaining time, maximum, sample reference, extrapolation flag and rate
  require independent controls. A running flag can expose an old stored value;
  it does not inherently freeze the last displayed instant.
- Squad quota, current allocated population and allocation generation are
  separate. Lowering quota left existing actors active; changing generation
  retired bindings without proving death or kill credit.
- Item base level, quality, required level, displayed Attack and character Light
  are distinct. Stored PowerLevel currently has origin-dependent semantics and
  must not be used as an unquestioned substitute for any one of them.
- Preserve verification context before a requested time window. Tower route
  filtering discarded admission identity before the first abdication; the full
  same-admission sequence passed the unchanged epoch check. Earlier events must
  seed context without being counted as new transitions.
- Existing-lifetime timestamp updates do not settle constructor-time daylight
  anchoring. Receipt in native memory is not a visual sky effect.
- A failed preparation command must prevent startup across the entire tool
  orchestration, not just inside one shell invocation. A cross-filesystem move
  failed before a reused launcher truncated the Guardian-002 trace. A later
  equipment preparation also failed on a root-owned request file, but its
  accepted originals were already preserved and the accidental startup was
  stopped before input. Use the
  [fresh trace preflight](infrastructure/trial-launch-preflight.md), verify all
  preparation results, and atomically claim a never-used trace directory.
- Keep private probe adapters outside production edits. One equipment naming
  overlay temporarily copied a private registry hook into the local source;
  focused compilation caught it. The original file was restored and verified
  before reapplying and testing only the naming change. Serving binaries were
  unchanged. Review the complete final diff, not just the intended renames.

Source wrappers and aliases share semantic evidence only after their actual
consumer/encoding relationship is reviewed. An accepted subcase never validates
all values, consumers, content definitions, or indirect policy using that field.

### Shared local-auth preflight (October 26, evening)

A fresh two-account Tower fixture passed identity, foreign-key and typed roster
projection checks, but the first HTTP SignOn returned 503 before any BAP traffic.
The existing local-account bindings scope BAP sessions; the HTTP callback in
`newGameHTTPHandler` still invokes `IssueLocalLogin` on an unscoped store, whose
`CurrentAccount` correctly rejects an ambiguous two-account database.

This is an explicitly insecure local-auth harness limitation, not a demonstrated
failure of verified RPCN authentication or a social-field result. The owner held
both clients before further authentication and preserved the failed preflight.
A private adapter is being reviewed to select an existing explicit account view
from the two leased actual peer addresses. Forwarded headers, unknown sources,
and arbitrary account creation are excluded. The ordinary production sources
and prior isolated fixtures are retained unchanged by that adapter.

Root reviewed the complete private adapter before build: the additional callback
is selected only for the insecure shared fixture, reads `RemoteAddr`, enforces
the exact two-entry lease, and calls `WithAccount` followed by `IssueLocalLogin`.
The verified-RPCN branch is unchanged. Tests must pass against a copied,
hash-qualified fixture before starting the new evidence lifetime. The reviewed
patch is `environment/shared-tower/private-http-adapter.patch`.

The fixture tests, existing authentication checks and isolated build passed.
Both native clients subsequently authenticated as their distinct accounts,
entered the same Tower and rendered the other named Guardian. That qualifies
the paired test setup; individual social fields still require their own controls.

### Prepared encounters for field verification

A disclosed disposable encounter fixture can supply a known actor or device
for this audit. There is no need to earn every preceding mission objective to
test a field's visible meaning. Preserve fixture provenance, establish the live
binding and valid rendering context, and record the treatment and restoration.
Such a result verifies only the field under test. It is not evidence of earned
mission progression, encounter solvability or rewards.

### Private guard assumptions must match the serving route

The first paired Name/Team inspection in run003 refused a valid Tower admission
before publishing any field. The private fixture had assumed a generated
`activityServiceLeases` entry. Actual Tower service selection uses
`bindTowerStream`; its validated C03 identity and main admission token/connection
remain the appropriate ownership evidence. The replacement private predicate
retains account, character, generation, current service token, room, slot,
bubble, epoch and readiness checks, and explicitly tests the lease-absent route.
This is a diagnostic-fixture correction, not a production admission defect.

Derive new guards from the actual route's producers before requiring them.
Refusals should report each observed predicate so one failure does not require
another build merely to identify the failed assumption. Freeze originals and
stop the owned clients during extended source/build work. During short live
comparisons, maintain ordinary bounded input; active rendering alone does not
prevent the game's inactivity timeout.

Read original tooltip pixels at their native size before claiming a label is
absent. The SUROS screenshot's low-contrast **Exotic** text was missed on the
first worker review and recovered during independent review. Preserve the
original artifact and append the correction to the evidence history.

### Results counter guard and ordinary clock movement (October 27)

The prepared Results screen in presentation trial stats011 rendered Kills 8,
Precision 2 and Deaths 1, but both requested kill-counter changes were rejected
before transport because the private comparison required the entire scoreboard's
unrelated clock reference to stay fixed. Recapturing the baseline did not fix this.
`gameplayStatusResponse` emits normal clock samples while the gameplay clock is
running; `commitGameplayClock` retains those ticks, and `preserveGameplayClock`
keeps them during stat publications. A presentation-only Results fixture does
not perform earned mission completion or its terminal clock publication.

For the next bounded counter check, preserve ownership, activity lifetime, world
identity and all other score fields. Record ordinary clock changes as an explicit
covariate rather than rejecting every sample. A clock comparison exception needs
its own narrow source review; it must not exempt arbitrary scoreboard differences.
The failed trial remains a preparation failure with no counter-field result.


### Verify the prerequisites themselves

During the continued capture-reset check, exact arrival at a navigation waypoint
was initially stricter than the actual experiment required. Teleporting inside a
ring also did not reliably create native contact. Qualify a short, safe approach
outside the event experiment, use ordinary movement across the boundary with
bounded position feedback, and use actual contact, the interaction prompt and
defense acknowledgement as gameplay prerequisites. A waypoint tolerance guides
travel; it is not automatically a source-derived eligibility rule. Freeze the
measured pose after the Ghost interaction rather than before its camera motion.
Documented OCR glyph errors in an original prompt image can be handled narrowly;
they do not justify skipping native acknowledgement or accepting arbitrary text.

Council ImmediateRevision preparation initially required an active motion wrapper.
Source review corrected that assumption: target/current updates and the visibility
threshold execute independently of that optional wrapper and group. Its absence
blocks a demonstrated moving-mesh oracle, not all pane-timing comparisons. Keep
the refused run and the correction; require normal-transition timing evidence
before an Immediate contrast. FFmpeg capture frame count alone does not establish
that many distinct rendered game frames or alignment with simulation ticks.

When a recently qualified activity will not launch, compare the exact fixture,
Director publication and cursor evidence with the prior owner before inventing
new eligibility flags. These are setup failures, not field-semantic results.


### Real receipts and asynchronous application

CAPTURE001 reached its qualified native baseline but its host reader expected
`Arguments` while the actual object receipt serialized `arguments`. Replay the
complete sequence with the real queued-writer result shape, including mixed-case
nested fields and partial-write results. Hand-built success dictionaries are not
an adequate preflight for the orchestration boundary.

CAPTURE002 later wrote A/N/B/C successfully but checked C's native reset latch
before the client applied the new revision. Whole-write acknowledgement proves
transport completion, not immediate native application. Each step needs bounded
read-only polling that tolerates the prior coherent state until the deadline,
rejects unexpected states, and retains owner/contact/pose invariants. Equal-revision
experiments deliberately retaining an old latch need their own expected state.
Do not resend uncertain writes. Exercise delayed application at every leg in the
offline host replay, including the final release and cleanup paths.

Cleanup must execute inside the continuous host sequence while its original
guards remain valid. On known-write failure, immediately requalify the actual
same-life state and either perform the approved monotonic restoration or stop
without another write. Waiting for a model turn can consume the entire guard
window: CAPTURE002's later check was132 seconds after C and correctly refused.
That refusal and the partial originals remain evidence; they do not constitute
a C reset-field failure or a completed A/B/A test.

### Stop source tracing when a controlled visual experiment can answer the question

October 28 follow-up: a complete native call graph is not a prerequisite for
every field trial. An exact typed wire leaf, legal contrasting values, a known
loaded recipient and a positive visible baseline can make a reversible experiment
informative. The grenade proposal reaches the actual player loadout but leaves
an indirect input adapter unresolved; an actual throw can test the downstream
effect. The patrol-terminal proposal has a known working prompt and an exact
Boolean leaf even though its native setter remains unlocated. These are proposed
experiments, not accepted findings.

Keep companions fixed and verify the actual outgoing delta. If the native client
has more than one representation, test them separately rather than silently
changing both; selected item abilities and the World ability vector are one such
case. A clear visible response can qualify the tested consumer. No visible change
without demonstrated sensitivity remains inconclusive, not evidence of an unused
field or an incorrect name. Do not replace a practical visual readiness check
with a new requirement to recover another memory field: a full grenade HUD icon,
actual throw and visible charge consumption can qualify readiness without a new
cooldown-memory investigation.

Keep setup intervals distinct from measurement. Capture trial012 compared poses
across expensive component discovery and failed before any field publication.
Trial013 moved discovery before a bounded readiness check, logged actual rejected
values, and retained the original post-Ghost measurement guards. Its successful
release result does not retroactively turn012 into a field test.

For composed native offsets, retain and evaluate the derivation instead of
transcribing the final address independently. The grenade read-only guard caught
an incorrect claim that player `+0x840` plus assembled `+0x418` yielded `+0x1258`;
the correct sum is `+0xc58`. The refusal occurred after an unchanged item-A
publication and before any throw or B treatment. Verify each addition against
the retained source bases, keep the failed observation, and requalify the owned
object after correcting a read-only helper. A successful schema decode does not
validate a separately derived native-memory address.

Use the recorded platform's controller map. The first grenade baseline pulse
used L1 and neither threw a grenade nor consumed charge. The qualified PS3 route
notes map L1 to aim and L2 to grenade. Keep that attempt as an input/setup failure,
correct only the ordinary input and require a real positive throw before any
field treatment. Do not import a newer console's familiar default layout into a
PS3 experiment, or classify an ineffective button press as evidence about a
transmitted ability field.

### October 28: recover ordinary UI setup without invalidating the experiment

OCR is an aid, not a mandatory gate when the supervising worker can directly
read the original screenshot. A bright-background OCR failure must not tear
down an otherwise owned, responsive client. Likewise an already-open tooltip
may retain its text: use normal cursor leave/rehover or a bounded menu reopen,
and check the actual packet ordering before interpreting insensitivity.

Resolve ordinary navigation, dependency, prompt and camera setup issues in the
same live session before freezing the measured baseline. Reserve automatic
teardown for actual ownership/source uncertainty, uncertain writes, or a
demonstrated stalled client. Once measurement starts, retain the exact target,
held-sibling and restored-value checks. These changes reduce setup failures;
they do not turn a missing treatment or insensitive view into visual proof.

### October 28: BAP account binding and HTTP bootstrap use separate scopes

ENV203 runtime020 stopped before BAP admission because frozen HTTP insecure
SignOn issued through the unscoped root Store. Its `IssueLocalLogin` requires
an explicit account view or a sole account. The BAP `-local-account-bindings`
map scopes connections after login; it does not scope this HTTP issuer.
Preserving a multi-account earned snapshot and testing BAP admission alone
therefore did not qualify startup. Reuse the reviewed P04 tenant extractor,
preserve the selected owner's related gameplay rows, and exercise the actual
HTTP handler with the root Store before native boot. ENV021 independently
controls the five-account503 and projected one-account200, checks the issued
opaque login's exact owner/key lookup, and retains foreign-key/integrity checks.
This is a disposable fixture/startup finding; production auth and access flags
are unchanged, and no cinematic field result follows from it.

Source and proof: `environment/cinematic203-extract-earned021.py.txt`,
`environment/cinematic203-http-bootstrap021-test.go.txt`,
`environment/cinematic203-checks021.py.txt`; original receipts remain under
`environment/trial-001/cinematic203-earned021/` on the retained NAS.

A retained account also needs the owned platform name used by the current
client. In runtime022 the exact C01f8 character key and P4 owner were correct,
but the bound session captured the old account `DisplayName`. Its actual C17
self lookup used the current RPCN online name, so normal C18 returned key zero.
No self P0/P2 subscriptions or full World profile followed; the native header
remained0/0 and Launch emitted no C2A despite the green card. Match only the
disposable account's display-name metadata to the actual owned self query;
retain keys, gameplay, progression and original masters. Exercise the actual
self lookup and normal subscription publication boundary offline before the
next boot. Do not force P0/P2 pages or weaken the production acknowledgement
gate. See `environment/cinematic203-self-startup023-test.go.txt` and the
retained `cinematic203-earned023` metadata/actual-input receipts.
