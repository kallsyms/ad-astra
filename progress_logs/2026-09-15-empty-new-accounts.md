# Empty accounts for new players — September 15, 2026

Reviewed signed SignOn account creation (`rpcnAccountTx`/`IssueLogin`), BAP
session account binding, roster/account-snapshot projection, demo seeding and
Bungie import. Verified identities already create only an account record; they
do not clone the local demo account or its characters. Both roster carriers are
projected from the authenticated account's scoped database view.

The remaining footgun was implicit demo initialization: CLI and application
configuration defaulted to `tower-solo-gold`, and database `Open` treated every
seed string other than `none` (including empty strings and typos) as a demo.
Changed all defaults to empty/schema-only (`none`). Demo names remain explicit
opt-ins; unknown names fail before opening/mutating a database. Existing created
and imported characters are preserved; this is not a data-removal migration.

Read-only inspection of the running public VM confirmed sandbox uses signed
RPCN auth and `-seed none`. Its PostgreSQL database contains one account, zero
characters and no `local-account`. The checked-in live and sandbox Compose
services both explicitly select `none`; live remains disabled. No production
configuration or data mutation was needed.

Validation:
- Full Go test suite and staticcheck passed.
- New SQLite/PostgreSQL tests cover empty/default startup, no account/character
  seed, repeat login, display-name collision with demo User_1, and isolation
  from an explicitly seeded demo database.
- The same tests explicitly import a Bungie character, reopen with default
  settings, log in again, and verify exactly the imported character remains;
  a second new user still has no characters or items.
- Existing authenticated BAP roster/bootstrap test now runs both with an empty
  database and with foreign demo characters present. Both the generated roster
  and later account snapshot have zero character keys for the new user.
- Existing import fidelity/persistence tests passed on PostgreSQL as well.

This task did not rerun RPCS3. The public empty-account character-creation screen
was already verified in `progress_logs/2026-09-15-public-sandbox-login.md`; this
change hardens default startup and adds automated coverage of the same account
and wire paths. No emulator/client patches were changed.
