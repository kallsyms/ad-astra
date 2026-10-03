# Retained mission countdown to results — September 29, 2026

This bounded change generates the terminal timer and full lifetime in one S05
application stage. It does not establish complete response-window or encrypted
BAP parity, combat/reward causality, or the final native mission acceptance.

## Independent preceding state and event

`v2/internal/bap/offline_story_results_causal_test.go` reads the existing
June16 hardware capture, SHA256
`f2c98a8cb8e38ae4b87e1236e587d40cf514a71d3223fce2994ede1d78e52099`:
`captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`.
These are three mission neighborhoods in one run, not three independent runs.

| Mission | Earlier countdown | Terminal target | Prior sample + remaining | Retained lifetime +4c4 |
| --- | --- | --- | --- | --- |
| Restoration, connection2 | 5352 | 5478 | 4483 + 300 = 4783 | 17167 |
| Dark Within, connection9 | 51422 | 53386 | 4303 + 300 = 4603 | 45228 |
| Warmind, connection13 | 60774 | 60901 | 7466 + 300 = 7766 | 25737 |

Only rows strictly before the target restore typed timer/lifetime authority,
service credentials, response context and sensor sequence floor. The captured
service token is issued through this test issuer's entropy input and actual
lease/admission checks. The target is comparison-only; its clocks, fields and
contexts never initialize the generator. Timer parsing shares the typed
ActivityTimerState codec; lifetime parsing reuses the existing strict reader.

The unmodified mission definitions are opened with a durable game-store
checkpoint. Earlier native Countdown establishes the corresponding already
completed adapter phase (`fallen_cleared`, `hive_cleared`, `mission_complete`).
This is a declared preceding-state boundary, not reconstructed combat. The
real `scheduleMissionResults` callback dispatches `mission.countdown.elapsed`,
then `activityInstance.drain` delivers the outbox through the actual BAP writer
and write acknowledgement. The writer is joined before inspecting output.

The clock origin is explicitly reconstructed: last preceding S05 sequence
4751/4571/7736 is the floor and frame at virtual now. The earlier timer deadline
supplies a remaining delay of3.2/3.2/3.0seconds. This is a valid declared world
clock/event model, not a recovered retail dispatch timestamp or native origin.
The fixture's sessionPlaintext transport encrypts the test write, but does not
establish captured encrypted-wire equality.

## Findings and shared correction

All six complete records now match: the228-bit timer and407-bit lifetime in
each target. The terminal timer's Running flag remains true; calling this a
stopped timer would be misleading. Its zero remaining fields and sample derive
from the earlier deadline and remain stable if publication is delayed.

Previously the real `activity.results` path sent a timer row first, then a
separate lifetime row. The projector-only first audit saw only that second
half; it did not prove the full serving path omitted the timer. The corrected
shared projector publishes both together, preserving native001df644's complete
record-chain decode/apply/callback boundary. Countdown start and Guardian's
separate cinematic path retain their existing boundaries.

`missionPublicationStages` now counts authored command reservations separately
from derived companion records. The timer accompanying the results command
is not a second authored command. Existing Guardian/story command reservations
remain unchanged. Under the declared elapsed event the results S05 header
matches4784/4604/7767, one after the retained deadline. Initial countdown rows
have sample equal to header; a universal header-minus-one rule is unsupported.

ActivityLifetimeState's native +4c4 retains its Unknown name. A bounded native
pass confirmed schema808008a3 at011ce8e8, size0x504, enumerated direct field and
address operations, and examined0010bc6c/002aa608/006655d8 and
00a9b240/00a9b2a4/00a9b358. Those candidates were unrelated HTTP/animation/lock
structures; they did not establish the field's update owner. The correction
therefore preserves it only from Countdown to Results and subsequent Results
re-publication. Unrelated phase commands keep their existing policy.

Every preceding full lifetime observation in these three neighborhoods uses
authority reset1 (initial, Ready, Playing, refresh and Countdown), as do all
three terminal targets. Native001df644 resets the schema before full decode;
the typed lifetime serializer supplies every field. This patch scopes full
reset to Results publication. Earlier full lifetime publications with reset0
remain an explicit broader parity item, not silently declared solved.

Ghidra used the owned temporary analysis project and discarded edits after
headless execution. Original CA-only ELF SHA256 is
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`;
manifest: `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
The decompiler helper temporarily NOPs save thunks/corrects no-return metadata
in its analysis copy. No gameplay executable was modified by this work.

## Open complete-window boundary

Generated context458/488/673 still precedes the corresponding retail coupled
row459/489/674. Each target transport packet also contains a6-byte empty S05.
Complete generated response windows therefore remain0/3.

The last earlier C0f is5473/53358/60893, but these clients send it roughly every
2seconds while the neighboring empty S05s arrive roughly every3seconds and
advance30ticks. Terminal empty-status sequences4781/4601/7766 differ from the
coupled results headers. Current C0f handling replies immediately; separate
C06/liveness paths also have explicitly local status policies. No synthetic
status was added and no cadence changed to fit these targets. Independent
run/native evidence and complete pending publication state remain needed.

An initial full BAP check exposed the Lair results-only unit fixture starting
at mission_complete without its preceding countdown authority. The fixture now
restores that owned timer; the completion-through-results case already passed.
Normal regressions cover delayed publication, same-phase re-publication,
unrelated phase isolation, and absent/overflowed countdown rejection without
consuming output/state. Full payload equality stays in the opt-in audit.

## Checked source

Source manifest1214 files, SHA256
`4447cef00e1fcf09c54ebb297e5d1b625d1cc19a69b843fba19dfbbb7784092c`.
Remote exact-source checks and final result hashes are recorded below once
complete. Frozen story-command write recovery is the next separate change;
this checkpoint does not fix the early storyApplied delivery latch.

Final test-only follow-up manifest1214 files:
`448f86eca1af70ae3e0bb10e8f1b67d88f03f69910fa5b466266d87b84aeff97`.
Production matches the4447 checkpoint. This adds the opt-in full-payload
assertion and the diagnosed Lair test timeout/stack reporting.

Validation on the exact manifested remote source:

- Full BAP on4447: pass16.852s; `results-deadline-full.log`,
  SHA256`750246fa717cc28d0ba0bb0746bca04d91da63e1a08f7dcd3c456a2159e105a9`.
- Affected race plus all three opt-in actual-event cases on448f: pass12.659s;
  `results-deadline-final-race.log`,
  SHA256`f6643a050226addbdee3805bb2741b2bc344eb02491668e861db0e7a09182ef7`.
  All three complete selected-account payloads are literally equal; outer
  context remains excluded from that claim and is printed separately.
- Pinned staticcheckv0.8.1 with offlineaudit and local diff/format checks pass.
  `results-deadline-final-static.log` is empty on success.

The initial race subset and isolated Lair completion both exceeded its old
2-second test limit. `results-lair-timeout-stack.log`,
SHA256`daada6e73e4af9c36fe8386cc8800ed3a575f2721eaf4a3e1fb22a0d8e3e243d`,
shows the drain runnable in SQLite columnText/Account through
BuildCharacterInvestmentResources; both writer workers were idle. There was
no race report or session/game mutex wait. The test now reports stacks on
failure and allows10seconds for its real DB work. The passing race completion
actually took2.77seconds. No production timeout changed.

Compact nonsecret proof:
`captures/ps3/analysis/peer-parity-20260929/results-deadline-proof.json`,
SHA256`aec8387fb464278e58ce026febca0cc7e234e084e774af2c0c480b79c6c7a1ab`.
Logs/source archives remain on the owned remote acceptance workspace;
the tracked proof records the necessary input boundaries and exact scalar
results without retaining credentials or full payload copies.
