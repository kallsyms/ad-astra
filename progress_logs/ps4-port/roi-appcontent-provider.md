# 2026-12-01 provider-backed entitlement SDK observation

This explicitly authorized private sandbox trial used the access worker's generic
opt-in AppContent integration and a configuration generated from the audited
active local provider grant. Its public purchase identifier came from the
[native 1.33 ownership contract](roi-native-ownership-contract.json). The
representation is local emulation data, not a recovered retail entitlement key
or Store license. No game ownership check, return value, license, payload or
game cache was patched. The preceding
[Installed metadata trial](roi-appcontent-metadata.md) remains a separate negative.

The fresh `roi-appcontent-provider` profile copied the empty-registry observer
profile, with `General.addon_install_dir` still empty. Its only opt-in addition
was a mode-0600 `local_entitlements.json`, generated from the retained active
`DESTINYRISEIRON1` grant. The same level-40 Hunter, rank, equipment and stored
talents were retained. The game server was still the native-abilities build
`9b94b1484ca62002b2ce09ff7944581c919436f5cb813d6c9f1b409fc555eb7b`.

The [observer patch](roi-appcontent-provider.patch) adds public enumeration,
key-call/result and mount/open logging to the received generic integration;
it preserves that integration's loader and mount guard. No SDK key buffer or
file contents are logged. The separate observer binary has SHA-256
`c5b1a43c8189f451c68cd357b72359604854577c31ef5953cda4f5837cea6af5`.
The received integration source/header and default emulator were restored before
launch; [provenance](roi-appcontent-provider-provenance.json) records their hashes.

## Actual native result

Eight `sceAppContentGetAddcontInfoList` calls all requested service **0**, returned
**00000000**, and wrote hit count **1**. Four count-only calls returned no array
rows; four fetches returned exactly **DESTINYRISEIRON1**, status **0 / NoExtraData**.
Three ordinary `sceAppContentGetEntitlementKey` calls returned **00000000**.
There were no mount or add-on file-open calls in this branch.

| Native phase | List calls | GetEntitlementKey calls |
| --- | --- | --- |
| `bootflow:enumerate_content_rights` | 1 count, 2 fetch | 1 |
| `bootflow:content_check` | 3 count, 4 fetch, 5 count, 6 fetch | 2 |
| `bootflow:prepare_for_orbit` | 7 count, 8 fetch | 3 |

The unchanged client printed its public ownership result twice, before and
after sign-in: `recording locally determined offer key 0xE010002E`. A guarded
read-only snapshot at **17:57:54.592098 UTC** found authority state **2** and the
three local public offer keys `E010002E`, `E0000002`, `E0000001`. This array holds
offer identifiers, not the separate investment unlock flags. Flag 6029's actual
evaluation was not sampled.

Despite that SDK success, the [King tooltip](roi-appcontent-provider-king.png)
still showed **Requires Rise of Iron / More Info**. Ordinary Cross opened
[Destiny – The Collection, Purchase / Enter Code](roi-appcontent-provider-king-cross.png).
No Launch button or King activity admission occurred. The final real native
state was **setup:orbit**, with only the main BAP connection.

The trace records C0015 at **17:51:36.597953 UTC**, followed by S0016 at
**17:51:36.598128 UTC**. The response was only **2 bytes**. Subsequent server
inspection identified that this server path discarded the client's purchased
offer list; the SDK result therefore did not establish account investment flag
6029. A corrected server is a separate required trial. The console lacks
per-line wall-clock timestamps, so its native phase/source-line ordering is
preserved separately from exact BAP times.

The [decoded result](roi-appcontent-provider.json) and
[public-only log](roi-appcontent-provider.txt) preserve the call results, phase
ordering, last native state and final private source-log hash. Full images and
logs remain private on the lab; the proof images are lossless crops with source
and crop hashes in the provenance file.

## Stopped boundary

The client, game server and both copied provider/catalog services were stopped.
Original shared services remained stopped. There was no active assist or
debugger and no character progression was claimed. At the coordinator's request,
the exact copied profile and opt-in were retained unchanged for the corrected
server comparison; this supersedes the usual immediate opt-in removal. The
received generic integration remains the default source/binary baseline, with
the logging overlay confined to the separate observer executable.
