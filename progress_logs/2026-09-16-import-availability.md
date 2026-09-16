# Import choices and character capacity — September 16, 2026

The Account form now loads import history and roster counts for its selected
environment through authenticated GET `/AdAstra/Import/`, using the website's
existing OAuth credential proxy. Previously imported sources are omitted, even
if the destination character has since been removed; existing per-environment
receipts remain authoritative. RPCN identity, not display name, determines which
account's capacity is shown. No game accounts are created by availability reads.
A failed read or full roster disables submission. The form refreshes when the
environment/RPCN changes and offers an explicit Refresh button.

Import had its own three-character check; ordinary creation lacked one. The
limit now lives in `createCharacterTx`, shared by both callers. PostgreSQL's
existing transaction advisory lock protects count+insert across processes;
SQLite transactions are serialized by the existing store connection policy.
Tests compete eight creation/import operations for one free slot and verify
exactly one success. Removing a character frees a slot for a different source;
an old import receipt still prevents duplication. No migration or automatic
character deletion was introduced.

Two old tests started with a seeded character and created three more. They now
start empty and still cover all three classes/loadouts/roster previews, within
the real limit. The native game deletion flow is not implemented in the current
server; enforcing capacity does not imply that deletion can be driven in-game.

Verification:

- Full Go suite and staticcheck passed.
- Focused SQLite and PostgreSQL tests passed, including concurrent last-slot
  claims, receipt persistence, and readable form feedback.
- The headless browser suite passed against disposable auth/game servers: an
  imported provider character disappears, a three-character account disables
  import, and refreshed mocked availability enables a free slot and restores
  choices in another environment. No real Bungie API or user imports were used.

All changes remain local pending the user's next push instruction.
