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
| Success 9 | Optional `NetworkProfileVector`: three float32 components copied from success `+0x254/+0x258/+0x25c` to session `+0x41d8/+0x41dc/+0x41e0`, then into network profiles and telemetry. Omitted by default; no captured player vector is advertised. Coordinate system and units remain unproven. |
| Root 10 | Ordered repeated uint32 values; native root count `+0x634`, values `+0x638`, copied to session `+0x4578`, then authentication-manager array `0x01c18dd4`. Individual ID meanings remain unresolved. |
| Root 5 | SiloID, copied then ORed with a platform/activity interface value. Native `0x00340ed8` also ORs the low 12 bits of client configuration `+0x80` into the runtime value. Other retail bit allocations remain unresolved. |
| Root 13 | `ProdRetail:500`, copied into session `+0x47cc`; do not infer root 5 bit allocations from the shared decimal 500. |
| Content wrapper 1/2 | Field 1 is the uint64 `RequestToken` sent in BAP client-configuration requests `0x12`. Field 2 occupies a uint32 at session `+0x4468` and participates in network-profile cache invalidation; its meaning remains unresolved. |

Six retail-forwarded hardware runs (nine responses) agree on these metadata
values. Their common household does not establish environment independence.
The provenance basis, native calls, exact source and compact corpus are in
`progress_logs/2026-09-28-signon-cleanup.md` and
`captures/ps3/analysis/20260928-signon-cleanup/corpus.json`.

All synthetic account-detail modes and their blob generator were removed in
`b4d663e`. No diagnostic account blob or capture-derived account detail remains
in the response builder. Ordinary authentication uses the server-issued opaque
`SessionBlob` bearer in success field 4; this is a different field and remains
required for BAP credential authentication.

## October 3 semantic follow-up

Read-only Ghidra consumers establish float32 semantics for success 9:
`0x0028d9ec` uses `lfs/stfs`, `0x00340f08` retrieves the vector,
`0x0048fe18` puts it at network-profile `+0x38`, and `0x00344730` copies it into
session telemetry. A geographic position is a plausible interpretation of the
captured vector, not a recovered native semantic name. The constructor at
`0x0028ce0c` initializes the three components to zero, and absent success 9
skips their overwrite. The builder now omits this optional value unless a
caller explicitly supplies `Options.NetworkProfileVector`. October 3 native
acceptance on custom RPCS3 passed signed RPCN login, character selection and
populated Orbit with all three session components still zero. The ordinary
`0x12/0x13` configuration exchange also completed. This validates login, not
geographic matchmaking behavior. Evidence:
`captures/rpcs3/analysis/20261003-signon-semantics/native.json`.

Content header 1 is copied to session `+0x4460`; `0x0053506c` and
`0x00535290` send it unchanged in an eight-byte initial/refresh request. Native
`0x008c7f48` names packets `0x12/0x13` as client-config request/response.
`RequestToken` records this established role without guessing that it is a
clock, content hash or revision counter. Header 2's getter `0x0035af6c` feeds
change detection in `0x00490474`; its full semantics remain unknown.

Compact instruction evidence, binary hash and reproducible extraction script:
`captures/ps3/analysis/20261003-signon-semantics/`. The bounded search also
followed root 10 through the authentication manager and root 5 through runtime
silo composition. It did not recover root 10 IDs, root 13's downstream role,
or the remaining silo bit allocations. Unknown fields remain unknown rather
than receiving names based only on their captured constants.

## Native acceptance (September 28)

Normal RPCS3 login accepted the current response. A double-checked singleton
readback contained observed address `0xac1d1a15` (172.29.26.21) and family 4,
confirming root 14 network byte order against the actual socket peer. Persisted
login leases matched the whole-second response clock plus four hours. This is
address/lease and login acceptance, not a claim about the unresolved metadata
consumers. Compact nonsecret receipt:
`captures/rpcs3/analysis/20260928-remaining-review/signon-native.json`.

## Login confidentiality

Each issued SignOn bearer has independent random BAP envelope encryption and
MAC keys, stored with its expiring login record and delivered only over TLS.
Every BAP socket receives fresh transport material and a fresh envelope IV.
Authenticated handshakes never use the offline fixture keys. Upgrading an old
server requires clients with pre-upgrade login bearers to authenticate again.

Both authenticated SignOn and Demonware authentication require TLS. RPCN
tickets remain short-lived bearer credentials usable for native retries; the
stateless signature verifier is not a single-use redemption service. Account
linking has a separate signed browser challenge, described in
[ad-astra-api-and-accounts.md](ad-astra-api-and-accounts.md).
