# 2026-07-31 Investment Unlock-Flag Debug API

Added a first-class v2 registry and character-state surface for the active
selected-character unlock table `0x80a5f249` from
`ps3_investment_globals_012f_4`.

## Registry Generation

`tools/generate_investment_unlock_flags.py` read the exact extracted row with
SHA-256
`c94b217f8b694a821863a0bfb18df2889437d2621bc225627d92c6470eb32a95`.
It verified the `1628` count at `0x51c0`, parsed eight-byte records from
`0x51d0`, required the reserved halfword to be zero, and generated a normalized
six-byte-per-row registry. The normalized registry SHA-256 is
`7f672a28e8acad17d3950a521ede3dca57f27e71827b494ec53a848e6888b47c`.

The source row supplies source slot/record index, public hash, and runtime ID;
it does not supply names. The registry has separate RE annotations for the
live-proven Venus/Reef source slot `62`, live-proven Mars source slot `70`, and
the statically joined but independently insufficient Dreadnaught requirement
at source slot `879`.

## API

Implemented:

- `GET /debug/unlock_flags` for the full registry, package provenance, exact ID
  filters, and text search;
- `GET /debug/character_unlock_flags` for effective projected values and
  explicit per-character overrides;
- `POST /debug/character_unlock_flags` to set raw values `0..7`, use boolean
  shorthand (`true -> 7`, `false -> 3`), dry-run, or clear an override.

POST accepts source slot, public hash, runtime ID, or a consistent combination
of those selectors. State is stored at `progression_json.unlock_flags` with
canonical decimal source-slot keys.

## Wire Projection

The character inventory projector loads the persistent map and applies it as
the final mutation layer. It recognizes the 20,416-byte body with source slot
zero at bit `0x1c0d1` and the 20,338-byte body with source slot zero at bit
`0x1be61`. Effective GET state is read back through the same decoder. The API
does not send a live incremental BAP update; changes reach the client on the
next full selected-character inventory projection.

Tests cover registry identity joins, progression serialization validation,
long- and short-layout projection, byte-exact mutation boundaries, registry
listing, selector validation, and the set/get/clear persistence cycle.

## 2026-07-31 Addendum: Raw Integer API Contract

The POST contract was tightened after the initial implementation: `value` is
now required for `action:"set"` and must be an integer in `0..7`. The earlier
`enabled` Boolean shorthand and its `true -> 7` / `false -> 3` coercion were
removed so callers can control all three serialized bits directly. GET and
POST responses describe this as a raw three-bit status and return the exact
effective/override integer values.

This matches the current client RE boundary. Selected-character mapping case
`3` copies the whole schema-decoded source status byte into the merged runtime
slot without masking. A later Boolean consumer compares that decoded status to
enum value `2`, but the general packed-wire-to-decoded-enum mapping is not yet
fully reconstructed; that later comparison does not justify collapsing the
debug API to a Boolean.
