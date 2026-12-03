# 2026-12-02 — Renewing owned Orbit pages after inactivity

The solo 56578 Titan appeared at level 0 and Light 0 after Foundry's native
`error.inactivity_timed_out` return. Persistence retained that Titan at 40/400
and its actual first quarter. The same Orbit symptom appeared in two Wretched
Eye returns with the equipped Hunter at 40/300. One photographed strike Launch
attempt produced neither a fresh Director subtype 4 request nor an activity
handoff. A restarted client selected the same Hunter and displayed 40/300
again. The runtime account keys and raw authenticated traces are private.

## What the main connection did

The nine-byte outer `0x0e` and `0x0c` bodies use a one-byte parent kind and
the same eight-byte owned account key. These main connection requests are
separate from the selected-account activity leave inside outer `0x08`.

| Trial | Released P2/P0 | Requested P0/P2 again | Complete pages after their `0x0d` |
| --- | --- | --- | --- |
| Foundry Titan idle, main 000 | 4248 / 4267 | 4269 / 4271 | None |
| Wretched Eye first idle, main 000 | 1424 / 1446 | 1448 / 1450 | None |
| Wretched Eye repeat idle, main 003 | 3590 / 3612 | 3614 / 3616 | None |
| Wretched Eye fresh reselect, main 006 | — | 3709 / 3711 | P2 3713 / P0 3714 |
| Foundry Titan before initial launch, main 000 | — | 43 / 45 | P2 47 / P0 48 |

Idle returns received their normal `0x0f` and `0x0d` statuses. The subsequent
participation publications used sparse `0444d2d9` and `003bc6e5` rows. Those
do not send the full selected character page or its account link. The earlier
Foundry Hunter asset trial had a saved ordinary Ghost return on the same build.
Its main stream used the same `00cd`, `0068` and participation continuation
but sent no P0/P2 unsubscribe or re-subscribe after the return. It therefore
did not exercise this renewal path. The absent re-subscription snapshots are
the established server-side omission. The launch UI in the failed strike
remained before the next native Director selection or service handoff.

Complete main stream SHA-256 identities for the audited snapshots:

- Titan idle `fa6bfbcea353ea1cb1875ddfc1e5cfb32c4ecd3530e825ae8db6555f0c8d2e16`
- Hunter Ghost return `da1fce3c259072eb2d8c3295d8ac0b5c802fd6e0f056308a19e98c07eeb4c866`
- Wretched Eye first idle `c717121b5057ed6a890fd442bc90b2b5b6d2550cb536e7520122986ef8996194`
- Wretched Eye repeat idle `3ff761b5c154d57116309b25ed1cafacfd06996eb8eb9bcfe972e164113948d3`
- Wretched Eye fresh reselect `e4bb87eafefd983b3333ffce4018addf44f7634ad9095cf8d4c48dcaa7f90a8f`

## Ordinary server path

Standalone Orbis now remembers each released own page for the currently
selected character. The matching re-subscribe receives the normal `0x0d`
followed by one full `0x7b` for that page. This reuses the original bootstrap
page projection to restore account linkage, the selected character's native
world build and card data. The card's activity index follows the live admitted
primary and becomes `−1` on its departure even when the Director selection
persists. The server retains the self page's sequence through release and
consumes the renewal after a whole write. Duplicate subscriptions after that
write receive the normal status. The existing initial bootstrap, PS3 and
shared Tower peer-cache behavior remain in place. Shared Tower previously
needed a comparable renewal when leaving a fireteam. [Shared Tower evidence](../../notes/friends-and-fireteams.md#live-join-target-implementation-september-16-continuation)

The regression drives the actual encrypted request handler and outbound writer.
It checks the observed order, status before page, both complete native parent
links and rows, card 40/300, Orbit index, sequence continuity, duplicates,
wrong account, deselection, partial-write retry and the PS3 control. Native
card, Director and subsequent world admission after this fix remain pending.
[Handler](../../v2/internal/bap/orbis_owned_page_renewal.go) · [Regression](../../v2/internal/bap/orbis_owned_page_renewal_test.go)

The focused resource, peer-cache and character-change cohort passed on epyc2.
The renewal, resource and character-change subset passed three runs with both
the race detector and lock-order checks. Pinned staticcheck `v0.8.1` passed
the BAP package. The initial test exposed sequence reset when durable counters
were unavailable, and the standalone self-release path now preserves the
in-memory counter as well.
