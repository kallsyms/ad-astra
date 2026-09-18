# 2026-09-18 Warmind private defense cleanup guard

Warmind's three private defense phases now suspend wave advancement after an
owned player death. This is conservative cleanup protection, based on the
Restoration T/U live failures and native Warmind public-area cleanup evidence;
it is not a recovered retail checkpoint policy. No running N2 process or
profile was changed.

Only `defend_wave_1`, `defend_wave_2`, and `defend_wave_3` participate. Death
records the current wave's already-proven clears and invalidates unfinished
active witnesses. While interrupted, admitted squad reports continue updating
sequence watermarks and latest numeric state, but neither active4 nor clear2
can earn completion. Only the adapter's owned primary `player.respawned` event
resumes observation. Respawn itself emits no encounter/objective command.

A group proven active4→clear2 before death retains that earned witness if its
latest observation remains clear. Other groups require a newer active4 then
clear2 after respawn. A fresh active4 while alive reopens an earned group and
invalidates its retained completion; a late active4 while dead does neither.
Repeated deaths preserve only the already-earned evidence. Existing persisted
squads that have a clear boolean but no numeric state are handled at interruption
by retaining that known clear state, without inferring an unfinished witness.

Scope is deliberately limited. Pipe-room/guard encounters, Ghost interactions,
array destruction, NPC spawning, rewards and checkpoint placement are unchanged.
If retail requires recreating NPCs after a private death, this guard does not
perform that recreation and cannot guarantee forward recovery. Full Warmind
private-death recovery remains unproved. Existing Go ownership/primary-role
admission and strict full-batch decoding remain the input boundary.

`warmind_respawn_test.go` exercises all three waves with no earned clears,
retained partial clears, and reopened earned groups. Nine SQLite scenarios
failed before the fix because cleanup advanced the wave, then passed afterward.
They cover late active reports while dead, newer nonaction-state watermarks,
stale clears/actives, repeated deaths, duplicate death/respawn events, an old
respawn after a later death, VM reopening, and failed outbox delivery followed
by same-command retry and durable acknowledgment. Existing no-death mission
flow remains covered by the full game package.

Evidence constraints:
- [Warmind public deaths/cleanup](2026-09-18-warmind-public-death-cleanup.md)
  occurred before private admission; they do not establish a private checkpoint.
- [Combat serial audit](2026-09-18-combat-serial-stream-scope.md) found no mirrored
  owned combat serials across captured streams; event-ID scope is unchanged.
- Root's `1eee0d0` retains proven Restoration clears across respawn and supplies
  the tested conservative model adapted here.
