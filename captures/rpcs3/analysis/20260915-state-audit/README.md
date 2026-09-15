# Server state ownership audit evidence

These screenshots were captured through `tools/rpcs3ctl.py` in headless RPCS3
on a7950x (early candidates) and a3950x (candidates38–40) during the September15
server audit. Candidate numbers distinguish intermediate checks from the final
build; they do not imply every candidate repeated every UI step.

- `stored-level-light-grimoire.png`: candidate6 shows stored level5, Light17 and
  Grimoire321 instead of capture values2/8/120.
- `vault-deposit.png`: candidate2, controller-driven deposit of owned Khvostov;
  client shows1/108 and the DB item location became vault.
- `vault-withdraw.png`: the subsequent Cross withdrawal generated the item toast;
  the DB returned it to character inventory. The transient UI count had not yet
  repainted at screenshot time.

- `guardian-ack-variants.json`: minimal candidate35 native Ghost report framing;
  candidate38 accepted these auxiliary forms and progressed to the gun grant.
- `owned-gun-reconnected-25.png`, `owned-gun-fired-24.png`: candidate39 cold
  reconnect retained the Warlock's earned Khvostov, displayed25 rounds, and a
  controller R1 press fired it to24. This verifies package gameplay stat inputs.
- `owned-bounty-completed.png`, `owned-bounty-redeemed.png`: candidate39 Titan
  menu before/after Cross redemption of fresh owned instance6001a0d170000001.
- `owned-state-after-claim.json`: sanitized DB state after redemption: one claim,
  bounty absent,2500/50 counters, and independent Warlock gun receipt.
- `owned-bounty-after-reconnect.png`: candidate40 cold login shows0/16 bounties.
- `owned-state-after-reconnect.json`: byte-for-byte equivalent decoded state to
  the post-claim snapshot; no duplicate rewards or cross-character gun grant.

- `final-tower.png`: candidate40 Tower after the spawn fade, with the owned Titan.
- `final-vault-deposit.png`, `final-vault-withdraw.png`: candidate40 native Store
  and Take actions; deposited weapon at1/108, then withdrawal item toast. The
  immediate post-withdraw screenshot retains the old count/tooltip during UI
  refresh; `final-vault-empty.png` shows0/108 after returning to the vault tab.
  The DB and removed item membership independently establish removal.
- `final-vault-state.json`: the same runtime instance moves backpack -> vault ->
  backpack. Final sanitized owned state exactly equals the pre-vault snapshot.

Custom emulator SHA256:
`1414baa4cc8188fc6c9f226f0cc9d32f72045b41c8a2ab9c379e22ed98b7ba34`.
ELF provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No diagnostic client patches were added. Raw authenticated traces and temporary
DBs remain ignored. See `notes/server-state-audit.md` and
`progress_logs/2026-09-15-server-state-audit.md` for interpretation and limits.
