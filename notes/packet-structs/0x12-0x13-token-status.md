# 0x12/0x13 Client Configuration

## Observed Shape

`0x12` is an encrypted client request with an eight-byte payload. `0x13` is a
13-byte response combining a status word and protobuf-like tagged fields.

Example from `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl`:

```text
0x12 request: 004c5486fb7e3c00
0x13 status:  00c80880f8f8dbef9095261000
```

The response after `00c8` decodes as:

```text
field 1 varint = request token
field 2 varint = 0
```

## Binary Evidence

Ghidra current-v1.24 getters register this pair: `0x00080c30` returns request
id `0x12` and has OPD slot `0x01858c28` referenced from descriptor
`0x013e9c08`; `0x000846c8` returns response id `0x13` and has OPD slot
`0x01858c48` referenced from descriptor `0x013e9c30`. The binary registration
proves the packet ids; the eight-byte request and protobuf-like response field
split comes from captures and the packet map.

October 3 native follow-up: the packet-name switch at `0x008c7f48` labels
`0x12` as `c->b_client_config_request` and `0x13` as
`c->b_client_config_response`. SignOn content-envelope field 1 supplies the
request token through session `+0x4460`; `0x0053506c` sends the initial request
and `0x00535290` repeats it on a timer. The token's internal interpretation and
response field 2 remain unknown. See [SignOn ownership](../signon.md).

## Observed layout

```go
type ClientConfigRequest12 struct {
    Token uint64 // offset 0x00, varint-encoded into 0x13.
}

type ClientConfigResponse13 struct {
    Status uint16 // offset 0x00, observed 0x00c8.
    Token  uint64 // protobuf field 1, varint.
    Value2 uint32 // protobuf field 2, observed 0.
}
```

Field evidence:

| Field | Basis |
| --- | --- |
| `Token` request | Capture scan shows all `0x12` payloads are eight bytes. |
| `Token` response | `notes/bap-packet-map.md` records `0x13` as `00c8` plus protobuf-like `field 1 = token`; sample `08 80 f8 f8 db ef 90 95 26` is the varint encoding of `0x004c5486fb7e3c00`. |
| `Value2` | The response tail `10 00` is protobuf field 2 varint zero in all scanned examples. |

The serving builder is `BuildClientConfigResponse13`; it preserves the observed
status/token/zero response. This is not a general configuration-update service.
