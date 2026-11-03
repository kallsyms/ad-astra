# Tower boundary observation — 2026-10-26

The owned Tower v3 trial used the existing qualified Hangar boundary route,
guarded floor relocations and ordinary forward input across both triggers.
Current changed 24 → 16 → 24. The same gameplay session remained connected,
and both legs retained more than 60 seconds of admitted traffic after loading.
This is an ordinary transition observation, not a single-field intervention.

The native scene visibly contains Roni 55-30 / Vanguard Quartermaster in the
Hangar, then Master Rahool / Cryptarch on return. Manual review of both original
dwell screenshots confirms the rendered NPCs and labels; the second label is
readable despite the crop OCR miss. The original screenshots show intermittent
render artifacts, so they do not support fine lighting comparisons.

`tower-client-refresh-observations.json` decodes the actual C08 envelope using
the production 21-byte header. C11 body bytes are eight bytes: big-endian u32
membership revision followed by the biased s32 loaded resource-map index.

| Actual scene report | Membership revision | Loaded map index |
| --- | ---: | ---: |
| Before initial readiness | 0 | 3 |
| Current24, initial settled load | 4 | 3 |
| Current16, Hangar load | 7 | 2 |
| Current24, return load | 12 | 3 |

The loaded map index differs from Current's ordinal/index, as the native source
consumer predicts. Revision remains a separate feedback domain. No claim is
made about a fixed increment, an independently visible revision quantity, the
unloaded -1 value, or other maps.

The original route summary reports `fresh_epochs=false`, because the old
windowed verifier clipped the preceding selector/admission state. Its evidence
is preserved. Infrastructure's corrected verifier replays eight context events
from the same admission before counting the 25 in-window events. All eight
checks pass, with three newly observed claims and three purges; it neither
changes the native trace nor supplies field-level causal acceptance.

Immutable source trace:
`epyc2:/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/environment-live-v3/server/traces/decrypted_bap.jsonl`,
1,386,088 bytes, SHA256
`604a0cc91f89679b98b6b55279e226d61ad1b5717cf833515e216fdfdc40392d`.
Route window: `--since 1793066625.3998773 --dwell 60 --via 16`.
Fixed replay receipt:
`epyc2:/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/verifier-window/receipt.json`.
Original summary, failure, full-admission diagnostic, floor/write journals and
screenshots remain under the corresponding `tower-boundary` evidence directory.
