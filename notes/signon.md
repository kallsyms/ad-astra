# SignOn response ownership

`internal/signon` is the single response builder. `NormalizeOptions` supplies a
current whole-second server clock, a four-hour default refresh and an expiry
based on that clock. Explicit times are preserved at wire precision. Explicit
`RetailRefreshSeconds` and `RootFeatureFlags` override the general refresh and
feature options; otherwise those general options supply their values. HTTP
starts a fresh clock/expiry per request, normalizes before credential issuance,
and serializes the exact expiry supplied to the issuer. Success field 5 is an
absolute expiry; optional success field 11 supplies a relative refresh interval.
Native `0x0028d9ec` prefers the interval when present, using the current client
clock plus that value. Root field 12 is the server Unix clock.

Root field 14 is the observed client IPv4 address, in network byte order. It is
not a stable configuration word. The HTTP handler uses the direct socket peer;
forwarded headers are not trusted. Missing or IPv6-only addresses omit this
optional field. Direct codec callers may supply `ObservedClientIP`. The advertised
BAP IPv4 in success field 6 has its separate, byte-swapped native convention.

Native `0x0028dbd4` constructs a 20-byte address from root field 14, stores family
4 at address offset `+0x12`, and passes it to `0x00132cb4`. That function validates
through `0x00134214` and copies it to network singleton `+0x184`. The field's
captured value `0x6b82630a` is `107.130.99.10`, the capture household's public
address. All offsets here are hexadecimal.

`internal/bapwire.DefaultTokenKeys` owns the fixed envelope material advertised
by the retail-compatible response. It returns independent byte slices. These
keys are distinct from fresh opaque login bearers and fresh per-session frame
keys. Live credential authentication does not use the historical envelope
fixture decoder `DecodeCapturedSessionLogin`; its full-key/first-16-byte MAC
compatibility remains restricted to offline/test consumers.

The remaining stable metadata has typed serialization, with these limits:

| Field | Established structure / remaining limit |
| --- | --- |
| Success 9 | Three fixed32 values at native success `+0x254/+0x258/+0x25c`, copied to session `+0x41d8/+0x41dc/+0x41e0`; downstream meaning unresolved. |
| Root 10 | Ordered repeated uint32 values; native root count `+0x634`, values `+0x638`, copied to session `+0x4578`; meaning unresolved. |
| Root 5 | Existing SiloID representation, copied then combined with a platform/activity interface value; retail bit decomposition unresolved. |
| Root 13 | `ProdRetail:500`, copied into session `+0x47cc`; do not infer root 5 bit allocations from the shared decimal 500. |
| Content wrapper 1/2 | Typed uint64 header values around the understood tagged client configuration; semantic names remain unresolved. |

Six retail-forwarded hardware runs (nine responses) agree on these metadata
values. Their common household does not establish environment independence.
The provenance basis, native calls, exact source and compact corpus are in
`progress_logs/2026-09-28-signon-cleanup.md` and
`captures/ps3/analysis/20260928-signon-cleanup/corpus.json`.

The unused account-detail matrix probe was removed. The retained account-detail
mode is diagnostic: field 5 is a byte status, while field 4's nonstandard blob
codec remains unrecovered. It is not a supported live authentication path.

## Native acceptance (September 28)

Normal RPCS3 login accepted the current response. A double-checked singleton
readback contained observed address `0xac1d1a15` (172.29.26.21) and family 4,
confirming root 14 network byte order against the actual socket peer. Persisted
login leases matched the whole-second response clock plus four hours. This is
address/lease and login acceptance, not a claim about the unresolved metadata
consumers. Compact nonsecret receipt:
`captures/rpcs3/analysis/20260928-remaining-review/signon-native.json`.
