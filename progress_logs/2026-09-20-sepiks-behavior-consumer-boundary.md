# Sepiks stimulus and behavior boundary — September 20, 2026

Bounded static follow-up while root drove AC with source66de8a1. No emulator,
controller, server, memory access or production change was performed. This adds
exact package edges to the earlier
[routing audit](2026-09-20-sepiks-ai-routing.md); it does not identify an attack
or teleport program.
Offsets below are hexadecimal; numbered sensor indices remain decimal.

## Established edges

- Lair object80cb930e declares `fe8501fa:4:0 o_sepix_stim`. Its map21 wrapper
  80cb9325 contains direct config80cb93c6 at+0c. The config's descriptor334 is
  class8080092e, with that exact key, map21, sensed schema80800387 and authority
  schema808007d9. The placed-object record contains80aad73d at384 and entity
  80cb9a13 at3c0. The entity's+4c reference resolves resource80cb9e45,
  class808005eb. No behavior meaning is assigned to that resource class.
- Sepiks entity80cb9a2d's interface metadata includes class808020bf,
  config80cb93df, interface offset127c, handle80aaf4b7. Config93df's definition
  at11d4 carries class808020bf; its paired data at50 carries class808029d2 and
  a reference atb0 resolves80cb93ea, class80802c0e.
- The same entity also binds class8080213d, config80cb93e1, including interface
  offset1ec/handle80aabcec and offset190/handle80aabcf3. Config93e1's definition
  at114 carries class8080213d; its paired data at50 carries class8080274a. The
  reference at18c resolves80cb9a67, class808004e6. These are concrete references,
  not identified attack/teleport consumers.
- The full authored object table additionally names `ps_boss_teleport00/01`
  at family45 indices84/85 and `cp_boss_teleport01` at family56 index86. They
  are outside the network sensor roster. Names and family numbers do not prove
  an executable action, trigger condition or required server command.

## Interpretation limit

The previously validated routing pair(3,6) selects policy6, which references
only set102/area59 `fa_bossbattle_boss01`. Its row does not reference the five
separate teleport policy rows1–5. This establishes an area attachment, not an
automatic transition chain. It also does not exclude local entity behavior
choosing positions or teleporting within an assigned area.

The next unresolved edge is the native consumer of the component/resource
chains above, and its relation to stimulus0 and AI area selection. No timer,
health threshold, cycling order or mandatory activation is established here.
For AC, normal attacks/movement would demonstrate the implemented local combat;
absence of teleportation alone would not justify cycling area policies. A
stationary actor would still require distinguishing stimulus/component state
from area selection. No additional patch is proposed.

## Extraction provenance

Existing `tiger-pkg` helper on a7950x read the merged TTK PS3 closure:

```sh
cd /dev/shm/d1-collection-pkg
./target/debug/examples/tag_meta /dev/shm/restoration-packages-20260917 \
  80cb93c6 80cb93df 80cb93e1 80cb9a13 80cb9e45 80cb93ea 80cb9a67 \
  -v d1_ttk -p ps3 --extract-dir /dev/shm/sepiks-behavior-20260920
```

Entries came from `ps3_cosmo_activities_activity_025c_5.pkg`. Wrapper9325 was
already extracted during the reinforcement audit. Entity9a2d/object930e
provenance is in the
[reinforcement receipt](devils-lair-20260918-evidence/sepiks-reinforcements-authored.json)
and earlier routing extraction. Raw files remain ignored.

| Tag | Bytes | SHA256 |
| --- | ---: | --- |
| 80cb9325 | 48 | 363834343d2cc5d9e32b270e5565ff2dc3158485ec0a727b20b5466f9c641b22 |
| 80cb93c6 | 1213 | d0fca665cae69f3c927eb1578a25609ea0db13373d206f8bce2316aac2aa378a |
| 80cb9a13 | 3572 | 9607ab37115dd2a54e897165511ce86f826acc1dfa84efb3694b0c7c2295df07 |
| 80cb9e45 | 216 | 762751819dadb07b5882ad6fdffca948191605007969a6af4357c334a4f5e3c0 |
| 80cb93df | 5116 | 2da7ee78ab0e0713a97c5bc644eda27500167ed546a044b2a55cc5e462eb3edb |
| 80cb93ea | 1408 | 31e9c41f4cabd8b90eb450098efbd738eef19e5b0b204482c0c954ddc661a899 |
| 80cb93e1 | 552 | d103a5181bc000064d44f006a4176067259bf507e0b3b53b1882d0f2eea214bf |
| 80cb9a67 | 2024 | b04e8445245899b86e6f9b12223a649fd1ca84c578c55c5a338dd06145a465e2 |

No new ELF consumer proof is claimed. The prior routing consumer audit records
its ELF SHA and `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
AC's separate live binary provenance remains
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
