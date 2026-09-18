# Generated local object dependencies — September 18, 2026

This bounded audit compares current Restoration/Warmind `members` modes with
native Dock3640 and Terrestrial58400. It does not turn those first-room probes
into full mission initialization. No mode/default or mission policy changed.
Compact named fields and dependencies are in
`mission-initialization-20260917-evidence/generated-object-dependencies.json`.

| Local object | Initial state omitted by generated modes | Later repair and implication |
| --- | --- | --- |
| Warmind85639451:4:47, `obj_placement_m2_o3a._object` | generation1, enabled, filter54 binding, two typed arguments | No selected repair before the terminal interaction.60661 is after defense. This is the clearest initial-only object dependency. |
| Warmind:4:0, `o_basement_door01` | generation1, enabled,279a argument | Selected58520 restores complete authority when pipe11 clears. Initial omission is not proved to block the door after this event. |
| Warmind:4:48, `obj_placement_m2_o4b._object` | generation1, enabled,279a plus14e4 arguments | Selected60654 restores complete authority before destroy-array. Unselected58434 earlier preparation remains a separate transient-behavior question. |
| Restorationb41e2f1d:4:0, `o_ultra_audio` | explicit initial generation0/disabled/null source/empty arguments | Selected4098 then4103 restore complete authority, generation1/enabled then2/disabled. No initial-only local interaction-object dependency identified. |

The Warmind terminal's filter resolves by package name to preserved global
`obj_placement_m2_o3a._object_filter`,85639451:33:54. The existing typed
80802140/8080279a builder already represents its complete native authority.
A later explicit object-annotation experiment can therefore test terminal use
without embedding sensed state. Keep first-room member observations separate
from this new dependent checkpoint.

The array additionally needs schema808014e4, absent from the previous typed
builder. Its metadata at011a5508 specifies a mandatory six-bit field with+3
bias (logical-3..60), then mandatory signed32. Native initial58400, preparation
58434, and activation60654 all use logical0/1. The new `ObjectArgument14E4`
branch encodes these numeric fields and rejects invalid range or multiple
argument branches. Tests match the entire native authority at all three stages;
initial sensed suffix is deliberately discarded. No gameplay enum name is
inferred. Complete generated record length is485bits, versus initial651bits
including client observations.

Other remaining dependencies are unchanged: Warmind's first-room counts and
bindings do not initialize later guard vector arities or wave routing when
selected effects omit those fields. Those require a separate annotation choice
before interpreting defense completion. Restoration's enabled local trigger24
also differs from a bare reset (native field1=2064), but the current mission
entry gate uses named `pt_final_fallback`9; no additional blocker is established.
Do not copy that retained activation clock as a guessed remedy. All six local
monitor authority records inspected have null source and logical field1=0;
all eight Warmind timer initial values are0. This pass found no additional
nonzero monitor/timer annotation, and did not re-prove their constructors.

Validation used the existing full native record parser and static schema
decoder, plus object/initialization tests. Static ELF was
`.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`,
with provenance
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Temporary extraction test was removed. No live process, controller, mission
script, or agent-owned trial notes were changed.
