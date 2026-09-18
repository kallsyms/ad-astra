# Restoration and Warmind combat XP, 2026-09-17

The complete per-kill audit is committed separately in
`progress_logs/mission-completion-20260917-evidence/retail-combat.json` with
an extraction script and interpretation in `combat-xp.md`.

Added mission-scoped combat XP policies and the shared input dispatch override.
Restoration's22 kills reconcile850XP; Warmind's63 reconcile1685XP. Unknown
activities, ambiguous recognized tags, malformed reports and deaths receive0.
The captured boss1411 requires companion198/2954 and awards250 only in
Restoration. Warmind1899 requires2226 and awards55 once, not two grants.
The introductory and Dark Within policy functions remain intact.

The script engine's absolute integer XP ceiling changes200->250. Every mission
must still explicitly declare its own capability limit; existing declarations
are unchanged by this shared patch. Definition tests prove a200/55 capability
cannot emit250, while explicit250 accepts it and rejects251 atomically. The
investment adapter independently caps Restoration250, Warmind55, and the two
existing missions200, with only the named `combat` command accepted.

The mission agents own Restoration's250 declaration and Warmind's55 declaration
and script emission. No mission script or definition owned by another agent
was edited. Parent owns integration; no live server or emulator was used.

Validation: `go test ./v2/internal/bap ./v2/internal/game` passes, including all85
native kill reports checked against individually decoded XP receipt deltas,
malformed/ambiguous input guards, script authority and adapter bounds.
