# 2026-12-02 UTC — Wretched Eye native Kovik clear and Orbit return

An ordinary solo Director selection of The Wretched Eye, node 426 on PS4 build
56578, admitted the Hunter at frame 618 on Current 128/128/`4b0070d2`. This
continuation used the [earned lower-arena snapshot](roi-wretched-cyclone-takeover.md)
with all six nodes, the upper guards and the Ogre scan already earned. It
started with 21 kills and 23 deaths, without a prior strike award. The V4 PM4
observer renderer and server binary fingerprints are in the
[compact receipt](roi-wretched-kovik-native.json).

The living Hunter `7dfac013` fought the same native Kovik entity `39fb8001`
throughout the run. Ordinary primary fire visibly dealt 962 damage. Actual
[Golden Gun fire](roi-wretched-native-kovik-hit.jpg) dealt 8,116 damage on a
verified hit. Combat drove all three add waves and all four boss routes. A
current-generation kill report at revision 5349 preceded the generation 1 F2
retirement and zero vitality at revision 5350, sequence 789. The scene retained
27 kills and 23 deaths. The original trace, controller journals and read-only
pose samples remain in the isolated trial directory.

The bounded owned-player assists used current-vitality refresh, 100× maximum
vitality scaling and single verified Golden Gun refills. All three maximum
vitality windows verified restoration to `[65,65,85,85]`. Post-fight helpers
exited before departure. Memory writes during combat were confined to guarded
owned-player assist fields. The interior still rendered dark.

The native client showed the Mission End countdown. Its
[Mission Summary](roi-wretched-native-mission-summary.jpg) named The Wretched
Eye and displayed 21:49. Activity Rewards and Mission Summary both showed empty
player rows with a loading ring. Reopening Previous Mission Summary in Orbit
reproduced the empty Activity Rewards rows.

A 4.10-second Triangle Continue hold produced normal `activity:in_world` →
`cleanup` → `setup:orbit_loading` → `setup:orbit`, with the native
[Set Destination screen](roi-wretched-native-orbit.jpg). The single durable
`mission-complete` award contained Cydonia-AR3 and Sinaa Jaguar 2.1. The two
pending reservations cleared on return. The exact awarded items moved from
result slots 163 and 164 into backpack slots 94 and 55, with both destination
references sourced from `mission-reward-delivery`. The separate prepared
Skeleton Key hoard remains untested. The consistent terminal, Results and
Orbit database backups passed `quick_check`.
The isolated strike client and server then exited cleanly.
