# Character creation and first intro admission — 2026-09-14

## Scope and setup

User requested actual game-driven character creation, persistence of race,
gender and customization, opening cinematics and entry into A Guardian Rises.
Used the existing headless Xvfb/custom RPCS3 client on a3950x; a7950x and its
other work were untouched. Server used an isolated SQLite DB with `-seed none`
and verified signed tickets from the local RPCN test service. No authentication
bypass, injected gameplay packets, gameplay memory writes or seed character.

ELF manifest:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Standard control surface: `tools/rpcs3ctl.py`, remotely through the existing
`Remote` helper. Inputs were ordinary left-stick menu navigation and Cross;
Circle skipped movies. Local scratch logs, DBs and intermediate screenshots are
under `.d1/runlogs/character-create-20260914/` and the isolated remote server
mount. Durable evidence is in
`captures/rpcs3/analysis/20260914-character-creation/`.

## Findings and repairs

1. Baseline female Awoken creation persisted Human/masculine. The parser read
   overlapping bits16/20/22. The real prefix is three presence-tagged biased
   bytes: race, gender, class (27 bits), followed by a fixed234-bit appearance.
   Class0/1/2 is Titan/Hunter/Warlock. Corrected code and old test/note claims.
2. The full appearance was retained only as an opaque request; replayed selected
   and world resources installed captured identity/customization. Now save the
   canonical234-bit block and project all present identity/appearance fields.
   Hardware May28 create frame363 and selected frame364 establish exact bit
   equality at body offsets27 and94. Preserve sparse updates and peer rows.
3. New characters were not marked for the intro adapter. Add `guardian_intro`
   to newly created progression state. Existing seed/import semantics remain.
4. Admission and cinematic/mission incidents assumed the original captured
   Titan key. Bind Guardian-only outgoing schema references and incoming
   incident checks to the selected character. Bit alignment matters, including
   the second locally created character's key.
5. On reconnect, authenticated account bootstrap sequence0x3f was followed by
   inventory0x37 because outbound observation recognized only the default
   account key. Observe the authenticated account's key too; ignore foreign
   accounts and other parent types. The backwards sequence caused Porpoise.
6. Female C06 admission differed at bits137..138, the separate two-bit
   80800540.6 metadata enum. Captured male sends1; live female sends2. Accept
   both observed values independently of ready/started, retaining other checks.
   Its precise semantic name remains unproven.
7. Starter items renamed a Warlock loadout without changing definitions.
   Select actual class-specific starter definitions and public hashes/names
   from the investment catalog. Allocate new starter IDs outside captured
   ranges. A versioned fresh-intro projection binds captured starter references
   and kinds to those DB instances; inventory and world equipment have
   opposite key/kind ordering. This does not grant the first weapon early.

## Successful live creation

Created female Awoken Titan `200000000ef38748` using the UI, with pink hair,
blue skin, cyan eyes and pale facial markings. The first earlier female Awoken
Titan remains independently stored as `200000000ef38648` with purple hair.
The second character has the new class-correct starter inventory version.

At08:48:58 UTC Finish emitted C01f5 and the server persisted the character and
sent its selected resource. The creation, DB, selected and world appearance
blocks match exactly. The opening movie started. At08:49:56 the new player
completed ready/started admission. Ghost's Cosmodrome search and resurrection
scenes played; both live retirement incidents were handled using the new key.
At08:52:32 gameplay spawn completed, followed by the outside objective sensor
at08:52:33. First-person camera mode4, visible wall objective and a real actor
were confirmed. A two-second forward input moved the actor from
`[376.9500,-958.5000,9.8483]` to `[375.1172,-956.4577,9.2387]`.

This pass ends at controllable intro entry. The older capture-backed first-gun
adapter still requires separate arbitrary-account reward/key generalization.

## Persistence reload and preview limit

Restarted the client, then the server/client, using the same isolated DB. Both
female Awoken Titans remained independently stored and returned in the roster.
The complete appearance is emitted in DB-built roster cards; the selected and
world resources also preserve it. A minimal DB equipment preview vector alone
did not make the selector render a character, so that experimental serializer
was removed. The normal selector still lacks complete visual-summary state.

A bounded diagnostic build substituted a captured Titan card's visual summary
while replacing its character key, identity and complete appearance from each
DB character. This rendered the independently saved purple and pink hair/styles
after a cold restart. It retained the capture's level/gear solely for this
comparison; it is NOT a production roster implementation and was removed. The
comparison establishes usable persisted appearance, not a completed DB-driven
3D preview. It also does not establish which individual visual-summary field
is missing. This remains a known selector/inventory preview limitation. The
remote build also exhibits pre-existing color artifacts outside this task.

Validation includes all18 identity combinations, malformed creation requests,
hardware appearance round trip, SQLite close/reopen, sparse/foreign-resource
preservation, second-character admission/incident keys, authenticated resource
sequence monotonicity and starter inventory/world kind projection for all three
classes. Full `go test ./...` and focused BAP/DB race tests passed before the
final small world-kind projection correction; final checks are recorded below.

Final checks: `go test ./...` passed; targeted race tests covering appearance,
creation, starter inventory/world projection and Guardian account binding passed.
The preceding complete BAP+DB race suite also passed. Final Linux server binary
built successfully. Stopped the test RPCS3 process, isolated server container and
local RPCN container started for this task; existing client containers and the
original stopped server/database were preserved. No preview probe remains in
the committed code or active services.
