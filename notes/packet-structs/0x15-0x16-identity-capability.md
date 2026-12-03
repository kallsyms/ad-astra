# 0x15/0x16 Purchased Offers Refresh

The previous identity/capability name described the opaque PS3 payload. Installed
Orbis build56578 identifies the operation as the purchased-offers refresh.
The shared message IDs are request `0x15` and response `0x16`; inner request
layouts remain build-specific.

## Orbis 1.33

The ordinary client sends protobuf field2 as packed repeated uint32 offer keys
and field3 as an opaque credential. The native producer copies a capacity64
offer array. Server bounds and duplicate rejection are defensive validation
policy, not a recovered claim about native duplicate-field parsing. The live
request and codec proof are recorded in
`progress_logs/ps4-port/roi-bap-offer-refresh-contract.json`.

The authenticated main session requires independent OAuth-provider ownership
bound to its game account. Only the intersection with reported, installed-source
purchase definitions can persist. Missing keys do not revoke earlier positive
observations. Native account field14 uses a two-bit enum with bias1: raw3 decodes
to owned2. RoI maps to source slot254/runtime6029; the separate TTK offer maps
to slots249/219/220. No implication from RoI to TTK is accepted.

The native handler publishes a minimal current account resource update before
the ordinary empty `00c8` response. No/rejecting verifier still receives that
response without ownership mutation. The response callback itself does not
read account values. Actual ordered frame14 request, frame15 account update,
frame16 response and the four owned slots are preserved without credentials in
`progress_logs/ps4-port/roi-campaign-live-offer-receipt.json`. Request tracing
retains only recognized public field2 keys; field3 is never logged.

## PS3 1.24 observed shape

`0x15` is an encrypted client request with an 842-byte protobuf-like body.
`0x16` is a two-byte status response `00c8`.

Capture example from `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl`:

```text
0x15 len=842 head=0a9c034100000000000000019230000000014400080014c580...
0x16 len=2   body=00c8
```

The PS3/default server path preserves its opaque request handling and ordinary
success response. The new native parser and ownership persistence are Orbis-only.

## Binary Evidence

Ghidra current-v1.24 getters register this pair: `0x00279430` returns request
id `0x15` and has OPD slot `0x01858c70` referenced from descriptor
`0x013e9c58`; `0x00477ad0` returns response id `0x16` and has OPD slot
`0x01858c90` referenced from descriptor `0x013e9c80`. Static string search in
the ELF found title-id material such as `UP0002-BLUS31181_00`, while captured
username/platform strings are runtime material inside the protobuf-like body.
The recovered binary anchors register the pair but do not split the inner
842-byte identity/capability request beyond the top-level tagged fields.

## Legacy opaque wrapper

```go
type LegacyRefreshRequest15 struct {
    ProtoFields []ProtoField // preserve exact unknown fields and ordering.
}

type PurchasedOffersStatus16 struct {
    Status uint16 // observed 0x00c8.
}
```

Packet facts worth preserving in a builder:

| Span | Basis |
| --- | --- |
| `0x0a 0x9c 0x03 ...` prefix | All scanned `0x15` requests start with protobuf field 1, length `0x019c`, followed by a large binary identity/capability blob. |
| Duplicated identity material | `notes/bap-packet-map.md` records duplicated binary identity/capability blobs with PS3/user/build strings; captures include platform/build strings inside the 842-byte body. |
| `Status` | All scanned `0x16` responses are `00c8`; server generic status path writes it. |

PS3 inner structification remains unresolved. The native implementation does
not reinterpret or project this legacy body.
