# 2026-09-18 combat incident serial / stream audit

Read-only audit of the June 16 hardware capture and the Restoration owner's T
trace. No gameplay policy, runtime, client, or live profile was changed.
Compact decoded receipts:
[combat-serial-stream-scope.json](mission-player-state-20260917-evidence/combat-serial-stream-scope.json).

`missionCombatInput` currently scopes durable event IDs by activity role, kind,
and the first four payload bytes (serial). It accepts owned combat from each
activity role. The concern was whether one report is mirrored across roles,
which could count it twice or allow an old public death after a primary respawn.

The strict Go incident decoder and combat classifier found:

| Scope | Admitted owned reports | Repeated owner/kind/serial across any streams |
| --- | --- | --- |
| Restoration connections2–4 | 19 kills on2; 3 kills on3 | 0 |
| Warmind connections13–16 | 52 kills on13; 11 kills, 2 deaths, 2 respawns on16 | 0 |
| Entire June16 capture | 128 combat/respawn reports | 0 |
| Restoration T | 1 kill, 2 deaths, 1 respawn, all primary connection1 | 0 |

All mission reports belong to character key `200000000ef35ec8`. Respawn
classification in this audit requires the exact three tags469/2952/174,
76-byte argument-free payload and the same owner-shaped prefix; it does not
mistake initial spawn for respawn.

The older `tools/analyze_mission_reconciliation.py` `duplicate` flag means an
exact incident-envelope SHA256 repeated **within the same connection**. It is
not evidence that a report was mirrored between streams. Every entry in its
tracked Warmind65-report and Dark Within39-report summaries is false.

T's exact ordering is:

| Frame | Unix time | Kind | Serial |
| --- | --- | --- | --- |
| 1412 | 1789723118.054094 | kill | 7616ce75 |
| 1470 | 1789723139.704468 | death | 7616ce76 |
| 3547 | 1789723529.0155761 | respawn | 7616ce77 |
| 3748 | 1789723558.823833 | death | 7616ce78 |

The second death is a new primary report29.808257s after respawn, not a late
public replay of the first death. This does not establish why the player died.

No change to event-ID scope or accepted roles is justified by these captures.
The negative result is bounded to these samples; serial uniqueness across all
sessions, clients, and possible retransmission paths remains unproved. The
extractor was a temporary Go test using production decoding and removed after
the audit; the checked receipt retains all mission report frame/stream/serial
identities for independent comparison with the tracked source.
