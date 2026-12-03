# 2026-12-01 native ownership refresh accepted

The corrected server's ordinary purchased-offers refresh cleared the native
King of the Mountain expansion gate. This trial copied the same level-40,
Light-0 Hunter used in the
[SDK-positive / Director-negative trial](roi-appcontent-provider.md). The
separate copied provider and opt-in profile represented its two audited active
local grants, `DESTINYRISEIRON1` and `DESTINYTAKENKING`. These are disclosed
private emulation fixtures, not recovered retail Store licenses. Character
rank, equipment and progression were unchanged for this ownership comparison.

The emulator observer was unchanged, SHA-256
`c5b1a43c8189f451c68cd357b72359604854577c31ef5953cda4f5837cea6af5`.
The provider gained the
[read-only OAuth-bound entitlement lookup](roi-provider-oauth-entitlements.md).
The game server gained source-qualified purchased-offer verification and
account resource publication. It intersects reported public identifiers with
the authenticated provider subject's grants; the client report alone does not
authorize ownership. See [native offer source mapping](roi-native-offer-projection.json).

## Actual native evidence

AppContent returned both public labels with status **0 / NoExtraData**. The
unchanged client recorded **E010002E** and **E010000C** before and after sign-in.
The ordinary C0015 report then persisted exactly those two independently
authorized keys in the copied game database. The
[actual trace receipt](roi-campaign-live-offer-receipt.json) decodes the ensuing
account field 14: native slots **219, 220, 249, 254** all have raw wire value
**3**, which the source's bias 1 decodes to owned value **2**. This includes
King's separate investment flag **6029**.

Ordering in the actual trace is C0015 frame **14**, account resource S007B
frame **15**, then S0016 acknowledgment frame **16**. The old server sent only
the acknowledgment. No game cache, ownership check, return value or mission
sensor was edited.

The [native King tooltip](roi-appcontent-prerequisites-king.png) changed from
**Requires Rise of Iron / More Info** to **Requires Better Gear / Select**.
Ordinary Cross stayed on that tooltip because the retained Hunter still had
Light 0. No King activity was admitted in this exact ownership comparison.
The final native state was **setup:orbit**. Its client and game server were
stopped and retained before preparing a separate equipment fixture.

[Decoded result](roi-appcontent-prerequisites.json),
[public-only SDK/phase log](roi-appcontent-prerequisites.txt) and
[build/profile/image provenance](roi-appcontent-prerequisites-provenance.json)
preserve the concrete boundary. Bulk originals remain private on the lab.

## Build startup correction

The first corrected-server build rejected the retained database's existing
version 25 migration before sign-in. The worker corrected the migration ordering
and added an upgrade regression; the successful server has SHA-256
`06ecaa93e530da14742f8359ba93ef81ffc6187171287f4e76a884376f314a18`.
The copied database then contained preserved version 25 `login-client-build`
followed by appended version 26 `native-platform-offers`. The failed startup
did not exercise ownership behavior.

A subsequent fresh client launch initially saw a stale Wayland socket left by
the stopped failed attempt. Removing only that owned runtime socket allowed
normal launch; profile/account/progression state was retained.

## Separate gameplay fixture

The coordinator subsequently authorized ordinary item grants/equips on a
separate `roi-king-gameplay` copy. All ten legendary items are
[source-qualified for native 1.33](roi-hunter-gear-fixture-source.json), with
native creation parameters level 50, required level 40, quality 0 computing
300 Attack/Defense. The normal Store equip path derived character Light 300;
Light was not written directly. Mission, quest, progression, activity and
platform-offer tables were unchanged by fixture preparation.

The resulting native [King tooltip](roi-king-gameplay-eligible.png) shows
**Normal**, recommended Light 280, with no red requirement. Ordinary Cross
selected the activity and exposed the real green
[Launch button](roi-king-gameplay-launch.png). Cross accepted Launch and began
the normal countdown, followed by the actual Saladin/Iron Temple opening video.
World admission and campaign completion are separate live validation boundaries;
neither is established by those UI/media results alone.
