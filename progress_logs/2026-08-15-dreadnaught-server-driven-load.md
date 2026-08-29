# 2026-08-15 Dreadnaught Server-Driven Carrier Experiment

## Goal And Constraint

The experiment asked whether an already-unlocked Director target could act as
a carrier for a different shipped region selected by the server. The target
was the Dreadnaught. The client was not to receive a Dreadnaught Director
unlock, and the activity selection could not be forced with an EBOOT patch.

The live carrier was the ordinary unlocked Venus / Ishtar Collective card. The
client-visible subtype-4 Director request remained Venus. Only subsequent
selected-account authority state was changed by v2.

The EBOOT used for the run contained only the established SignOn/network and
raw-content-manifest compatibility changes. Its durable provenance is
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.rawmanifest-20260811.patches.json`.
There was no destination, activity, slice-set, DLC, or permission bypass.

## Shipped Dreadnaught Root Catalog

The installed root package
`.d1/runlogs/pkg-merged-packages-hard/ps3_hiveship_activities_activ_0538_4.pkg`
contains a contiguous ten-root family. The public manifest independently has
50 Dreadnaught definitions at destination `0xacb9c59e`, place `0x23938e94`,
but the internal root family is the useful client resolver input:

| v2 mode | Internal root | FNV/hash | Client catalog index |
| --- | --- | ---: | ---: |
| `dreadnaught-touchdown` | `mission_touchdown` | `0x368a1501` | 83 |
| `dreadnaught-destroyer` | `mission_destroyer` | `0x8f0f5cdf` | 84 |
| `dreadnaught-topknot` | `mission_topknot` | `0x0e42addb` | 85 |
| `dreadnaught-toaster` | `mission_toaster` | `0x6e899d7c` | 86 |
| `dreadnaught-omen` | `mission_omen` | `0xc4a08a41` | 87 |
| `dreadnaught-pandora` | `strike_pandora` | `0x458998cb` | 88 |
| `dreadnaught-overlord` | `strike_overlord` | `0xdb5602f1` | 89 |
| `dreadnaught-epiphany` | `raid_epiphany` | `0xacae59ea` | 90 |
| `dreadnaught-patrol` | `hiveship_patrols_1` | `0xbdb85af5` | 91 |
| `dreadnaught-deadflower` | `quest_deadflower` | `0x2fe3797f` | 92 |

V2 exposes these through `-activity-authority-override`. The implementation
starts with a native captured Ishtar `global_activity_state` and rewrites, at
their proven bit offsets:

- `ActivityDescriptor52.resolvedActivityIndex`;
- the descriptor's 40-byte durable identifier;
- the descriptor identifier hash;
- the separate active-activity catalog index; and
- the 40-byte scenario identifier.

Exact shape checks guard the rewrite so an unrelated or already-changed row is
not silently modified.

## Why The Catalog Index Matters

An early split-field probe changed the durable root name/hash while leaving the
catalog index at Ishtar's `184`. The client continued to resolve the Venus
resource. Static analysis explains that result:
`ProcessActivitySlotSetupState` at `0x0033944c` copies the active tail index
into the outgoing activity descriptor before beginning the selected-account
activity connection. Root name/hash alone are not an alternate lookup API.

Changing the two index fields coherently to a shipped Dreadnaught value was the
advance. With index `91`, and later `83`, the same ordinary Venus card caused
the client to accept the server-selected Dreadnaught identity and open the
activity BAP connection on `127.0.0.1:30001`. This disproves the proposed
nonstarter: the public selector sent by this client does not have to match the
later server-authoritative internal root/index.

The ignored live trace for the final opening-mission run was under
`.d1/runlogs/dreadnaught-authority-20260815/candidate-touchdown-baseline/`.
It recorded main BAP followed by activity BAP and the projected 342-byte kind
`0x01` global-activity rows. The durable conclusions are encoded in the v2
rewrite tests and current notes rather than depending on that local runlog.

## Patrol Result: Local Taken King Ownership Gate

Launching the normal Ishtar card with `dreadnaught-patrol` reached the activity
connection, then returned UI error `banana`. A live breakpoint at
`ContinueProcessActivityWorldTransition` (`0x0036e934`) localized this to call
site `0x0036ea38`, error `0x17`, diagnostic `World-transition requires DLC.`

The DLC predicate at `0x00470384` -> `0x004701b8` evaluated the patrol's two
dependency graphs as:

```text
!flag 0x0d3b
!flag 0x0131
 flag 0x01b3
 flag 0x0a6e
 flag 0x138b
```

Tracing `ApplyUnlockSourceToMergedState` corrected an older source annotation:
case `3` consumes the 253-entry `account_offer` array, while case `7` consumes
the 1,628-entry selected-character array. The live account-offer singleton at
`0x01ab6250` pointed to object `0x600e3b58`, whose statuses begin at `+0x4f80`.
The Dreadnaught joins were:

| Account-offer slot | Runtime flag | Value | Effect |
| ---: | ---: | ---: | --- |
| 1 | `0x0131` | 1 | negated requirement passes |
| 221 | `0x0a6e` | 2 | positive requirement passes |
| 231 | `0x0d3b` | 1 | negated requirement passes |
| 248 | `0x138b` | 1 | positive requirement fails |

Slot `248` has public offer hash `0x78e1f4b5`, labelled `The Taken King`.
Runtime-flag truth requires decoded value `2`. The RPCS3 profile had only the
base NPUB31202 RAP under its exdata directory and no Taken King DLC license.

Two content-manifest experiments were negative:

1. rewriting the equal-length disc-region Taken King content ID to the
   installed base digital-region content ID;
2. removing the entitlement record's nested license-requirement field.

Neither changed the live account-offer value. Static tracing through
`0x002a8080` / `0x002af608` also places population in local/platform entitlement
enumeration, not selected-character or selected-account BAP. The experiments
are retained in `tools/augment_content_manifest.py` as diagnostic manifest
operations, with an explicit warning that they do not grant ownership.

## Opening Mission Result: Permission Gate

The next clean run used `dreadnaught-touchdown`, the opening mission root at
catalog index `83`, with the baseline raw content manifest. The normal Ishtar
card again carried the server-selected Dreadnaught identity into the activity
connection. This time the UI returned `urchin` rather than `banana`.

The branch was `0x0036ea70`, error `0x18`, diagnostic
`World-transition requires permissions.` Function `0x0046db2c` obtains a
character scalar through `0x00c38970`, then calls `0x00c36d4c`, which evaluates
three activity predicates through `0x00c39ecc`, `0x00c39a94`, and
`0x00c3987c`. Their exact names are not yet established. The capture-backed
roster projects a Titan that renders as level 10/light 42, while Dreadnaught
campaign roots are level-28-era content, making level/progression the leading
explanation rather than activity identity mismatch.

The generated roster response is still opaque/capture-backed: each character
adds 2,028 bytes after a 121-byte prefix. Although the decoded native roster
schema identifies visible level at `+0x68` and light at `+0x734/+0x73c`, there
is no typed wire encoder yet. The experiment did not blind-patch those bytes.

## Fireteam-Join Hypothesis

The requested join-another-fireteam fallback is not the next blocker. The
server-authoritative substitution already worked, so there is no client-sent
destination equality problem to evade. Both `0x17` DLC and `0x18` permission
checks execute before activity topology and peer/world transport. A remote
activity host would therefore still leave the joining client to resolve the
same root/index and apply its local ownership/character predicates.

## Result

This is a positive proof of server-driven arbitrary shipped activity identity
selection through an unrelated unlocked Director carrier, but not a complete
Dreadnaught world load. The current hard boundaries are local Taken King
ownership for patrol and local character/activity permission for the opening
mission. Satisfying those through a client entitlement bypass would violate the
server-driven-only constraint, so no such patch was added.

## Verification And Cleanup

The completed tree passed:

```text
go test ./...
python3 -m unittest tools/test_augment_content_manifest.py
python3 -m py_compile tools/augment_content_manifest.py tools/rpcs3_rsp_probe.py
git diff --check
```

RPCS3 and the v2 server were stopped. The temporary headless-Vulkan marker was
disabled, the package-extraction Podman VM was stopped, and the installed game
`EBOOT.BIN` was restored from the pre-entitlement-experiment backup. The
restored file's SHA-256 is
`81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`.

## Late Correction: Root Ordinals Are Not Activity-Node IDs

Subsequent joins against the active 1.24 Activity-node table corrected a
fundamental namespace mistake in the experiments above. The contiguous
`83..92` values recovered beside the ten roots in the hiveship activity package
are package-local scenario-root ordinals. They are not generally the short IDs
used by `ActivityDescriptor52.resolvedActivityIndex` and the standalone active
activity index.

The active Activity-node table at
`.d1/runlogs/director-unlock-package-scan-20260731/active-node-table/80a60d9f_ref-80801915_type-10_subtype-00.bin`
contains 338 entries and establishes these relevant joins:

| Active short ID | Public activity hash | Public activity |
| ---: | ---: | --- |
| 83 | `0x670ac18a` | The Summoning Pits |
| 91 | `0xbf5654df` | Patrol the Dreadnaught |
| 184 | `0xcaa57e4b` | Ishtar Collective |
| 228 | `0xdc8a12dd` | Oryx Triumphant |
| 229 | `0xd03ec63d` | The Taken King: Prelude |
| 272 | `0xbe2a2b4d` | The Dreadnaught |

Therefore the earlier `mission_touchdown` / index-83 run was a mismatched
Dreadnaught-root plus Summoning-Pits-node experiment. Its `urchin` result,
three permission predicates, selected-character slot-85 probe, and level
hypothesis do not describe admission to the Dreadnaught. The attempted roster
level projection also proved presentation-only: character select displayed
level 40, but orbit still used the character's actual level 10 state. The
slot-910 and slot-85 value-7 probes were negative and must not be treated as
Dreadnaught unlock evidence.

The v2 touchdown mode was corrected to `mission_touchdown`, hash `0x368a1501`,
active Activity-node short ID `272`. A fresh baseline run selected the ordinary
visible Ishtar Collective card, used no selected-character unlock overrides or
roster-level override, accepted the server-projected identity, opened activity
BAP, and then returned `banana`:

- screenshot:
  `captures/rpcs3/dreadnaught/20260815-server-driven-carrier/touchdown-node272-banana.png`;
- activity BAP:
  `captures/rpcs3/dreadnaught/20260815-server-driven-carrier/touchdown-node272-activity-bap.jsonl`.

A second server-only diagnostic kept the `mission_touchdown` root but paired it
with short ID `229`, the level-1 Prelude node, which has no direct simple
Activity-node requirements. It also returned `banana`:

- screenshot:
  `captures/rpcs3/dreadnaught/20260815-server-driven-carrier/touchdown-prelude229-banana.png`;
- activity BAP:
  `captures/rpcs3/dreadnaught/20260815-server-driven-carrier/touchdown-prelude229-activity-bap.jsonl`.

The Prelude mismatch is not retained as a server mode. Its negative result
shows that choosing a nominally admission-free Director node does not bypass
the ownership check attached to the loaded root/content. The correctly indexed
touchdown result and the patrol result both stop at the client's local Taken
King offer, before peer topology or world transport. A fireteam/remote-host
join therefore cannot solve the current boundary.

Only the two validated Dreadnaught mappings remain exposed:

| v2 mode | Internal root | Hash | Active Activity-node short ID |
| --- | --- | ---: | ---: |
| `dreadnaught-touchdown` | `mission_touchdown` | `0x368a1501` | 272 |
| `dreadnaught-patrol` | `hiveship_patrols_1` | `0xbdb85af5` | 91 |

The other package-local aliases were removed rather than risk silently
resolving unrelated shipped activities. Under the server-driven-only
constraint, this experiment proves arbitrary authority substitution through an
unrelated unlocked card, but it does not demonstrate a rendered Dreadnaught
world. Continuing the world replay requires a profile with legitimate Taken
King ownership; the server cannot synthesize the local platform entitlement.
