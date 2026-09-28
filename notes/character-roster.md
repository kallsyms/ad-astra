# Database character roster

## September 15 state ownership update

The September 15 audit additionally projects DB Light into cached stat ID 0,
DB/package-ranked fractional level, and stored Grimoire. Stat ID 2 is not proven
to mean Light and is no longer assigned Light. Fixture key replacement precedes
DB roster synthesis so selecting a newly created character cannot alias its
sibling's membership key. Change Character now sends native P0/P2/P4 cache
invalidation while retaining DB ownership. See [state audit](server-state-audit.md).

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
  Class codes are Titan 0, Hunter 1, Warlock 2, also used by creation. Nested `80801855` contains level/progression fields and a cached stat array.
  Field 12 (`80804703`, sixteen `808017e3` pairs) holds stat IDs 0 and 2 used
  by the card and summary light counters; both are generated from DB light.
  The `80801954.0` field is the character key, not the race enum.

`BuildCharacterRoster` filters characters by the selected account, rejects
invalid/duplicate keys, and generates resource lengths and child counts.
The server uses the authenticated session's account-scoped store.
Missing/failed database access is an error, never a replay fallback. The
legacy `roster-level-override` diagnostic is retired: nonzero values are
rejected. Change the owned character level in storage for a level experiment.

Creation saves the exact fixed 234-bit `8080181a` appearance in
`appearance_json.schema_8080181a_hex` (30 bytes, six zero padding bits), retaining
`payload_hex` as provenance. The serializer also reads older raw-create profiles.
The fields are `16,8,8,8,16,16,16,48,48,16,32,2` bits; the two 48-bit arrays
contain three s16 asset/palette selectors each, not established RGB triples.
Race/gender/class are separate, presence-tagged biased bytes in `808017fc`.
Hardware create frame363 and selected resource frame364 of `20260528-235221`
carry identical appearance bits at body offsets27 and94 respectively.

Roster cards emit stored appearance. Outgoing selected/gameplay resource
snapshots replace present identity and appearance fields from the selected
character after account-key projection. Sparse updates and other players' rows
are preserved. Seeds/imports without PS3 customization cannot supply a face to
the roster. The complete appearance survives DB and wire round trips. `0x00cd`
still has a separate capture-backed serializer.

### Selector equipment and preview initialization

`80801855.6` now contains twenty generated `8080183c` equipment records, using
only this character's equipped DB items. Each record carries the instance key,
raw item kind, weapon sandbox pattern index, gear art arrangement index, and
initial `80801069` metadata (`811c9dc5`, decoded zero). The two visual indices
come from the manifest's `equippingBlock`, joined to the active PS3 kind table;
class-specific arrangements take precedence over the generic arrangement.
They are not item kinds or public hashes. Full semantics of `80801069` remain
unresolved; its initial values are grounded in the hardware roster.

The slot mapping is subclass0, helmet1, gauntlets2, chest3, legs4, class item5,
primary6, special7, heavy8, ship9, Sparrow10, Ghost11, emblem12, shader13,
emote14, horn15. Unknown slots stay empty. A genuinely empty weapon has key0
and all three kind/pattern/model indices -1. Empty ship/Sparrow slots retain
key0 with default visual definitions `8dbd`/`8dc9`, exactly as the newly
created Warlock in frame389 of `20260528-235221`; these do not grant items.

The roster initializes `80801855.9` to sixteen present -1 values. The later
September15 gameplay investigation identifies these as passive sandbox-perk
indices (Khvostov talent property declares417, matching the world grant).
Gameplay projection now resolves the active stored talent selections.
Omitting it is not equivalent to supplying an empty vector. Cold-launch
ablations rendered with equipment plus field9 and failed with equipment alone.
Equipment keys/kinds/model IDs alone also failed; including the nested initial
metadata produced a model. The September 15 audit adds resolved material palettes from manifest default
and locked dyes, equipped shader colors and current instance overrides. These
are joined to the active palette/channel catalogs; unmapped later-content
palettes cannot be invented.

A separate limitation remains before the first gun: the complete native,
unarmed Exo Titan card from hardware `20260528-235221` frame256 also displays
no model. This points to client behavior rather than just missing fields in
our generated card; no client fix or fake starter weapon is installed.
Hover tests require time for assets to load and are not a substitute for a
cold launch. One old test character also has cross-class equipped armor, so it is not a
valid control for the normal loadout path. The server does not silently
replace such equipment.

Creation's old common-item assignments were shifted: `833d` is an emblem,
`8d70` a shader, `9176` an emote, and `975d` the intro quest. New characters
receive those items in their actual buckets, with the class's starter emblem.
A transactional startup repair corrects only these exact legacy pairs on
`created_by=bap-0x01f5`, starter-version1 profiles, preserving item keys,
ownership, and later valid equipment. It is tested on SQLite and PostgreSQL.

A cold launch with the valid armed Titan renders its saved appearance and DB
loadout using only the generated roster. The 783-byte live response and
screenshot are in `captures/rpcs3/analysis/20260914-character-preview/`.
Experiment details: `progress_logs/2026-09-14-character-preview.md`.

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

Fresh creation and intro-entry evidence: `progress_logs/2026-09-14-character-creation.md`.
