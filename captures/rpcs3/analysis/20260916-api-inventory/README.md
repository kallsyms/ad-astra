# Website inventory synchronization

RPCS3 screenshots from the deployed sandbox trial, using the public RPCN
profile `RPCS3_zW1vui6EYA` and an imported Warlock.

- `vault-withdrawal-popup.png`: Cydonia-AR2 received notification immediately
  after withdrawing through the website. Baseline `999999e`.
- `imported-character-before-api-actions.png`: fresh-login weapon-slot issue,
  independent of API mutations.
- `lock-before-fix.png`: website-locked spare helmet still offered Dismantle.
- `lock-after-fix.png`: website Lock now produces the padlock and Unlock action.
- `unlock-after-fix.png`: website Unlock immediately restores Dismantle.

Lock/unlock after-images use deployed `d6aee58`. No item was dismantled. See
`progress_logs/2026-09-16-live-website-inventory.md` and
`notes/api-inventory-client-sync.md` for the protocol findings and limitations.
