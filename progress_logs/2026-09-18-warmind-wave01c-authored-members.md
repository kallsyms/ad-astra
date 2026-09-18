# Warmind wave01c authored member references — 2026-09-18

The package resolves group32's three member slots to concrete entity
references. Combined with the separately captured desired counts `[3,0,1]`,
these align with three entities of definition `80cd0142` (previously visually
confirmed Dreg) and one of definition `80cd059b`. This audit does not assign a
species/display label to `80cd059b`, or infer which live corpses were credited.

| Member | Row/hash | Entity in each of three candidate arrays | Captured desired count |
| --- | --- | --- | --- |
| 0 | `0x50` / `75fa83c3` | `80cd0142` | 3 |
| 1 | `0x6c` / `74bdfeeb` | `80cd02c5` | 0 |
| 2 | `0x88` / `fd2174cd` | `80cd059b` | 1 |

Object `80cb8952` names sensor `85639451:1:32` as `sq_fallen_wave01c`.
Its placed config `80cb8a4d` has descriptor at `0x3e4`, component class
`808007bc`, map bubble9. Component+`0x44` (blob`0x428`) references definition
`80cb8a02`, offset0. This definition is schema `808012d9`, 2928 bytes, from
`ps3_cosmo_activities_activity_025c_5.pkg`, block515, offset`0xef60`.

Definition field`0x1c` contains a three-element `808014d6` array, header`0x40`,
stride`0x1c`. Each member has three one-entry `80801348` arrays. Each entry's
relative pointer reaches an `80800406` payload whose first word is the entity
reference. All three arrays within a given member use the same entity
reference, so their unresolved selection semantics do not change this result.
The count vector comes from native authority, not from these package arrays;
this leaf alone does not establish population or the encounter trigger policy.

Single-entry extraction used the existing `tag_meta` binary and existing
package sources. The local macOS helper resolved the metadata but could not
load Oodle. The existing a7950x helper under `/dev/shm/d1-collection-pkg` then
extracted only `80cb8a02` and its three direct entity references from
`/dev/shm/restoration-packages-20260917`. Temporary output was isolated under
`/dev/shm/mission-runtime-wave01c-20260918` and the agent's ignored worktree
`.d1/audit/wave01c-tags`. The helper needed its existing Oodle DLL available
from its temporary working directory. General command shape:

```sh
tag_meta <existing-package-directory> 80cb8a02 80cd0142 80cd02c5 80cd059b \
  -v d1_ttk -p ps3 --extract-dir <isolated-output-directory>
```

The three entity leaves are schema `80800734`; no readable authored names were
found in their extracted bytes. No deeper reference traversal or speculative
name assignment was performed. Existing `package_sensor_catalog.array` checked
all array headers, counts and bounds; each candidate payload schema was checked
as `80800406`. Exact offsets, sizes and SHA256 hashes are preserved in
[the compact receipt](mission-player-state-20260917-evidence/warmind-wave01c-authored-members.json).
No raw game files, client memory, or credentials are committed. No live process
access/control, protocol changes, or mission policy changes occurred.
