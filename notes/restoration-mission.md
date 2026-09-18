# Restoration mission adapter

Restoration uses the package scenario `80cb802b`
(`act_cosmo_m0_5_hangar:scenario_client`). The embedded normalized catalog
contains all 22 scenario states. The opening Steppes state is `ae426d94`;
Dock 13 is `d3ee6535`, map bubble 13 / wire reference 104, hash `d2fc7db9`.

The adapter resolves interaction and encounter endpoints by authored name,
registry, family and selected scenario state. It correlates both owned Ghost
incidents (2934/2805) with the complete sensed interaction, first at
`obj_placement_m0_5_o1._object`, then at `obj_placement_m0_5_o2._object`.
The second interaction activates the Warp Drive objective. The private Dock
transition skips the absent loaded-state stage in the June 16 recording.

Dock entry is the owned `pt_final_fallback` trigger. Groups
`sq_amb_fallen_north_2` and `sq_amb_fallen_south_1` must have been active and
subsequently clear before Riksis and the first three supporting Vandal groups
activate. All four Archon groups must clear before the mission award. Input
sequence and phase checks reject stale or out-of-phase group reports.

Hardware evidence is
`captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`:
ship interaction frame 2637, network interaction 3262, Dock trigger 3664,
initial encounter clear 4087, Riksis death 5133, final supporting group clear
5315. The native capture test finishes only at 5315. Commands use bounded
capture-backed state rows, keyed to actual owned events rather than capture
elapsed time. Complete scene initialization remains capture-backed pending
live comparison with the package-generated candidate.

`buildRestorationDockInitial` is an experimental complete package roster of
96 sensors with a typed enabled entry-trigger annotation. Current instance
records override constructor defaults. It is not yet enabled on the live
admission path. The native body has 100 records, including four additional
resident timer/response sensors and an inline authority map. The candidate
retains those four resources when supplied as current state, verifying each
against a global definition in the same scenario (100 records total).

Combat XP is mission-specific: tag2547=20, tag2633=35, tag658=20 and
Riksis tags1411/198/2954=250. All22 retail kills sum to850 combat XP,
separate from1800 mission XP and any owned quest-step award.

Unresolved: later Archon support replenishment conditions. Sparse boss auth
updates at 4518/4898 change fields 12/13 while client group state stays active;
those changes are not proof of a squad-clear signal. The adapter currently
activates the first supporting wave only. End-to-end live completion has not
yet been verified.
