# Startup, content, and direct transition errors (PS3 1.24)

These are native conditions outside the activity-slot and controller-predicate
families. The machine-readable annotations are in
`tools/data/client_error_re/direct.json`. Addresses and table entries were
checked against the pristine 1.24 ELF identified in `client-error-codes.md`.
A condition can be proven even when its higher-level subsystem name remains
unknown; the annotation describes that boundary explicitly.

## Content configuration

The client contains a diagnostic string table at `0x013c47c0`, indexed by the
configuration-download result. Getter `0x00c651b4` reads the result at manager
`0x01c19358+0x48`; `0x00c651c8` returns the corresponding diagnostic string.
The controller translates it at `0x00364b94..0x00364bf4`:

| Download result | Diagnostic meaning | Error |
| ---: | --- | --- |
| 0 | Bad account state | Nightingale `0x07c` |
| 1 | Decode failure | Nightingale `0x07c` |
| 2 | Download failure | Nightingale `0x07c` |
| 3 | Duplicate offer keys | Nightingale `0x07c` |
| 4 | GUID mismatch | Turkey `0x07f` |
| 5 | Insufficient download size | Nightingale `0x07c` |
| 6 | Signature failure | Turtle `0x080` |
| 7 | URL not provided | Termite `0x07d` |
| 8 | Bad URL / HTTP 404 | Toad `0x07e` |

`-1` is not an error in the normal result-poll branch. Other result values fall
back to Nightingale. A separate post-dialog result failure also selects
Nightingale at `0x00368cb0`. Thus its name alone does not identify a download
transport failure. These meanings come from native diagnostic strings, not
from generic troubleshooting advice in the dialogs.

## Content installation and profile validation

`0x00365240` polls installation status through `0x00c2a068`. Status 1 selects a
detail from `0x00c2a078`, then dispatches through `0x012fabc0`:

| Detail | Error | UI category |
| --- | --- | --- |
| 1 | Oyster `0x07b` | Required gameplay-update download |
| 2 | Bonobo `0x082` | Unreadable game content |
| 3, 26..46, 48 | Boar `0x081` | Missing/damaged expansion content |
| 4..23, 47 | Wasp `0x083` | Installation failure |
| 0, 24, 25, outside 0..48 | `-1` | No more specific code supplied |

Individual installation detail enum names are not recovered. Bonobo also has
a direct content-read failure path at `0x00364dec`. Content processing can emit
`0x111` when required free space is nonzero (`0x00364e4c`) and the unnamed
`0x112` for a failed content-entry validation (`0x00364d24`). Lychee `0x038`
is a terminal content-operation result 6; result 5 is success.

Separate profile predicates reject a guest profile (`0x08d`, `0x00367788`),
parental-control restriction (`0x08c`, `0x003679c8`), or lack of multiplayer
access (`0x08b`, `0x003679e8`). Declining the license agreement selects `0x0a4`
at `0x00365bec`; accepting it returns normally to world-controller stage 8.
Camel `0x08e` follows a completed installed-content lookup with no usable
result (`0x00365b1c`).

## Direct world transitions

The central transition function has two wrappers:

- `0x00356494`: `(stage)` supplies error 0 and null diagnostic argument.
- `0x003564bc`: `(stage, error)` supplies a null diagnostic argument.

The wrapper return addresses are not new error producers. Trace their callers
when distinguishing two branches that share a numeric code.

The primary departure/reset synchronization records its error at context
`+0x52c`. `0x0036a818` selects Quail `0x03c` when it cannot obtain the primary
session, and Rabbit `0x03d` after waiting 10000 timer units. The same routine
collects peer failure reasons, converting Panther `0x045` to the generic
fireteam-network dialog `0x03e`. The later reset watchdog uses Viper `0x03f`
when its configured deadline expires (`0x0036b378`). These are different
failure points in the departure process.

Blueberry `0x019` is a primary activity-start fallback when the shared
activity/session translator supplies no more specific reason
(`0x0036d2a8..0x0036d2e0`). Lemon `0x036` means the enabled startup failure mask
intersects the low 20 reported failure bits (`0x0036d0d0..0x0036d0fc`); the
individual bit meanings remain unresolved.

The activity-requirement dialog `0x118` has at least two writers. One compares
a session value at `+0x1c50` with a virtual-result field at `+0xa4` and rejects
when the former is smaller (`0x0036fa64..0x0036faa0`). Activity-start outcomes
8 and 10 also select it through `0x00370028`; other failure outcomes in that
switch select Apple. The requirement value's semantic name is still unknown.

Codes 0..15 and `0x119` are explicitly classified as ordinary/internal reasons
by the transition consumer (`0x00371214..0x00371238`). Their individual reason
names remain unknown. A default-predicate table can contain one of these
values without turning it into a player-facing network error.

## Unresolved entries and false matches

Some shipped dialog slots have no recovered producer in the audited paths.
An immediate-value search is useful for finding candidates, but cannot prove
reachability or semantic identity. For example, constants `0x97`, `0x99`,
`0xa1`, and `0xa2` around `0x004777d4..0x004778fc` occur among serialization
methods and must not be treated as error producers without tracing their
consumers. Constants `0x115..0x117` at `0x00d80ab8..0x00d80b0c` are assertion
source-line arguments, not the Meerkat/Monarch error categories.

The catalog's explicit unresolved entries preserve the UI category where
available and identify the missing producer evidence. They are not classified
as definitely unused merely because the audited functions do not emit them.
