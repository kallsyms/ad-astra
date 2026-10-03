# Destination retirement and solo checkpoint delivery — October 2, 2026

This bounded slice addresses one-shot delivery loss after capture removal. It
uses the existing shared cinematic/story and checkpoint publication owners. No
runtime capture reads, new transport queue, client patch, fitted wait, mission
policy change or native runtime trial was introduced.

## Destination cinematic retirement

The old Moon/Mars incident observer changed retained movie authority, playable
load and globals before a direct write. Failure could consume the only Retired
incident. It also regenerated a full startup snapshot for that narrow change.

The observer now retains revisioned typed intent. Shared cinematic preparation
builds a sparse movie stage followed by the playable globals/membership in one
frozen batch. The exact-admission whole-write receipt commits authority and the
playable request. Newer movie observations survive older receipts. Replacement
uses the existing story baseline/demand recovery and clears the old manager's
incident serial.

Review caught two ordering hazards before acceptance: an unlocked handler core
access, and whole-struct receipt assignment overwriting newer membership or
Current. The handler now derives load eligibility from the owned observation,
validates the service token before attaching demand, and commits only owned goal
and placement fields. Reserving the outgoing revision retains an early C24.
Tests cover direct skip/write failure, retry without another incident, canceled
Ended followed by newer Retired, C15/C24 during the writer, and replacement.

## Devils' Lair checkpoint countdown and clear

The old countdown serialized twice and copied header bytes/bits from the first
body to the second. Its failed send canceled the checkpoint. Ordinary respawn
canceled checkpoint state before sending the idle timer, also losing the script
continuation when that send failed.

Countdown/clear now use the existing checkpoint pending batch and receipt.
`HardWipeState` binds its running sample at final header reservation in the shared
stage builder. The configured solo countdown remains four seconds. No timer or
reload starts from a failed countdown write.

Respawn retains the exact owned `player.respawned` event through idle-write,
dispatch and outbox-drain failure. The existing activity event deduplication
prevents repeated commits. New respawn intent suppresses a late countdown's
reload timer. A prepared reload keeps its original ready/new-epoch gate.

Review found the real story handler's strike-control prepass could retry and
fail the old countdown before reaching the respawn observer. The prepass now
validates checkpoint scope, then leaves incidents to existing mission ownership
and classification. A regression feeds an independently captured respawn class
with the admitted owner through `handleGeneratedStory`, fails countdown delivery
twice, and uses ordinary traffic to finish countdown, idle and exactly one script
respawn. Additional tests use actual writer cancellation/late success and stale
admission; the existing native checkpoint lifecycle tests remain intact.

## Validation history and limits

The first full BAP check exposed two test-harness regressions: publisher
attachment was added too broadly to a shared startup helper, altering unrelated
direct-feedback and membership-only tests. Attachment is now explicit in only
the destination publication cases. Production behavior was not weakened for
those tests. Focused tests passed after that correction.

No new Ghidra investigation was needed: both layouts and the running timer's
outer-header-minus-one sample were already typed and evidenced. This slice
changes delivery ownership, not the interpretation of unknown fields. Native
Moon/Mars startup/skip and solo Lair checkpoint acceptance remain part of the
root's subsequent bounded gameplay matrix; Guardian/City need no repeat for
these destination-specific changes.

### Final checked source

The source snapshot contains 1,279 files and has manifest SHA256
`3d5aacc1c01d2748720314a0a274fc4583db1264e3ca6f127acbda535260bf1c`.
The snapshot helper verified every uploaded file on a3950x; an independent local
rehash found zero mismatches. Source/manifest are in the existing ignored check
workspace under the label `retirement-delivery-20261002`; no runtime was started.

Local checks (Go 1.26.4, darwin/arm64):

- `go test ./v2/internal/bap -run 'Test(Destination|StartupFeedback|StoryPrivateLoading|DevilsCheckpoint|Checkpoint)' -count=1`: passed, 1.466 seconds.
- `go test ./v2/internal/bap -count=1`: passed, 14.018 seconds.
- `go test -race ./v2/internal/bap -run 'Test(Destination|StartupFeedback|StoryPrivateLoading|DevilsCheckpoint|Checkpoint|GuardianObserved|City.*Publication)' -count=1`: passed, 15.207 seconds.
- Formatting for edited Go files and `git diff --check`: clean.

Compact check-log SHA256 values, for matching the ignored working evidence:

- Focused: `5415ead036d6578a278c1e3665ecf4bdb6ce7497e6548032b7578165fa629bcb`.
- Full BAP: `219b3c323ffe4ec77c98dcd0a88b0d2357133cf620d2a07b72bfb738d933f29b`.
- Race: `0e3cd1f4e16647e86447b29a81d62d1762257fe8e6f34022ed2dade3ca919257`.

These are behavioral delivery checks. They do not claim complete protocol or
native-gameplay parity, and no commit or push was made by this delegate.
