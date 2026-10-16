# Mission HUD repairs — October 15, 2026

Scope: the audited Fallen S.A.B.E.R. countdown and Wolves’ Gambit Oracle
heading/count. Last Rites entry-heading verification has a separate owner.
Starting repository revision is `621ca384`; unrelated retained work is preserved.
No commit or push was requested.

## Installed objective findings

Wolves’ Gambit’s misleadingly named
`phase_raid_bridge.kill_captain_generic_objective._player_objective` is actually
the Oracle presentation. Registry `80fe7b83` field `0x18` selects localized bank
`80fe7b84`, whose English resource is `80fec6d7`. Config `80fe7bad`, definition
`80802993` at 1124, owns sensor `38ad3280:32:20`, category 0 and one authored
20-byte text row at 1264:

`069c0f73 149fbd53 149fbd53 811c9dc5 00020100`

Nonempty localized rows resolve `149fbd53` to **Destroy the Oracles** and
`069c0f73` to its network-disruption description. The row’s native progress
mode at byte 18 is 1. Config `80fe7baa`, sensor `38ad3280:32:17`, instead owns
**Eliminate the Fallen** and its Templar’s Well description. Thus the old
opening/Oracle projection selected the Oracle title during opening combat and
disabled it during the actual Oracle round. The repair selects those two
installed controllers at their corresponding stages; it does not invent a
string or reuse the upper-entrance objective.

Exact config/registry/string-bank hashes and the complete text-row bytes are
retained in `v2/internal/bap/testdata/wolves-gambit-hud-source.json`. Source
navigation follows the qualified retained package graph and seed at
`captures/ps3/analysis/20261013-wolves-gambit220-source/`. Duplicate localized
hash rows with empty strings remain visible in the fixture; they do not overwrite
nonempty translations.

Oracle progress now uses `Completed`/`Required`, deriving the numerator solely
from true facts for the six known `oracleDead` IDs. Each new qualified current
Oracle terminal publishes the updated objective once; repeated terminal samples
and stale reports do not repeat it. Reset/expiry/reentry retire the old count.
The reconstructed 60-second round deadline remains absent from the HUD, as in
the inspected retail frames. The current six-object scheduling and target-marker
parity are outside this label/count repair.

## SABER countdown contract

The existing 205000ms occupied-download policy remains explicit reconstruction.
The HUD now presents its remaining duration, pauses when the existing mission
policy pauses, and retires on the normal objective transition. Running timers
bind the original occupancy sample plus remaining duration to the final native
scene publication clock; later publication does not restart the timer. Ghost
acknowledgement, monitor exit/resume, observation restart, owned death and
respawn publish the corresponding current clock state.

The native Warsat capture fraction is independent. Its installed spawner
`3e36929d:4:121` uses template `80cc25d6` without a placement initialization
argument. Shared source analysis identifies that capture component’s base
180-second duration and participant-rate rules. This repair does not bind the
independent capture interface or equate that fraction with the 205-second
mission policy. The earlier raw `205000` display accusation was not demonstrated.

Additional bounded samples of the audit’s original 2015 recording
`https://www.youtube.com/watch?v=y7S2USkdSrM` show a teammate approaching the
Warsat at approximately 107 seconds, Ghost projection by 109 seconds, an expanded
stay-near description at 115 seconds, and a collapsed **Defend the Warsat 3:25**
caption at 117/118 seconds. Later samples show 3:12 at 130, 3:02 at 140, 2:57 at
145, and 2:51 at 151. Those are visible values, not proof that 205 seconds is the
initial retail duration: description expansion can conceal a running timer.
The earlier inference that a 3:00 timer started near 143 seconds was withdrawn
when the earlier frames were inspected. No exact retail all-player exit-pause,
start-delay or timeout behavior is claimed.

## Offline verification

Focused Wolves game tests passed on the shared remote build. The coordinator’s
combined BAP run passed the selected SABER, Wolves, Warsat, death and Last Rites
coverage. A new SABER game assertion initially counted the entire outbox and
incorrectly treated a legitimate carry-authorization command as a duplicate HUD
publication; it was narrowed to count the specific Warsat objective command.
The corrected game rerun and native presentation checks remain pending.

The new regressions cover installed text-row selection, known-Oracle-only
counts, no reconstructed Oracle clock, duplicate/stale/current-generation
terminals, round expiry/fresh reset, SABER occupancy pause/resume, observer
restart, invalid durable clock values and final scene-clock publication sampling.
`gofmt` and owned-file `git diff --check` passed locally. No local Go build was
attempted because local free space is critically low.

## Native reservation and remaining boundary

Approved host `a7950x` is reserved for one sequential controller owner using the
stopped `d1-strikes-client-20261008` profile, RPCN NPID `RPCS3_7KCJ0UIUcU`.
Its existing custom emulator hash is
`be149eae651d4452aded249d8ae6616685a533536fd37be1ffb90e134b6e733a`;
PPU and SPU both use LLVM. No emulator launch has occurred for these fixes yet.

The shortest Wolves check uses the authorized exact earned opening-cleared
revision20982 continuation with fresh connections and unchanged original
history/stats/rewards. The current script reload must add only its ordinary
`script.reloaded` event before fresh observation admission. Capture the Oracle
heading/count before and after one genuine native terminal; no sensor/counter
writes are permitted. The shortest SABER check is ordinary Ghost deployment and
two occupied frames several seconds apart, joined to the published F32 timer and
mission download state. These checks do not replay accepted mission endings.

## October 15 addendum: candidate and first native continuation

The coordinator’s sealed candidate1 passed focused HUD regressions and the
full `go test ./...` suite. Production binary SHA256 is
`c9ca7f0626f044b495028d6e3e419db46cf17b72d37eaeba714aafe316a61e33`.
The separate guarded earned-Wolves overlay passed all selected
`TestEarnedWolvesGambit` checks; its binary SHA256 is
`03c39f05c6570a4f138fa51a0012004638cd46403249449119b76b20b6af88b1`.
The overlay changes only four private admission hooks and two guard/test leaves,
retains exact20982 state/history/stats/reward checks, and permits the ordinary
current script reload event. It is absent from production.

The first native login resolved to a new RPCN account and never entered gameplay.
That negative is retained separately. The authorized fresh clone adapted one
existing `rpcn_identities.user_id` link for reserved NPID `RPCS3_7KCJ0UIUcU`; a
full table digest audit proved every other table unchanged. The exact original DB
SHA256 `8a3b0483ebb2bf0131c477a6df47eb4b98151d38e3a7106e012963945c5a8e10`
is preserved. The adapted prelaunch clone SHA256 is
`9915b9351f8bc52af1d712e1369041243af970ed6741f1b72e8f814bd5b5b8da`;
real login and selected character verified the earned Titan/runtime key.

Current128/content16 admitted the fresh restored scene. Native rendered
**Destroy the Oracles / 0 of6**. The initial authored lower-volume round began
during fly-in; read-only player probes refused nonplayable cameras and later a
missing runtime-log path before any write. Ordinary deaths/retries were retained.
The current custom profile’s runtime log is `/root/.cache/rpcs3/RPCS3.log`,
not the older continuation profile’s path. After guarded ownership qualification,
the standard bounded player vitality helper and unchanged qualified close44
relocation/aim routine produced a genuine rifle kill. Full-body native descriptor
decoding accepts Oracle44 C06 terminal frame1694 at1792114804.2392786,
generation1, no live entity; the next S05 frame1695 at1792114804.2451868
independently decodes F32 phase3 Completed1 Required6. Durable state records
only `oracle-ti:true`. The immediate kill screenshot still shows0; a settled
rendered1 remains to be captured, so no visual count pass is claimed yet.

Fresh Linux extraction now matches the retained SABER raw-resource hash and
proves category0 at definition1124+0x4c. Compact proof is
`captures/rpcs3/analysis/20261015-mission-hud-fixes/source/saber-objective-category.json`.
No PlayerMask addition is needed. The coordinator moved the bounded SABER
native probe to the completed Warsat worker’s isolated epyc2 profile; this worker
retains SABER source ownership and continues Wolves count verification.

## October 15 addendum: settled Wolves native pass and cleanup

The second continuation starts from a fresh clone with the same audited
identity-only SHA256. The helper waited read-only for the owned playable player
before binding bounded assistance; the original 13 kills, 15 deaths, 1 precision
kill and 9 primary kills remain unchanged throughout this HUD-only check.

Current 128/content 16 rendered **Destroy the Oracles / 0 of 6**. One genuine
rifle terminal for Oracle 44, generation 1, produced the native full-body C06
frame 536 at 1792115752.4611633 and the following S05 F32 frame 537 at
1792115752.46747, carrying Completed 1 / Required 6. Durable state contains only
`oracle-ti:true`. The settled full-frame screenshot, captured after six seconds,
visibly renders **1 of 6**. The original PNG SHA256 is
`86321d02ba4d6bfadb1495a83d1d2c802f15fcb713bdae9efb751fb4b834018f`.
The native mode-1 float-count getter and four-second increase animation were
independently recovered in
`captures/ps3/analysis/20261015-wolves-oracle-count-native/native-evidence.json`;
no count-field, phase-bounce or progress-producer change was needed. The direct
authority/header read helper proposed during diagnosis remained unused.

The natural round deadline then reset the native caption to **0 of 6**.
Ordinary Ghost navigation and a four-second Triangle hold returned to Orbit.
The owned emulator and server stopped; the original launcher was restored, both
configuration files retain their original hashes, and the exact original
earned database remains unchanged. Original 20982 event history still matches
its ordered SHA256, the single ordinary script reload is revision 20983, and no
activity award was added.

Compact source/build/identity/terminal/timer-state/image/cleanup provenance is
`captures/rpcs3/analysis/20261015-mission-hud-fixes/wolves/receipt.json`.
The folder retains scoped complete schema bodies without auth envelopes,
independent decoder receipts, full-frame JPEG derivatives, original PNG hashes,
0→1→0 and Orbit screenshots, and the immediate-zero negative. The SABER native
countdown check remains separately owned on the coordinator’s isolated epyc2
profile; its source category proof is already complete.

## October 15 addendum: SABER authored text and independent capture completion

The separate native countdown trial exposed a material source-selection error:
scenario `cb4a0b0c:32:6` renders **Decrypt Access Codes** and **Self-Destruct
Timer**, despite functioning countdown, exit pause and reentry resume. This is
retained as a wrong-text negative in
`captures/rpcs3/analysis/20261015-saber-hud-fix/`. The earlier category-0 receipt
qualifies that retired controller only; it does not qualify the selected row.

Fresh installed-package joins identify private `3e36929d:32:87`, configuration
`80cc24fa`, text mode 6/category 3. Its own registry selects bank `80cc244d` and
English `80cc3e08`; the exact row renders **Defend the Warsat**, **Stay near the
Warsat to prepare it for transmat.**, with an empty separate timer label.
Category 3 bypasses the category-1/5 membership eligibility gate. Source hashes,
row bytes and text-bank joins are retained in
`captures/rpcs3/analysis/20261015-mission-hud-fixes/source/fallen-saber-warsat-hud-source.json`
and the independent BAP test fixture. Every projection and completion explicitly
retires the old scenario controller; subsequent objectives also retire private
87. No invented localized text, timer label or phase bounce is used.

The same retail video independently shows capture 100% / Transmatting WARSAT
while **Defend the Warsat** has **0:53** remaining, followed by Open the Bunker.
The durable endpoint frames and provenance are
`captures/rpcs3/analysis/20261015-saber-hud-fix/retail-independent-deadline.json`.
The first readable 3:25 at 117/118 seconds is not evidence for the initial
maximum, because the earlier expanded description hides the digits. The user
correctly cautioned against treating percentage and countdown as one clock.

The previous script coupled success to 205 occupied seconds. The revised source
uses the actual receiver's native ownership terminal for success and retains the
existing 205-second clock solely as an explicitly reconstructed occupied maximum.
Typed `808029fe` on exact F4 `3e36929d:4:121` enables native `8080244d` feedback;
source method 12 omits it without that argument. Deployment holds native capture
reset, real Ghost ACK releases it, and stable HUD publications preserve revision
and generation. Each new attempt recreates the receiver because HoldReset resets
capture time/capturing team but does not clear an already-local OwnerTeam.

The adapter admits fresh, ordered committed F4 records, retains original receipt
time, and resolves request authority and the selected F12 team from published
baselines plus successful whole-write receipts. Planned release/roster changes
cannot authorize a terminal. A stable frozen objective write can retain valid
feedback. Missing baselines, ambiguous pending owners, foreign/stale generations,
wrong filters/reset echoes and unowned/unready/loading/withdrawn streams fail
closed. Mission policy requires a nonlocal owner followed by the published local
team in the same generation, reset, connection, scene and observation lifetime.
A 100% fraction alone is insufficient; the actual terminal may report fraction 0.
The original terminal timestamp is retained through later local reports.

Native capture can therefore advance while the maximum remains positive.
Maximum expiry grants no success: it retires the finite defense populations and
permits a fresh ordinary Ghost attempt. A still-current positive ring witness is
retained for that retry until superseded by an exit report. Unfinished scene
reentry also requires a fresh Ghost/receiver lifetime. These retry semantics,
occupied maximum, pause behavior, and three-wave scheduling remain documented
reconstruction policy; the exact initial retail maximum and authored failure
sequence are not established.

Coordinator candidate 6 passed its initial focused game/BAP checks. Its full
suite identified three older test fixtures that still omitted Ghost receipt time
or earned success from clock expiry; those fixtures now supply the current ACK
and independent native capture facts. Final review additionally tightened
published-authority/roster qualification before candidate 7. The reviewer accepted
all current source and lifecycle tests; final coordinator validation and bounded
native correct-heading / owner-terminal acceptance are pending at this entry.

The accepted Wolves run's actual game image is ELF SHA256
`81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`,
26,181,096 bytes, matching
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
That durable patch provenance is now included in its accepted receipt.

## October 15 addendum: final candidate 7 offline validation

The coordinator's final candidate 7 passed the full Go suite, pinned staticcheck
v0.8.1, formatting of 1,584 tracked/new server Go files and diff checks. Focused
PostgreSQL game/BAP validation passed in 0.960 / 7.631 seconds. The Warsat source
reviewer independently accepted the published-request/roster resolver, ordered
fresh receipt handling, native owner-transition policy and retry/reentry tests.
Source is frozen while the isolated native worker verifies private objective 87
and genuine capture completion with a positive independent countdown.

A compact source-policy map, test names and remaining reconstruction limits are
`captures/rpcs3/analysis/20261015-mission-hud-fixes/source/saber-policy-repair.json`.
This deliberately separates the native 180-second capture producer from the
retained reconstructed occupied maximum; it does not claim 205 seconds as a
sourced retail initial duration or equate capture fraction to clock progress.

## October 15 addendum: candidate 7 native heading pass and faster-host handoff

The separate candidate 7 native run rendered the correct **Defend the Warsat**
heading/countdown, matching held deployment and released capture feedback, and
verified outside pause / inside resume. It did not earn capture success: under
24–25 FPS combat load on epyc2, the native capture producer progressed more
slowly than the independent wall-clock maximum, which expired first. The
reconstructed retry correctly produced a fresh held receiver generation 2.
This is retained as a completion negative, without extending the maximum or
turning timer expiry into success.

The coordinator authorized the stopped a7950x namespace 109 for a faster repeat.
A read-only handoff verified no RPCS3 process/PINE owner, the running client
container and stopped server, unchanged custom LLVM emulator and actual game
image hashes, and the existing level-40/300 earned character. The accepted Wolves
final database SHA256 is
`44c1cf0364fc2dc088815c9b5044ccc229b8438e76a92597179d69b79c314253`;
that database and exact original 20982 fixture remain preserved. The native
worker will use a fresh SABER clone and the existing approved entry helper if
needed, retaining the host's own RPCN profile rather than transplanting the
epyc2 identity. This worker made only read-only preflight calls and transferred
all controller ownership. Source remains frozen at candidate 7.

## October 15 addendum: serving integration bounds the native terminal gap

The faster-host assumption did not hold: a7950x reported about 20 FPS before
starting defense. Its retained pre-Ghost response independently shows generation
1, held reset revision 2, fraction code 0 and nonlocal owner -2 while the ring
remains occupied, including a stable hold across roughly 88 seconds. This
confirms the deployment reset boundary but does not prove native SABER success.

At the coordinator's request, a test-only integration now connects the previously
separate qualifier and mission-policy checks:
`TestFallenSaberNativeOwnerFixtureServesPersistsAndPublishesShoreScan` in
`v2/internal/bap/fallen_saber_capture_integration_test.go`. It uses the accepted
patrol's same-receiver nonlocal/local native C06 bodies from
`captures/rpcs3/analysis/20261015-warsat-progress/capture-feedback.json`.
The original hashes, frame times, full bodies and explicit adaptation are retained
in `v2/internal/bap/testdata/saber-capture-native-owner-transition.json`.
Only the F4 registry/index bits are retargeted to SABER 121; all received native
header, generation, values, reset, owner, fraction and sequence bits are unchanged.
The original baseline-to-terminal interval is retained. These are adapted patrol
packets, not a native SABER capture.

Prior Ghost/admission/clock context and the whole-packet commit boundary are
supplied by the fixture; SignOn and `destinationCoreSensorFeedback` are not
replayed. The test then exercises the actual serving `authoredStrikeInput`,
production `FallenSaberDefinition`, SQLite game store, mission projector and real
command writer. It proves a nonlocal baseline cannot complete, the native local
owner/fraction-zero terminal persists `shore_scan` with 25 seconds of independent
maximum remaining, and actual F32 wire output retires Warsat 87 while activating
the installed shore objective 14. Duplicate delivery changes neither state nor
output. No quest facts, native activity result or activity award is granted.

The coordinator ran this test successfully in 1.909 seconds and independently
reviewed the adaptation and persistence/wire assertions. Production candidate 7
is unchanged. This narrows the remaining uncertainty to live SABER capture
completion under the reconstructed maximum on the available emulator hardware;
it does not replace that live acceptance or claim retail timeout parity.

The native worker completed ordinary Orbit and stopped both owned trials, with
launchers restored and prior-instance/reward audits retained. Durable negatives
and positive HUD boundaries are
`captures/rpcs3/analysis/20261015-saber-hud-fix/candidate7-epyc-timeout/native-timeout-negative.json`
and
`captures/rpcs3/analysis/20261015-saber-hud-fix/candidate7-a795-performance/native-performance-negative.json`.
This worker independently viewed the active Defend/countdown, equal outside
2:45 frames, resumed 2:37 frame, held deployment/real Ghost prompt and ordinary
Orbit images. The held private mode-6 preview shows 0 below its heading while the
timer is disabled; retail pre-Ghost presentation is not qualified here. Active
HUD behavior and reset feedback are accepted; live SABER owner-terminal success
remains explicitly unverified. No source duration was changed to force a pass.

Final coordinator validation: the full Go suite passed with the added integration
fixture. Staticcheck requested named sequential authority/phase reads instead of
two stateful calls in one Boolean expression; that test-only clarity edit then
passed the focused integration rerun in 1.944 seconds and pinned staticcheck
v0.8.1. Formatting of 1,585 Go files, diff and link checks passed. Production
candidate 7 and its binary hash are unchanged. The coordinator finalized current
notes/audit with the live SABER terminal gap and reconstruction limits explicit;
all owned trials are stopped, and no further source work remains in this lane.
