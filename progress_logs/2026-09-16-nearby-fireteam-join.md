# September 16, 2026: nearby Game-list fireteam joining

Requested validation: independently load two players into a public Tower, select
another player in Roster → Game, and use Join Fireteam. The two test accounts
were temporarily removed from one another's local RPCN friend lists so this
could not silently exercise the Friends path instead. Host privacy was set to
Public through the native roster menu; Friends Only is the default.

Both clients ran headlessly on a3950x with the custom RPCS3 remote-pad/PINE
build, LLVM recompilers, and the previously established eager-descriptor setting.
Control used `tools/rpcs3ctl.py` through `Remote` from
`tools/rpcs3_visual_drive.py`. The certificate/manifest-only game binary has
provenance in
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No gameplay, roster, or joinability client patches were used. The isolated
server used the Tower seed and explicit local account bindings, not production.

## Initial failure on 6491178

Both independent Tower launches succeeded. Each roster had two Game entries,
one Fireteam member, and an empty Friends column. Selecting the other Game entry
opened its native details menu with Join Fireteam and Send Friend Request.
Join Fireteam requested the leader's resource7 and displayed the native
confirmation that joining would leave the current activity.

At 16:53:20 UTC, accepting that confirmation sent activity C0e (peer leave).
`handleSharedTower` called `closeTowerGeneration`, which closed the guest's main
connection as well as its activity stream. The guest displayed Weasel. The
host remained connected and released the old reservation. Nearby discovery and
resource7 were already working; treating a normal activity leave as an account
transport failure prevented formation.

The fix separates graceful activity departure from transport failure. A normal
C0e removes the old activity membership and retires its activity streams while
keeping the main account connection alive and clearing its room binding. Old
activity streams are marked departed under the registry lock so a delayed
close callback cannot remove a new admission into the same room. Abrupt
transport failure retains the existing parallel-stream cleanup.

An intermediate trial reconnected the existing running games after the server
restart. Its public Tower guest admission failed before the Game-list test with
`tower join has no peer reservation`; the host had not sent a new C0c reservation.
Both emulators were then restarted for a fresh baseline. This retry is not
counted as successful nearby-join validation.

## Automated checks

On a3950x, the updated source passed `go test ./...`, focused race tests for
Tower graceful/abrupt departure and fireteam discovery, and staticcheck v0.8.1
for `./v2/internal/bap`. The first broad remote runs identified missing capture
fixtures/tools in the temporary source copy; after copying the repository
fixtures and `tools/export_git_history.py`, all tests passed. The Mac was nearly
out of disk space, so compilation and test artifacts were kept on a3950x.

## Live privacy subscription gap

The fresh-emulator retry waited for the host's following camera (mode0) before
launching the guest. Both entered Plaza successfully, with a fresh host C0c
reservation. Changing the host from Friends Only to Public while the guest was
already nearby did not update the guest: its Game details still said
`Fireteam is set to Friends Only` even though the host roster showed Public.

Remote compact pages were only synthesized on C0c subscription. The follow-up
fix tracks those remote page2 subscriptions, publishes sparse joinability deltas
when C02be changes the merged network state, and serializes the initial snapshot,
ordered per-subscriber revisions, and C0e unsubscription. Unchanged reports do
not trigger another public update, and self loading state remains separate.
Regression coverage changes privacy several times on an existing subscription,
checks the actual encoded privacy and contiguous revisions, then verifies that
unsubscription stops delivery.

## Native activity leave acknowledgement

The next trial confirmed live privacy updates: changing the host to Public
immediately enabled Join Fireteam in the guest's already-open Game details.
Accepting the native confirmation formed the two-player fireteam on the host,
but the guest stayed on a black loading screen. Preserving the main connection
while closing the activity socket fixed Weasel, but did not finish the leave.

Hardware June 8 frames518..522 answer C0e with S05 sensor release, S0b cleared
world references and bubble memberships, then S17 entity release. The transport
membership masks are absent from this delta; normal leave is not an immediate
transport disconnect. The revised implementation keeps the old stream alive
for that exchange, clears only the departing slot's shared bubble references,
and handles its S18 purge acknowledgement locally. Graceful cleanup preserves
the account stream when the old activity finally closes. A regression test
checks ordered leave rows, survivor isolation, unchanged transport masks, and
duplicate requests. Live verification of this revision follows below.

The leave-row experiment did not resolve the black screen. The guest closed its
old activity socket before consuming S0b/S17; the main connection stayed alive.
Read-only PINE inspection found no active activity slots on the guest. The
session-controller mode at +0x8468 was4 versus the host's6; this is a different
state machine from activity-slot +0x4e0, so mode4 alone is not proof of a stuck
activity setup step. The speculative S05/S0b/S17 implementation was removed.

A further retail comparison found main p4 account-root field23 clearing its
first two entries to (-1,0) in frame531, followed by a fresh client C02be at533.
The server's account metadata projection strips this field, and there was no
corresponding live departure publication. A new trial synthesizes those two
clears after graceful departure, with the authenticated account key and live
resource revision. This is still an experiment pending live confirmation.

Ghidra decompilation initially exhausted the Mac's remaining scratch space.
Clearing regenerable Go build cache freed about7GiB; remote builds remain on
a3950x. No captures, game files, database state, or source files were removed.

The account-field23 clear was delivered with contiguous main p4 sequence63 in
the18:18UTC trial, but did not provoke a new guest C02be or activity connection.
It was removed, including its outbound projection bypass. Neither that clear
nor the earlier leave-row experiment is established as the cause of the pause.

The guest sends C16 immediately after C0e, changing the last eight bytes of its
40-byte identity. The shared Tower handler previously ignored C16. Hardware
June9 frame508 provides a comparison: its C16 identity is reproduced exactly in
membership slot2 at frame534. The next implementation publishes this delta,
retaining account/character binding and existing authoritative state. Late old
streams cannot overwrite a replacement stream's reservation. This trial is
pending at this point; the ground-truth match alone does not prove it fixes join.

For headless analysis, several old Ghidra function definitions incorrectly
classify the PPC register-save prologue calls as nonreturning. An ignored
read-only analysis script temporarily substitutes NOPs for those calls in the
Ghidra program view and rebuilds the function body. The underlying ELF, emulator
memory and saved project are unchanged. This produces usable decompilation of
session-mode setters and membership lookup001dac78 (reserved-mask scan,
comparison of the first eight identity bytes).

Pre-join read-only PINE in the next clean trial: host session controllers are
mode6/6; the independently loaded nearby guest is mode6/4. Its activity slot0
is operational state6. Thus mode4 is compatible with a normally loaded peer
world session; the failed post-join mode4/4 is not by itself a failure diagnosis.

The18:31UTC identity-publication trial still stopped on black. A short TCP-header
capture proves the guest initiated FIN at18:31:03.7555, before the server handled
C0e at18:31:03.757. Its closing batch also contains C16 and C15 role4/nonce state.
The final activity close is therefore not a missing response to C0e. The native
party appears formed, but subsequent world admission has not restarted.

C02be decoding now exposes network.1.0 as20 account/member records: each has an
account key, platform-like16-bit value,17 UTF16 characters, and four flag bits.
Before acceptance each main reports only itself. After acceptance the host
reports both accounts, with flag11 for self and3 for the guest; the guest stops
its own reports. The next experiment publishes the leader's network participation
into the follower's selected-character resource after both its recent join-target
request and graceful departure, and only if the leader report includes that
account. It excludes the follower's transform. No persistent account/character
state is changed. The main-stream hypothesis is still awaiting live validation.

The participation-forwarding experiment also left the guest on black and was
removed. Read-only native inspection instead traced the membership group byte
at +0x248 through001dab94/001dabb8 into0033b204 and0090044c: it is a disconnect
reason, not a role. Its four-bit wire representation is biased by one. Retail
June9 frame2819 sets slot2 to reason6 (wire7); the minimized17-byte body is now
covered by a codec regression test. The more specific retail subtype name is
not present in the inspected binary.

A diagnostic PINE write of byte6 at host0x33baa5a8 (the departing guest's reason)
unblocked C0d reservation release immediately at18:47:36UTC. The host then
reserved the guest afresh, and a new guest activity joined18:47:38. It left again
one second later: the reason had not been cleared for reuse. This diagnostic
is not a successful unmodified-client trial. The server now queues reason6 on
graceful membership departure and explicitly clears it in release, reservation,
and admission. A clean restart without memory writes is testing this lifecycle.

The19:00UTC clean trial successfully formed the fireteam and reloaded the guest:
C0e19:00:23.851, host C0d19:00:24.214, new C03 admission19:00:27.356,
Plaza report19:00:36.475. Both clients rendered green teammate nameplates and
replicated controller movement; both rosters displayed two members and empty
Friends columns. No memory writes were used.

After144.77seconds of fresh activity traffic, the guest froze in the roster.
PINE still reported running, but repeated screenshots were identical and inputs
had no effect. The host remained active. Native gdb stacks showed main PPU
waiting in sys_semaphore_wait, RSX yielding in on_task, and SPUs running; this
is not enough to attribute the freeze to either server or emulator. The trial
proves formation/movement, not a three-minute stability pass. Retrying with the
host left running and a fresh guest, preserving the failed run's evidence.

The host survived the frozen guest's termination, but its next independent Tower
launch failed at19:10:13 with `tower join has no peer reservation`; no new host
C0c had preceded it. The same membership termination needs to cover abrupt
BAP departure, since BAP and native P2P lifetime are independent in both cases.
The implementation now sends reason6 for all removed slots and keeps the same
C0d release/clear lifecycle. A fresh two-client baseline tests that change.

## Final clean trial

The final build passed `go test ./...`, focused `-race` tests for Tower/fireteam/
public-peer behavior, and staticcheck v0.8.1 for `./...` on a3950x. Formatting and
`git diff --check` were clean. The final departure test exercises the graceful
entry point and old callback guard, and a separate publication test verifies
reason6 while the reservation remains held; release and reservation tests verify
an explicit reason0 on reuse.

Both clients booted afresh. The guest independently loaded into the host's
public Tower with no RPCN friendship. While its Game-list player details stayed
open, switching the host Friends Only → Public enabled Join Fireteam immediately.
After Proceed: old guest C0e19:19:02.866UTC, fresh C03 admission19:19:06.500,
Plaza report19:19:15.066. Both rosters showed two Fireteam entries and empty
Friends columns. Both clients rendered each other and observed controller-driven
movement. The guest still sent fresh activity traffic225.54seconds after joining,
with no leave/disconnect; it reopened/closed its roster and moved again. The
host remained in its original activity stream. The earlier roster freeze did
not recur; this does not establish its cause or claim an emulator fix.

Durable evidence is under `captures/rpcs3/20260916-friends-fireteams/nearby/`:
menu/privacy screenshots, both roster views, mutual visibility/movement, and
redacted protocol/controller summaries. `first-run-summary.json` distinguishes
the earlier successful formation followed by a freeze. Raw credentials and
peer descriptors remain excluded. No memory writes were used in either clean
formation trial.

During cleanup, stopping the guest produced a second host C0d at19:23:46.491UTC
for its final reservation. The host still had fresh activity traffic at19:24:07
and rendered the Tower, with no leave request. `cleanup-summary.json` records
this separately from the live formation proof; repeated MAC identities resolve
to the most recently admitted connection when summarizing release targets.

Cleanup completed: both controlled RPCS3 processes stopped, per-container config
backups restored, reciprocal RPCN friendship restored successfully, and the
isolated d1-server/RPCN containers stopped. Unrelated source/RE work was preserved.
