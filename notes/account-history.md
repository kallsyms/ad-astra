# Account history ownership

Account investment schema808018c7 field10 is a2560-entry array of optional
two-bit values, distinct from selected-character2048-entry history. Preserve
raw values0..3: native records include2, so this is not a Boolean list.

`account_history` durably stores the full source array per account. Reads and
trusted server updates require a scoped account store. Account bootstrap and
sparse field10 updates project that stored state; they never borrow history
from the outgoing capture fixture. The client settings path cannot modify it.
Database copy preserves the table. Missing history currently projects raw0 as
unknown server knowledge; eligibility behavior for fresh accounts remains
unverified.

Fresh explicit demo database seeds initialize history from the complete native
bootstrap scalar arrays in `v2/internal/investment/demo_account_history.json`.
That asset records capture/frame provenance and payload hashes. Game-schema
migration8 also fills missing history, offers and character native values for
legacy explicit demos whose earlier inventory migration omitted them. It never
replaces a present native-values key or account row, including explicit null,
empty or zero values. Changing a seed or reopening cannot reassert cleared data
after this one-time migration.

Legacy eligibility requires appearance source `titan-light8`, no `created_by`
provenance and no character/account import receipt. Missing `guardian_intro`
selects the old tower demo; a present flag must be Boolean. Account baselines
require exactly one character, because multiple or mixed characters cannot
establish which seed the account owned. Eligible demo characters on such
accounts can still receive their own missing native values. Real, created and
imported accounts receive no inferred baseline. Inventory, character history,
progression counters and earned receipts remain owned state.

June08 bootstrap118 has92 raw3 entries, raw2 at2301/2302, and2466 raw1 entries.
June16 Amanda1280 independently sets account378/1981 to3, while its selected
character history changes154. These arrays must not be conflated.

The previous account sanitizer omitted all fields>=7, including field10. This
was a missing-state bug; restoring account history is not yet proof that the
grey Earth Director nodes are fixed. Another concrete candidate is account
field14's256-entry two-bit array, which matches the account-offer source scope.
See the separate stored offer state below; live eligibility and timestamp
handling still require validation.

## Account offer state

`account_offers` separately persists256 raw two-bit values. The active package
source table has253 entries. The exact tower and guardian bootstrap arrays
both contain3 at indices14/15/16/221 and2 elsewhere. Package/public joins:

| Index | Public hash | Runtime | Manifest label |
| --- | --- | --- | --- |
|14|428899ae|0344|PlayStation®|
|15|af32cee7|0345|Online Enabled Account|
|16|276016ec|0346|Full Purchase|
|221|78e1f4b0|0a6e|No display name|

The package source table is row80a5f249, second table at49d0; the display
labels come from `DestinyUnlockFlagDefinition`. Index221/runtime0a6e is also
consumed by Director child-group80a5f256 child80a5e24b. This is evidence of a
server account cache feeding the merged unlock source. The earlier local-only
source claim is corrected by the resource-manager trace in
`progress_logs/account-offers-20260917-evidence/README.md`. It does not prove
that these values alone establish every platform eligibility condition.

`AccountOffers` and `UpdateAccountOffers` require an account-scoped store.
Updates are trusted server operations; no generated request, client setting,
HTTP endpoint or level rule grants them. Fresh explicit demo databases get
the complete native arrays from `demo_account_offers.json`. The one-time legacy
explicit-demo migration follows the same eligibility and missing-row rules
above. Real/imported accounts receive no inferred entitlement initialization
or repair.
Absent stored knowledge omits field14. Packed0 decodes to signed enum-1;
its validity as unknown state is not established. The first trusted update
requires all256 entries; later updates may be partial. Fresh-account Director
eligibility remains unverified.

Full account snapshots and existing field14 deltas project the stored array.
Its optional field14.0 timestamp is omitted: neither captured time nor an
unproven current-time replacement is supplied. Each field14.1 array element
has a presence bit; the array itself does not. All other unsupported ancillary
account fields remain omitted. Live trials must distinguish the stored-array
behavior from a diagnostic that preserves the complete captured field14.
