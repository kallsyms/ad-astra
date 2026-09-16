# Inventory website — September 16, 2026

Implemented a DIM-style inventory manager within the account website's existing
navy/gold design. Character columns precede Vault; inventory-slot rows align;
equipped slots are distinct drop targets. Search dims nonmatches. Item dialogs
provide keyboard/touch movement, equip and lock controls. All item actions use
the current private-server database through authenticated game APIs.

Registration routes to Account, later password logins to Inventory. Both pages
share the top navigation and sign-out form. Existing OAuth return-to-consent
behavior is preserved.

## Implementation findings

- The existing API supported vault transfers but a character-to-character move
  would have required two independently committed transfers. Added an atomic
  game API operation with optional destination equip. Equipped-source moves
  select a valid spare; per-candidate savepoints preserve exotic/class/level
  checks, and destination failures roll the entire move back.
- Web mutations use the signed-in session's CSRF token. Environment bearer
  tokens remain server-side in encrypted session storage. The proxy allowlist
  exposes only snapshot, move/equip and lock operations; game ownership checks
  still run. Snapshot membership ownership is resolved from signed RPCN links.
- Added icon paths and type names to the existing PS3-compatible item catalog.
  Regeneration retained all 6,489 existing definitions unchanged except those
  two additional fields. The existing catalog's exact manifest and kind-table
  hashes were matched before regeneration.
- Checked DIM's D1 sources for manifest image handling and Light calculation.
  The UI uses Bungie's actual `/common/` image URLs, scoped by CSP, with text
  fallbacks. No DIM UI/source was copied into the implementation.
- Found API equipping did not recalculate the character's stored Light. Added
  D1's weighted equipped-gear calculation to API projections and equipment
  transactions (weapons 6, main armor 5, other contributing gear 4, excluding
  missing slots, capped at 335). Header totals therefore follow item changes.
- Current attributes beyond Light are still unsupported by the server; stale
  Bungie-time Intellect/Discipline/Strength totals remain omitted. Headers show
  race, class, level, equipped Light, XP and Grimoire.

## Verification

- Local focused Go tests and race tests passed for accountservice, destinyapi
  and db. Node tests cover filtering, slot restrictions, postmaster/vault
  separation, 64-bit item IDs and image URL handling.
- Full server Go suite and staticcheck v0.8.1 passed on a3950x. Staticcheck's
  first pass caught numeric HTTP error statuses; replaced them with constants.
- PostgreSQL 17 trials passed for new inventory/first-login tests and existing
  API transfer coverage. The disposable test container was removed afterward.
- Headless Chromium used disposable real auth/game servers and seeded SQLite
  databases through `TestInventoryBrowserFixture`. Browser trial covered new
  registration landing on Account, subsequent sign-in landing on Inventory,
  three character headers plus Vault, real icons, search dimming, drag to Vault,
  drag to another character, equip, lock, reload persistence, moving equipped
  gear with automatic replacement, mobile horizontal layout, and Account nav.
- Browser trials passed with real Bungie icons and `--offline-icons` (the CI
  variant). Desktop/mobile screenshots were visually reviewed. Added this
  suite plus Node tests to GitHub CI before image publishing.
- Browser plugin discovery found no connected browser. The integration test
  instead launched a separate headless Chromium on a3950x. Playwright's browser
  downloader timed out; fetching its exact published headless-shell ZIP with
  curl succeeded. No change was made to application CSP to accommodate tests;
  replaced a test wait expression that used CSP-blocked eval with image decode.
- OpenAPI validation, formatting and whitespace checks passed. Both game
  inventory endpoints are documented in the downloadable spec and HTML page.

Reusable instructions and current behavior are in `notes/account-inventory.md`
and `tools/README.md`. Local test accounts/services are disposable; this pass
did not modify production game/account data, push, or deploy.
