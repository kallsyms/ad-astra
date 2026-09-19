# 2026-09-18: O auto physics verification raced component relocation

The root pilot's west-storage placement wrote once, then auto verification
failed with `physics component belongs to another entity`. Its journal reports
`write_call_returned=true`, failure phase `verification`; the independent actor
snapshot already matches the requested position. The root pilot then performed
a fresh read-only inspection, without repeating the write.

|Field|Before write|Fresh root-owned inspection|
|---|---:|---:|
|Full player owner|1828421632|1828421632|
|Actor transform|1613423504|1613423504|
|Physics body|845515904|845515904|
|Physics component|1615662816|1615659312|

Requested/observed actor position: `(340.25897216796875,-377.1722412109375,4.152261734008789)`.
The failed verification's camera remained4. The new component address with the
same owner/body is concrete pool relocation evidence, not a reason to weaken
ownership validation. M had an analogous failure during its Refinery crossing.
The source O journal was read locally; the fresh inspection values were supplied
by the root pilot. No new remote reads or controls were performed by this task.

`rpcs3_memory.py` now pins PID/start time, executable UUID and full local owner
before automatic discovery for a write, rechecks them before the single write,
and uses at most three read-only verification attempts afterward. A typed
component ownership mismatch is retryable only for an auto component. A typed
actor-root mismatch is retryable only for an auto actor when independent owner
resolution proves the same full owner moved to another root address. The final
observation must pass all existing geometry/camera/body checks and the pinned
lifetime guard. No write occurs inside the retry helper.

Explicit actor/component addresses remain strict. Other schema, pointer,
position, posture, orientation or camera failures are not retried. A changed
owner (including same slot/new generation), process/start time or UUID aborts.
A failed PINE write is never retried. The journal includes the verification
lifetime and per-attempt rediscovery evidence; final failure remains unverified
and must not prompt an automatic second write.

Validation: actor-control9, readback8, assist-probe18 unit tests pass. They cover
same-owner component/root movement, persistent-race attempt bounds, strict
explicit addresses, unrelated failure propagation, full generation/PID/UUID/
camera changes, and integrated successful/failed/unsettled paths issuing only
one write. No updated helper was deployed to the active run by this task.

O client provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
This changes inspection/verification behavior only; no memory layout or client
patch was changed, and enemy positions remain unsafe as player landing poses.
