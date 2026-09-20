# 2026-09-20: ready-entry Lair hangar candidate

The parent authorized this bounded experiment before live V enters the mission.
No emulator or server operations were performed by the implementation agent.

`3c3ec728:4:26`, authored `phase05.o_cosmo_strike01_hangar_door01`, is map21
local with authority808007d9/sense80800387. Its shared80aad73d/80ccb1dc prefab
and transform are documented in
[the authored-navigation receipt](devils-lair-20260918-evidence/u-lair-navigation.json).
The current first-entry initializer supplies only a constructor reset; no
complete native Lair capture establishes an opening command or timing.

The new helper checks exact name/key/local/schema binding, then generates the
**identical414-bit authority** to native Warmind58520 door0: generation1/enabled,
null source, one8080279a argument `[0,0,1,0,0,0,1,0,1]`, sensed state absent.
The ordinary guard effect clears only the reset bit. This is an explicitly
analogous opening candidate, not recovered generic field semantics or live proof.

Timing is reconstructed: the existing gameplay-ready Lair arrival starts the
guard phase and sends door26 with that guard effect. It does not activate during
scene preload, wait for guard kills, or add trigger49/50 handlers. Those trigger
configs link authored proximity volumes but do not encode a door action; the
walkthrough's “opens on approach” does not prove autonomous client behavior.

Lair checkpoint restart is already a reconstructed guard-entry reset. Its
baseline replaces exactly door26's constructor with the same generated authority
(reset=true), then the normal fresh-player/new-epoch guard effect repeats the
same operation value. Roster count stays unchanged; other initial constructors,
player supplementation, holder/guard policy and completion gates are untouched.
Boss activation does not resend or close the door. Repeated guard commands are
byte-identical and do not increment the channel operation value on retries.

Tests compare exact native Warmind58520 authority, runtime/reset single-bit
difference, independent output buffers, schema/name/key rejection, checkpoint
consistency, eight-record guard/two-record boss scope, and unchanged initial
constructor/trigger49/50 state. Parent performs focused/full tests on its remote
build host; no local build attempted under the disk constraint.
Native source and unchanged EBOOT provenance remain those in
`notes/mission-player-interaction-state.md` and
`progress_logs/2026-09-20-devils-lair-blast-door-candidate.md`.

Parent review: native Warmind58520 uses reset=true even for the opening update.
Guard activation now preserves that bit, matching the complete native414-bit
record just like checkpoint initialization; all other guard records retain their
existing reset=false behavior. Clearing it had no door-specific evidence.
