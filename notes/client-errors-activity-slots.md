# Activity-slot client error states (PS3 1.24)

This note traces the upstream meanings of activity-slot states `9..38` in the
PS3 1.24 client. It covers all 120 translator-table mappings and all 114 unique
numeric error codes whose catalog source is `activity_slot_state`. The repeated
count comes from Pumpkin, Cobbler, and Frog each serving states 9, 37, and 38.

The pristine input was
`.d1/ps3-dump-update/NPUB31202/USRDIR/EBOOT.elf`, SHA-256
`e7f100b38bbaf6c23f71b390fdb103d31b427187c38dcfbd47e09c94c4a44206`.
Addresses below are native virtual addresses. The machine-readable per-code
result is `tools/data/client_error_re/activity_slots.json`.

## Translation and producer model

`0x0035dd14` reads the selected slot through `0x0033502c(domain, bank)` and
translates `slot_state - 9` through one of four tables:

| Variant | Table |
| --- | ---: |
| domain 0, startup/alternate selector | `0x012f9d24` |
| domain 0, normal selector | `0x012f9d9c` |
| domain 1, primary bank | `0x012f9e14` |
| domain 1, secondary bank | `0x012f9e8c` |

The slot manager is a three-record array with stride `0x170`; its state is at
record `+0x4e0`. `0x0033aba4` is the main dispatcher. Before running the
state-specific handler it calls the consistency checker at `0x0033a808`.
Internal states 1 through 5 advance through `0x0033a45c`, the state-2 inline
initializer at `0x0033ad54`, `0x0033a178`, `0x0033944c`, and `0x003388b8`.
States 9 and above are terminal outcomes and are not dispatched again.

An executable-wide scan of direct stores to displacement `+0x4e0`, followed by
assembly data-flow review of indirect stores through the computed field pointer
in `0x0033aba4`, covered the known slot subsystem and direct-store forms. No
producer was recovered for states 9, 10, 11, 15, or 16 in those audits. Their
table entries are real, but a name or numeric mapping is not evidence that the
values are reachable. Reachability remains unresolved; the values may be
reserved enum members, or a computed/aliased writer may remain undiscovered.

## State meanings

| State | Bounded native meaning | Principal evidence |
| ---: | --- | --- |
| 9 | Unresolved: no writer recovered in the audited slot subsystem/direct-store scan. | Writer audit; translator tables only. |
| 10 | Unresolved: no writer recovered in the audited slot subsystem/direct-store scan. | Writer audit; translator tables only. |
| 11 | Unresolved: no writer recovered in the audited slot subsystem/direct-store scan. | Writer audit; translator tables only. |
| 12 | State-1 connection-mode watchdog. The associated manager remains outside modes 4..9 until configured timeout plus optional 60-second grace expires. | `0x0033a464..0x0033a690`; switch table `0x012f47d0`; timeout config `0x00126bf4+0x00`. |
| 13 | State-1 session-reference failure. In modes 6..9, after a 36-byte activity identity mismatch, the `+0x6a40` reference cannot be resolved by either reference path. | `0x0033a590..0x0033a7e8`; `0x00ff9b44`, `0x001da908`, `0x00913d7c`. |
| 14 | Defensive state-2 connection-object initialization failure. The caller would store 14 if `0x0048dddc` returned zero, but the v1.24 implementation always returns 1, making this branch statically unreachable. | Test/store `0x0033ad64..0x0033ad74`; initializer `0x0048dddc..0x0048de34`, `li r3,1` at `0x0048de20`. |
| 15 | Unresolved: no writer recovered in the audited slot subsystem/direct-store scan. | Writer audit; translator tables only. |
| 16 | Unresolved: no writer recovered in the audited slot subsystem/direct-store scan. | Writer audit; translator tables only. |
| 17 | State-3 activity-client handle resolution timed out; slot `+0x550` remains `-1` after lazy resolution. | `0x0033a180..0x0033a450`; role-specific timeout config `0x00126bf4+0x04/+0x30`; store `0x0033a450`. |
| 18 | State-3 selected-account transport readiness timed out. Normal transport readiness and its alternate status both remain false. | `0x0033a1ec..0x0033a304`; helpers `0x002727dc`, `0x00272810`; timeout `+0x08`. |
| 19 | State-3 alternate selected-account transport status is true while normal readiness is false. This is immediate, not a timeout. | `0x0033a1ec..0x0033a220`; store `0x0033a220`. |
| 20 | State-4 setup timed out because at least one active connection/member record has internal status other than 10. | `0x00339644..0x00339794`; active-record walk `0x00906e14/0x00906e7c`; timeout `+0x0c`. |
| 21 | State-4 could not start the selected-account activity connection. Role 1 also takes this outcome when global state does not supply a valid active activity index. | `0x00339a70..0x00339c14`; `0x00273e04`; `BeginSelectedAccountActivityConnection` `0x0027382c`. |
| 22 | State-4 timed out waiting for selected-account flag `+0x128 & 0x0004`. | `0x00339c38..0x00339d88`; helper `0x002711f4`; timeout `+0x10`. |
| 23 | State-5 connection/reference coherence watchdog. The two connection references are absent, invalid, or have unequal generations. | `0x003389d0..0x00338b4c`; reference helpers `0x00ff9b44`, `0x00913e34`, `0x00913348`, `0x001da908`; timeout `+0x14`. |
| 24 | State-5 manager-mode watchdog. References are coherent, but the associated manager remains outside modes 6..9. | `0x00338b54..0x00338c78`; manager `+0x8468`; timeout `+0x18`. |
| 25 | State-5 selected-account join request submission failed. | `SendSelectedAccountJoinRequest` `0x002742dc`; zero return and store at `0x00338f80..0x00338f90`. |
| 26 | State-5 timed out with selected-account flag `0x0008` set but companion flag `0x0010` clear at `+0x128`. | `0x00338f98..0x00339078`; timeout `+0x1c`. |
| 27 | State-5 timed out waiting for selected-account byte `+0x6442` to become nonzero. | `0x00339080..0x00339348`; helper `0x00272844`; timeout `+0x20`. |
| 28 | State-5 timed out waiting for the combined activity-client readiness predicate: auxiliary global state, valid host activity state, transport readiness, `+0x6442`, and membership flag `0x0100`. | `0x00339350..0x00339434`; predicate `0x0027284c`; timeout `+0x24`. |
| 29 | The selected-account object's own readiness vtable call is false while the underlying selected-account transport is ready; this is the generic form of the state-30 split. | `0x00339080..0x00339130`; direct vtable `+0x0c`; store `0x00339130`. |
| 30 | The same object-readiness failure as state 29, with installed slot identity byte `+0x555` and either role/domain 1 or translator state below 31. | `0x003390d8..0x00339124`; store `0x00339124`. |
| 31 | Generic consistency failure before states 2..5: associated manager mode is unsupported, normally modes 0..3. | `0x0033a808..0x0033a9dc`; mode table `0x012f4830`. |
| 32 | Generic mode/activity-identity failure before states 2..5. Modes 8 or 10 fail immediately; other handled modes fail when the current 36-byte connection identity differs from slot `+0x51c` without the selected-account flag exception. | `0x0033a808..0x0033aa54`; tables `0x012f4830/0x012f4860`; identity helper `0x0011d140`. |
| 33 | Underlying selected-account transport at object `+0xdf0` is not ready while slot state is 4..8. | `0x0033aa68..0x0033aa9c`; helper `0x002727dc`. |
| 34 | In state 6, the selected-account/activity-client object's own readiness vtable slot `+0x0c` returns false. | `0x0033aaa4..0x0033ab04`. |
| 35 | In state 6, the activity client reports explicit nonzero failure detail at `+0x12c`; the detail is copied to slot `+0x4e4`. | `0x0033ab0c..0x0033ab2c`; helpers `0x00272920/0x00272934`. |
| 36 | In state 6, elapsed activity-transport time reaches configured timeout plus grace and the diagnostic gate allows reporting. | `0x0033ab34..0x0033ab60`; elapsed helper `0x00275a5c`; timeout `0x00126bf4+0x28`; Baboon live watchpoint in `progress_logs/2026-08-11-patrol-plains-oasis-server-driven.md`, run 317. |
| 37 | First late activity-client watchdog: object active byte `+0x04`, flag `+0x18`, and age since timestamp `+0x1c` beyond 120 seconds. The callback-owned flag's higher-level role remains unresolved. | `0x0033ab68..0x0033ab7c`; predicate `0x001da250`/body `0x001da258`; refresh `0x001da1d4`. |
| 38 | Second late activity-client watchdog: object active byte `+0x04`, flag `+0x20`, and age since timestamp `+0x30` beyond 120 seconds. The callback-owned flag's higher-level role remains unresolved. | `0x0033ab84..0x0033ab98`; predicate `0x001da2d8`/body `0x001da2e0`; refresh `0x001da1d4`. |

The repeated `0x001da970(..., 1)` checks on watchdog paths are diagnostic/reporting
gates. A false result suppresses the terminal-state store; it does not make the
preceding readiness or timeout predicate true.

## All four code variants

| State | Domain 0 startup | Domain 0 normal | Domain 1 primary | Domain 1 secondary |
| ---: | --- | --- | --- | --- |
| 9 | `0x01a` blackberry | `0x04d` pumpkin | `0x0be` cobbler | `0x0e5` frog |
| 10 | `0x01b` bramble | `0x04e` pomegranate | `0x0bf` cougar | `0x0e6` gazelle |
| 11 | `0x01c` breadfruit | `0x04f` persimmon | `0x0c0` cow | `0x0e7` giraffe |
| 12 | `0x01d` blackcurrant | `0x050` peanut | `0x0c1` coyote | `0x0e8` gnat |
| 13 | `0x01e` chokeberry | `0x051` plantain | `0x0c2` crab | `0x0e9` goat |
| 14 | `0x01f` cranberry | `0x052` raspberry | `0x0c3` crane | `0x0ea` goose |
| 15 | `0x020` mandrill | `0x053` crowberry | `0x0c4` snail | `0x0eb` gorilla |
| 16 | `0x021` mink | `0x054` rhubarb | `0x0c5` cricket | `0x0ec` grasshopper |
| 17 | `0x022` cloudberry | `0x055` strawberry | `0x0c6` crawfish | `0x0ed` gopher |
| 18 | `0x023` coconut | `0x056` satsuma | `0x0c7` crocodile | `0x0ee` groundhog |
| 19 | `0x024` currant | `0x057` tangerine | `0x0c8` crow | `0x0ef` hare |
| 20 | `0x025` mole | `0x058` clementine | `0x0c9` deer | `0x0f0` hawk |
| 21 | `0x026` cashew | `0x059` tamarind | `0x0ca` dog | `0x0f1` hedgehog |
| 22 | `0x027` cacao | `0x05a` tangelo | `0x0cb` dalmatian | `0x0f2` heron |
| 23 | `0x028` coffee | `0x05b` vanilla | `0x0cc` dingo | `0x0f3` herring |
| 24 | `0x029` dragonfruit | `0x05c` watermelon | `0x0cd` dinosaur | `0x0f4` hippo |
| 25 | `0x02a` oxen | `0x05d` wolfberry | `0x0ce` dolphin | `0x0f5` horse |
| 26 | `0x02b` elderberry | `0x05e` zucchini | `0x0cf` donkey | `0x0f6` hyena |
| 27 | `0x02c` fig | `0x05f` aardvark | `0x0d0` dove | `0x0f7` iguana |
| 28 | `0x02d` grape | `0x060` albatross | `0x0d1` dragonfly | `0x0f8` impala |
| 29 | `0x02e` grapefruit | `0x061` alligator | `0x0d2` duck | `0x0f9` inchworm |
| 30 | `0x02f` gooseberry | `0x062` alpaca | `0x0d3` eagle | `0x0fa` insect |
| 31 | `0x030` octopus | `0x063` anaconda | `0x0d4` earthworm | `0x0fb` jellyfish |
| 32 | `0x031` opossum | `0x064` ant | `0x0d5` earwig | `0x0fc` jackal |
| 33 | `0x032` honeydew | `0x065` anteater | `0x0d6` eel | `0x0fd` jackrabbit |
| 34 | `0x033` jasmine | `0x066` antelope | `0x0d7` egret | `0x0fe` jaguar |
| 35 | `0x034` jackfruit | `0x067` armadillo | `0x0d8` elephant | `0x0ff` kangaroo |
| 36 | `0x035` kiwi | `0x068` baboon | `0x0d9` elk | `0x100` kingfisher |
| 37 | `0x069` salamander | `0x04d` pumpkin | `0x0be` cobbler | `0x0e5` frog |
| 38 | `0x06a` rhinoceros | `0x04d` pumpkin | `0x0be` cobbler | `0x0e5` frog |

States 31 and 35 can be overridden by the session-reason path when session
category `+0x8fe8` is `0x0b` and a nonzero reason is available. The table
codes above are therefore the activity-slot fallbacks, not a claim that the
fallback always wins at runtime.

## Coverage and remaining gaps

- 30 states inspected (`9..38`).
- 120 table mappings represented, covering 114 unique error-code keys.
- 23 states have concrete producer predicates and stores.
- States 37 and 38 have exact watchdog predicates but incompletely typed flag
  ownership, so their high-level labels remain inferred.
- States 9, 10, 11, 15, and 16 have no writer recovered in the audited slot
  subsystem/direct-store scan, so reachability remains unresolved. The useful
  next proof would be a runtime watchpoint observing one of these values, a
  broader computed/aliased-store proof, or a related-build symbol/schema that
  names the enum members.

## Related special and direct world errors

The separate machine-readable results are in
`tools/data/client_error_re/activity_specials.json`.

Apple (`0x014`) is the direct domain-0 fallback for an unsupported
activity-start outcome in `0x00370020`. The activity-start-status member read at
`0x0037003c..0x00370060` selects Apple for values `1`, `3..7`, `9`, `-1`, and
values greater than `10`. The other in-range values use distinct paths: `0`
runs success reconstruction, `2` is a no-op, and `8`/`10` report `0x118`. The
bounds/default branch is `0x003700b0..0x003700bc`, the jump table is
`0x012fcfc0`, and the direct Apple report is `0x003702ac..0x003702b8`.

Apricot (`0x015`) is a direct domain-1 recovery fallback. At entry,
`0x0036f6e8..0x0036f6f0` reads goal member 0, `world-controller-goal-data`,
through `0x00340c08(0)`. After the domain-1 availability and current
goal/activity checks reach the fallback, the direct report at
`0x0036f854..0x0036f860` occurs when this member status passes `0x00340d50`.
That helper is exactly `status >= 4`, identifying a terminal/failed member
state rather than an untyped object-pointer test.

Avocado (`0x016`) has two neighboring direct producers. At
`0x0036f5d8..0x0036f62c` and `0x0036f8f4..0x0036f944`, the worker begins with
a cached activity/member identifier of `-1`, conditionally runs membership
association helper `0x0091c1e4`, and caches the identifier read by
`0x008fed94` from object `+0x408`. If it remains `-1`, the worker reports
Avocado. This is a failed activity/member identifier-resolution outcome.

Salmon (`0x075`), Sardine (`0x0e3`), and Scorpion (`0x10a`) are named members
immediately following the domain-0, domain-1 primary, and domain-1 secondary
session-error name ranges, respectively. They are absent from all three
11-entry session-reason tables used by `0x0035dd14`:

| Code | Related table | Actual translated codes for reasons `0..10` |
| --- | --- | --- |
| Salmon `0x075` | `0x012f9ca0` | `06b,06c,06c,06d,06e,06f,070,071,072,073,074` |
| Sardine `0x0e3` | `0x012f9ccc` | `0da,0db,0db,0dc,0dd,0de,0e0,0e1,0e2,0da,0df` |
| Scorpion `0x10a` | `0x012f9cf8` | `101,102,102,103,104,105,107,108,109,101,106` |

An executable-wide pristine-byte scan found no exact `li` of any of these
three codes, and the direct error-funnel audit recovered no producer. This
proves they are not outputs of the in-range session-reason translator and
leaves their trigger and reachability unresolved. It does not exclude a
computed or table-mediated use outside the audited paths. The apparent
`lis r5,0x10a` at `0x0035ffe8` constructs unrelated value `0x10a76c0`.
