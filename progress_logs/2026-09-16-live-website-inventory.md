# September 16: deployed website → RPCS3 inventory trial

Tested the real sandbox using a headless Playwright Chromium session on
`a3950x` and the `RPCS3_zW1vui6EYA` profile in the second dedicated RPCS3
container on `a7950x`. The website login secret was supplied in memory, not
stored in repository files. All item mutations used the website's normal
authenticated inventory controls and API; no direct DB mutation or game memory
write was used.

The public-RPCN custom RPCS3 build uses
`patches/rpcs3/d1-public-rpcn32.patch`. Booted
`EBOOT.1.24.signon8443.signedmanifest.elf`, with patch provenance at
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Game traffic went to the deployed sandbox, not a local replay server.

## Baseline (`999999e`)

- Withdrew Cydonia-AR2 (52 Attack) from the vault. The right-side acquisition
  popup appeared immediately in orbit. The website reported successful
  delivery, not deferred delivery. This disproved an initial suspicion that
  the omitted acquisition notification ring was necessary.
- Equipped Logic Singer III (62 Defense) instead of Chroma Vow III (56).
  The helmet icon and tooltip changed in the already-running client.
- Moved the spare helmet into the vault and back. Its carried inventory slot
  reflected the transfer without reconnecting.
- Lock persisted in the API but the client continued to offer Dismantle.
  Static RE located the missing reference flag; see
  `notes/api-inventory-client-sync.md`.

## Lock fix (`d6aee58`)

Local full `go test ./...`, focused inventory tests and staticcheck passed.
GitHub run `35158912835` passed both database backends, UI tests, formatting,
staticcheck, both image architectures, and deployment. VM health checks passed.

After reconnecting to that revision, clicking Lock on the website changed the
spare Logic Singer III tooltip to a padlock and **R3 Unlock**, with no Dismantle
action. Clicking Unlock restored **Square Dismantle** without leaving the menu.
No dismantle action was executed.

The selected-character cached display projection was also added. A larger
power-change test showed it was insufficient in orbit: equipping Cydonia-AR2
recomputed stored Light from 69 to 66, but the client still displayed 69, even
after reopening the menu. A subsequent change also refreshes the independently
cached roster card after an API mutation; its live result is recorded below.

## Independent imported-character limitations

This imported level-15 Warlock showed all three weapon slots locked (“You have
not yet found a Primary Weapon”) on a fresh login, before any website action.
Read-only guest-memory inspection found the correct 20 equipment keys and
primary inventory references in the selected-character record, including the
equipped weapon and withdrawn Cydonia. Native reference slots match the retail
Mars inventory layout (primary 93–102, special 103–112, heavy 113–122).

The Tower node also displayed **Requirements Not Met**, preventing the planned
destination trial. No quest/history values were invented to bypass this.
Missing imported Director state is already documented in
`notes/bungie-import-fidelity.md`; the exact cause of the weapon UI gate has
not been established. Thus delivery of the weapon popup is verified, but
weapon selection/use and destination-level testing are not.

Durable screenshots are under
`captures/rpcs3/analysis/20260916-api-inventory/`. Raw temporary RE output and
controller/browser helpers remain in the ignored run directory.

## Final display experiment and cleanup

Revision `7be4c23` (GitHub run `35159932931`, successful tests/build/deploy)
also pushed the selected roster card. RPCS3 displayed that revision in the
welcome notice, and the normal website reported Cydonia equipped and Light
66. The game still displayed 69. Both the additional selected display delta
and roster delta were therefore removed; the retained implementation change
is the independently verified lock-bit projection for character/vault refs.

Restored Psi Tempus III as primary, Chroma Vow III as helmet, Cydonia-AR2 in
the vault, and Logic Singer III carried/unlocked. No items were deleted,
granted, or dismantled. The dedicated test emulator was stopped and its
pre-trial network/RPCN configuration restored; the in-memory browser session
was closed. Credentials were never added to tracked files.
