# Database character roster

V2 generated response `0x00ce` is synthesized from the database on every
request, including Guardian intro, empty accounts, post-create refreshes,
Warlock selection and destination-specific flows. Captured roster fixtures
remain protocol test references; production roster dispatch does not load them.

The response is `status:u16`, `token:u16`, discriminator `3:5bits`, embedded
resource byte length `u16`, then that many unaligned resource bytes and three
zero padding bits. The hardware two-character response is 4177 bytes with a
4170-byte resource; the older 2149-byte response holds a 2142-byte resource.

The later type-4 account snapshot also projects membership into the selector.
Its `b5df2907` child wraps `808018c7`; field 1 repeats the same counted key
vector. Every outgoing account resource update now rewrites that vector from
the DB, preserving its unrelated tail. Replacing only `0x00ce` lets this later
snapshot restore captured membership and hide newly created characters.

The resource has one type-3 account parent, flag 1:

- `a2ac2c74`, schema `80801951`: account key, explicit four-bit character count,
  up to ten character keys, then two fixed account-counter arrays. An empty
  account has zero keys and no character children, not a captured create card.
- `7d473c17`, schema `80801954`: one card per stored character. The row/header
  keys agree. Nested `808017fc` encodes race, gender, class as biased bytes.
  Class codes here are Titan 0, Hunter 1, Warlock 2; these differ from the create
  request's class codes. Nested `80801855` contains level/progression fields and a cached stat array.
  Field 12 (`80804703`, sixteen `808017e3` pairs) holds stat IDs 0 and 2 used
  by the card and summary light counters; both are generated from DB light.
  The `80801954.0` field is the character key, not the race enum.

`BuildCharacterRoster` filters characters by the selected account, rejects
invalid/duplicate keys, and generates resource lengths and child counts.
The current server uses its first stored account, matching existing session
selection; this is not a new multi-account authentication implementation.
Missing/failed database access is an error, never a replay fallback. The
legacy `roster-level-override` diagnostic now affects only selected-character
snapshot projection; selector card levels remain database values.

Appearance and equipment preview substructures are omitted pending their
DB serializers. The current seeds store only appearance provenance, and most
starter armor remains in selected-character inventory fixtures, not DB items.
Consequently the synthesized selector can show cards without a 3D character
preview. This is an explicit remaining limitation; captured cosmetic/loadout
blocks must not be restored as an implicit roster source. Selected-character
inventory and `0x00cd` summaries still have separate capture-backed paths.

Implementation: `v2/internal/bap/roster.go`. Tests cover the hardware envelope,
malformed lengths/padding, zero-to-three members, account filtering, class/race/
gender, levels, intro and post-create requests, and database failure.
Run evidence: `progress_logs/2026-09-11-roster-from-db.md`.


Static decoding correction: `808045c4` and `8080599a` are fixed arrays of 16
and 32 s16 values, with one presence bit per element. Supporting those wrappers
lets the original 2004-byte Titan roster card decode through bit 16027, leaving
five padding bits. Treating each as a single scalar mislocated the cached stats.


Live verification: an isolated three-character DB displayed Hunter17/light42,
Titan1/light0 and Warlock40/light300, with the correct race/gender values.
A separate empty DB entered Choose Your Class and remained empty. Screenshots
and generated responses are under `captures/rpcs3/analysis/20260911-db-roster/`.
