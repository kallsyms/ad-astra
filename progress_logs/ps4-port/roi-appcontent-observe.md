# 2026-12-01 native AppContent enumeration observer

One native read-only diagnostics trial reused the preceding level-40 Hunter,
profile, private provider grant and game/server binaries on epyc2. The provider
still contained the single active unified `DESTINYRISEIRON1` row for UID 1,
`CUSA00219`, service 0. No add-on, license, key, payload, cache or game progression
was changed in this trial.

The emulator's existing enumeration log only said `called`. A separate observer
binary adds public initialization, argument, return and returned-row logging.
The [scoped patch](roi-appcontent-observe.patch) preserves the original conditions,
output writes and return values, and never logs key buffers. The
[provenance record](roi-appcontent-observe-provenance.json) identifies its source,
baseline and observer hashes. Both observer and restoration builds succeeded
remotely. The original source/default emulator were restored to their exact
prior hashes before the observer was launched; the pre-existing renderer edits
were preserved.

## Measured results before King

`sceAppContentInitialize` ran once, with SDK `01700081`, and returned success
`00000000`. Its actual local registry remained empty after loading both declared
services: service 0 `UP0002-CUSA00219_00` and service 1 `UP0002-CUSA05042_00`.

Five enumeration calls occurred in this boot before ordinary King tooltip
hover. Every call had a valid hit-count pointer, initialized state, registry
count zero, return code **00000000**, a written hit count of **0**, and **0**
returned rows. No public labels or download/install statuses were returned.

| Call | Requested service | List capacity | List pointer present | Guest return PC |
| --- | ---: | ---: | --- | --- |
| 1 | 0 | 0 | no | 004bc0f7 |
| 2 | 0 | 0 | no | 004bbea8 |
| 3 | 0 | 0 | yes | 004bbed8 |
| 4 | 0 | 0 | no | 004bc0f7 |
| 5 | 0 | 0 | no | 004bc0f7 |

The third call supplied a list pointer with zero capacity, so the unchanged API
took its count-only path and wrote no row. Counts from earlier boots are not a
fixed API call schedule. These PCs are measured in build 56578's guest image;
the catalog worker independently joined them to the installed ELF imports.

There were zero `sceAppContentGetAddcontInfo`, `sceAppContentGetEntitlementKey`
and `sceAppContentAddcontMount` calls by the capture boundary. This establishes
an empty recognized local add-on/license registry, rather than an initialization
or parameter error. The provider's active row did not populate that registry.
The earlier `E0000001`/`E0000002` references are local offer-key observations;
they were not measured returned AppContent labels and must not be interpreted
as such.

The intended Hunter reached orbit and ordinary Director navigation hovered
King. Its [actual tooltip](roi-appcontent-observe-king.png) still said **Requires
Rise of Iron**, with Cross **More Info**. The last real native state remained
`setup:orbit`; no activity was launched. The [decoded capture](roi-appcontent-observe.json)
and [public-only log](roi-appcontent-observe.txt) retain each return and source
line without credentials or key data. Bulk logs remain private on the lab.

## Teardown and boundary

The observer client/game server and the copied provider/catalog are stopped;
the original shared services remain stopped. Original source and default
emulator hashes were verified again after teardown. No debugger or assist is
active.

This trial does not establish ordinary installed Rise of Iron add-on content or
a usable key. It establishes that this exact installation supplies no recognized
AppContent rows despite the positive private-provider grant. A separately
authorized metadata-only sandbox trial, if performed, is a distinct experiment
and cannot be presented as content supplied by this installation.

The later [metadata-only observer](roi-appcontent-metadata.md) was explicitly
authorized as a separate sandbox experiment. It returned status 4, mounted the
metadata directory, and reached an actual `offer_key.txt` ENOENT. That observation
does not change this empty-registry baseline or supply any license/key payload.
