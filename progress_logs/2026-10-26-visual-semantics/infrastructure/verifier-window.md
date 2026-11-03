# Tower verifier observation boundary

The environment trial's route-window failure was a missing prefix context,
before any epoch assertion: its first C20 had selector 0/source slot 3, while
the filtered verifier had neither current selector nor current slot. The same
admission's complete 33-event history passed the original predicate.

`tools/verify_bubble_roundtrip.py` now retains pre-window events separately,
replays only the same S04 admission's context through the unchanged entity
source/mask/selector/epoch rules, and counts only observed claims and purges.
Both destination and return crossings must occur after `--since`; the initial
Plaza reference is explicitly reported as context. A fresh/foreign admission
cannot reuse old selector state or supply later dwell traffic. Context after a
leave cannot seed a new successful exchange.

The fixed tool was replayed against the exact closed environment v3 trace,
SHA256 `604a0cc91f89679b98b6b55279e226d61ad1b5717cf833515e216fdfdc40392d`,
with `--since 1793066625.3998773 --dwell 60 --via 16`. Original tool:
`fresh_epochs=false`, other checks pass. Fixed tool: all eight checks pass,
with eight prefix events, 25 observed events, three new claims and three new
purges. The two observed crossings remain inside the requested window. The
trace hash is unchanged before/after the replay.

See [verifier-window-receipt.json](verifier-window-receipt.json). Full baseline
and fixed outputs are on the NAS under `infrastructure/verifier-window/`.
Original failed route outputs and the environment diagnostic were preserved.
This is an offline verification correction, not additional gameplay or causal
field evidence, and no serving binary/profile/client was changed.

Focused tests cover the hardware pre-window anchor, previous-only route,
foreign admission context, later-admission dwell leakage, non-counting of old
claims/purges, and retained selector/mask/epoch/departure failures.
