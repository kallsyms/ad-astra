# 2026-09-18: bounded assistance read races and super-camera suspension

Trial I's two helpers stopped on the measured approach with the exact error
`transform does not match the local player's root` from `actor_snapshot`.
Root's before/after observations retained player owner2147188737 and boosted
limits; the vitality component compacted1615742544→1614246080. That does not
prove whether the failing sample was entity relocation, a torn read, or temporary
head/root disagreement after the measured player movement. All are reasons to
refuse that sample, not to weaken the root test.

Root then observed both helpers stop during the first real super with
`player entity references do not agree`. The earlier cache helper resolved the
actor before suspending on camera0, so the temporary super-camera reference
state could fail the helper despite permitting no writes in that camera.
Private source logs were root's `health-i1.stdout` and `super-i1.stdout` under
its per-run directory. These exact exception strings and the owner/compaction
receipt above are sufficient for the bounded regression tests; bulk traces and
memory were not copied.

Changes:

- Process PID/starttime, supported executable, running/paused status and local
  camera are checked first. Camera0 suspends without requiring actor cache
  agreement. The previously bound owner and resource handle remain unchanged.
  Camera4 must pass all original owner/generation/schema checks before writing;
  other modes fail. This neither follows a respawn nor writes during a super.
- Only the exact root/head mismatch is classified as a retryable read race,
  after both entity references/full generation still identify the original
  owner. An observed same-owner entity-table relocation after a successful
  snapshot also rejects and re-resolves the sample.
- At most four full observations are attempted, with three50ms waits. Every
  attempt rechecks the process and executable. Persistent mismatch, new owner,
  stale entity generation, changed schema or any unrelated first-person guard
  failure is fatal. Combined observations include `read_attempts`.
- This retries reads only. A failed memory write or failed postwrite validation
  is not retried, and writes still use the existing immediately rechecked
  current resource address.

Focused tests include the two observed failure shapes, camera0 with invalid
actor caches, changed owner after returning to camera4, process replacement
between retries, bounded persistent mismatch, invalid schema, stale generation,
and exactly one attempted write on a write failure. No live controls or active
remote helper modifications occurred in this subtask. Parent owns deployment
and live verification after stopping the old helper processes.

Live executable provenance remains
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
This change does not establish invulnerability or guarantee survival during
camera0 suspension or between observations.
