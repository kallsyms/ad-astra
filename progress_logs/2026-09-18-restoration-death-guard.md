# Restoration death cleanup guard — 2026-09-18

Live T killed one Shank, then died. Its late `dock_5` active4 sequence59
arrived after the owned death; both ambient groups subsequently reported
clear2. The old script advanced to Archon although combat was not won.
Clearing only the previous active witnesses at death would not fix this
ordering. See `restoration-20260917-evidence/live-t-first-kill-death.json`.

The script now persists an interruption flag for Dock/Archon deaths, retains
monotonic sequence observations while suspended, and requires an owned primary
respawn followed by new active/clear witnesses. It neither awards progress for
respawning nor restarts NPCs. Ordinary Square respawn in T was incident
469/2952/174 with76payload bytes (frame3547); its initial spawn used
469/2841/1623 instead. Two matching native Warmind respawns are56885/57627 in
`captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`, after deaths
56828/57576. Those native inputs are permanent classifier fixtures. Owner
validation uses the existing64-bit character key at payload bit35, after the
same discriminator2 as combat reports.

Tests cover exact native class, malformed/duplicate tags, initial spawn/death
exclusion, non-primary/foreign-owner rejection, repeated delivery, durable
interruption, late active reports during cleanup, stale post-respawn activity,
and successful advancement only after new witnesses. Death/kill/primary stats
survive the interruption. Focused BAP/game tests pass. This is prevention of
false encounter completion, not a demonstrated checkpoint recovery system.

The separate conditional integer-level patch retains actual level-up fields
while omitting the unsupported same-level integer refresh. T's death does not
prove that refresh reset vitality; Warmind N2 retained assistance after its
first kill even with the old publication behavior. Fresh Restoration U will
sample the current vitality component immediately before/after its first kill.

## Partial encounter recovery correction

U exposed a gap in the first guard: supports archon8 andarchon6 genuinely
cleared at event revisions778/782 after owned kills. Death783 then erased their
active witnesses. Later respawn retained their actual deaths (both groups
remainedstate2), so they could never provide anotheractive4. See the durable
`restoration-20260917-evidence/live-u-recovery-negative.json`. U was stopped at
11kills/5deaths without a completion award; it is not a successful full run.

The script now saves only already-proven clear witnesses before interruption.
Unfinished groups still lose their witness. Late active reports while dead do
not count as new activity or erase earned clears. Respawn restores the saved
witnesses; a latestclear2 is still required by the normal gate. A genuine live
active4 reopens a completed group, so another death cannot credit that new
population from the earlier clear. This is ordinary respawn persistence, not
checkpoint rollback or automatic NPC revival.

Tests cover partial Dock and Archon completion, late active/cleanup while dead,
repeated deaths and SQLite reopen, and a genuinely reopened completed group.
Both the original death-cleanup tests and the new partial-clear tests pass.
Fresh V will exercise an actual death after a verified support clear, then
completion and the final owned statistics/level display.
