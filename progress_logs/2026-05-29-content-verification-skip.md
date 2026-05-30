# 2026-05-29 Content Verification Skip Patch

Goal: build a 1.24 Destiny PS3/RPCS3 binary that skips the slow boot content
verification loop.

Patch point:

- VA `0x00363154`
- file offset `0x00353154`
- old bytes `41 82 00 10` (`beq 0x00363164`)
- new bytes `48 00 00 10` (`b 0x00363164`)

Interpretation: the 1.24 bootflow handler normally calls the content/package
substate loop until state `0x15`, then enters the post-content/BAP path. This
patch makes that post-content branch unconditional. Treat this as an
infrastructure speed patch for already-installed content, not as proof that
content install/package registration protocol is implemented.

RPCS3 output:

- `/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.skipcontent.elf`
- SHA256 `0ad7f2c199f8ee937115b742df1007b2fd0b61e05b46d40035e65315e5b11792`
- Manifest: `progress_logs/patch_manifests/content-skip/EBOOT.1.24.signon8443.signedmanifest.skipcontent.elf.patches.json`

Physical PS3 output:

- Patched ELF: `.d1/ps3-capture-update/content-skip/EBOOT.ps3capture.skipcontent.elf`
- Patched ELF SHA256 `99ce94306478aae94607ddc9803165dcdcf08d49369977b216095bcad1c321f9`
- In-place SELF: `.d1/ps3-capture-update/content-skip/inplace-1c-450-rap/EBOOT.BIN`
- In-place SELF SHA256 `76c2877aba1c365a9ad7c819b0cbe4703fdaad53ea239c0585f1e068fc251328`
- Manifest: `progress_logs/patch_manifests/content-skip/EBOOT.ps3capture.skipcontent.elf.patches.json`

Validation:

- `tools/ps3_self_patch_in_place.py` changed metadata section `[0]`.
- `scetool --decrypt` of the final SELF matched the intended patched ELF
  byte-for-byte.
- FTP readback from `ftp://ps3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN`
  matched the signed local output SHA256.

Runtime verification:

- RPCS3 booted the patched ELF path, so the test did not accidentally launch a
  clean/default EBOOT.
- The patch did not skip the visible "Verifying Content" wait. In
  `v124-skipcontent-verify`, `/m` completed at `2026-05-29T15:55:15.133-07:00`
  and BAP did not connect until `2026-05-29T15:56:16.046-07:00`, roughly the
  same long gap as the clean baseline.
- Two follow-up candidate hooks were tested and rejected:
  `skipcontent2` forced the BAP tick state and never reached BAP within the
  timeout; `skipcontent3` patched the package-registration tick and the traced
  package/BAP task PCs did not execute afterward.
- Treat `--patch-content-verification-skip` as not runtime-validated. Do not
  build new PS3/RPCS3 binaries from it expecting the content wait to disappear
  until a new hook is found and verified.

Additional 1.24 package-handler findings:

- The visible wait is the type-`0x0f` package dispatch queue draining through
  handler `0x000EAF6C`, not the old bootflow branch at `0x00363154`.
- `content-package-handler-v124` trace on the full retail manifest counted 858
  handler entries. All 858 hit the package header read, secondary-block read,
  secondary-block check, resource-open path, and return path. Only 427 hit the
  late payload read/verify path.
- `--patch-content-package-block-check-skip` is valid but only modestly useful:
  `/m` to BAP was about 60.6s instead of the clean full-manifest ~70.4s.
- `--patch-content-package-payload-verify-skip` preserves boot but does not
  materially shorten the wait.
- `--patch-content-package-payload-read-skip` is rejected. When paired with the
  verifier skip and secondary-block skip in
  `EBOOT.1.24.localbootstrap8443.skipcontent-fastpackage.elf`, RPCS3 displayed
  "Problem reading game content" before SignOn. Screenshot:
  `.d1/runlogs/v124-fastpackage-error-current.png`.
- Do not NOP the whole dispatcher or handler body as a pure validation skip.
  The handler also creates/updates package registry entries and resource state
  required later in boot. A viable fast path needs to preserve those side
  effects, or leave the workers running while relaxing only the join/wait gate.

Busy-counter threshold follow-up:

- Tested `--patch-content-verification-busy-threshold 0x20` plus
  `--patch-content-package-block-check-skip` in
  `EBOOT.1.24.localbootstrap8443.skipcontent-th20-blockcheck.elf`.
  Result: BAP succeeded, but `/m` to BAP was still about 60.6s
  (`.d1/runlogs/server-20260529-181713-v124-th20-blockcheck.log`).
- Tested `--patch-content-verification-busy-threshold 0x80` plus
  `--patch-content-package-block-check-skip` in
  `EBOOT.1.24.localbootstrap8443.skipcontent-th80-blockcheck.elf`.
  Result: BAP succeeded, but `/m` to BAP was still about 60.6s
  (`.d1/runlogs/server-20260529-181915-v124-th80-blockcheck.log`).
- Conclusion: relaxing the global package busy counter at `0x000E65F0` is not
  sufficient. The state-1 boot worker still effectively joins near true package
  completion through the manager/status gate around `0x00366DF8` and
  `c82f4(4/5)`. Future patches should trace or narrow that gate, not NOP the
  type-`0x0f` dispatcher/handler wholesale.

Console backup:

- Pre-upload remote EBOOT backup was saved under
  `.d1/ps3-capture-update/content-skip/remote-backups/`.

Late cleanup/revert note:

- More aggressive post-threshold gates were tested after the busy-counter work.
  Manager-ready forcing, `c82f4(4/5)` wait-branch skips, and post-package status
  success forcing all failed to reach BAP or destabilized RPCS3/SPU state.
- Capping the registration loop to the first `0x300` packages failed to reach
  BAP. Serving a generated latest-revision-by-stem manifest with 312 package
  entries also failed to reach BAP. The manifest tail contains important latest
  UI/login/client packages, and the client appears sensitive to full manifest
  coverage/order.
- Skipping the fixed state-2 five-second delay after package join booted
  successfully, but `/m` to BAP remained about 60.7s
  (`.d1/runlogs/server-20260529-185014-v124-state2delay-blockcheck.log`).
  The fixed delay is not the remaining blocker.
- Replacing the dispatcher type-`0x0f` package-handler call at `0x000E48F4`
  with immediate success did not reach SignOn or BAP within the bounded boot
  (`v124-dispatcher-noop`). This directly rejects wholesale NOPing of the
  package dispatcher/handler area: the package handler side effects are
  required before network bootstrap.
- The experimental patch/probe code for these attempts was intentionally
  removed in the follow-up cleanup commit. Keep this file as provenance, but do
  not expect `tools/patch_eboot_124_bootstrap.py` to expose these failed flags.
