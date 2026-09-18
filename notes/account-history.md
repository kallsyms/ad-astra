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
That asset records capture/frame provenance and payload hashes. Existing demo,
real and imported accounts receive no automatic history migration. Changing a
seed or reopening cannot reassert previously cleared flags.

June08 bootstrap118 has92 raw3 entries, raw2 at2301/2302, and2466 raw1 entries.
June16 Amanda1280 independently sets account378/1981 to3, while its selected
character history changes154. These arrays must not be conflated.

The previous account sanitizer omitted all fields>=7, including field10. This
was a missing-state bug; restoring account history is not yet proof that the
grey Earth Director nodes are fixed. Another concrete candidate is account
field14's256-entry two-bit array, which matches the account-offer source scope.
Its June08 values are3 at14/15/16/221 and2 elsewhere; consumers and ownership
must be established before adding that separate state.
