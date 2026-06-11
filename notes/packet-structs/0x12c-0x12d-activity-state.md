# 0x12c/0x12d Activity State

## Wire Shapes

Tracked captures show client `0x12c` reports with 40-byte payloads and server
`0x12d` activity-state payloads with 116-byte payloads. The current replay
server also has older synthetic direct `0x12d` builders that emit 0x74-byte
mode-4 payloads and 0x80-byte mode-16 payloads; those synthetic builders are
separate from the captured 116-byte endpoint-bearing form.

## Captured 40-Byte Client Report

```go
type DemonwareSockAddr struct {
    IP     [4]byte // IPv4 bytes.
    PortLE uint16  // little-endian; 020c encodes port 3074.
}

type ActivityStateReport40 struct {
    Marker          uint16            // offset 0x00, observed 0x0024.
    PrivateEndpoint DemonwareSockAddr // offset 0x02.
    EndpointMask    [12]byte          // offset 0x08, observed 00ff00ff000000ff00ff0000.
    PublicEndpoint  DemonwareSockAddr // offset 0x14.
    OpaqueTail      [14]byte          // offset 0x1a.
}
```

Observed examples:

| Capture | Direction | Context | Payload evidence |
| --- | --- | ---: | --- |
| `captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl`, frame order `716` | client `0x12c` | `38` | `0024 c0a80066020c 00ff00ff000000ff00ff0000 aa505f07020c 280dfcf836cd0200000000000002` |
| `captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl`, frame order `716` | client `0x12c` | `39` | `0024 c0a80107020c ... a10ad680020c ac97e020cfc0fe6dac97e0200000000000002` |
| `captures/ps3/traffic/20260529-001245/decrypted/decrypted_bap.jsonl`, frame order `11712` | client `0x12c` | `139` | `0024 c0a81208020c ... b06b1a3e020c 00248df694270200000000000002` |
| `captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl`, frame order `3541` | client `0x12c` | `80` | `0024 c0a8019b020c ... 4778134c020c f8d0ac8343a30200000000000002` |

Field evidence:

| Field | Evidence |
| --- | --- |
| `Marker` | Every observed `0x12c` report above starts with `0024`; the server's captured `0x12d` validator also requires `0x0024` at the embedded report offset `0x18` (`internal/bap/replay.go:10207`). |
| `PrivateEndpoint` | The first endpoint occupies six bytes immediately after the marker. `DemonwareSockAddrForEndpoint` builds this wire form as four IPv4 bytes plus a little-endian port (`internal/bap/replay.go:10281`). |
| `EndpointMask` | The 12-byte span after the first endpoint is stable in all observed `0x12c` reports and is required verbatim by `looksLikeCapturedActivityStatePeerPayload` for captured server pushes (`internal/bap/replay.go:10214`). |
| `PublicEndpoint` | The second six-byte endpoint follows the mask. `rewriteCaptureReplayActivityStatePeerUDPEndpoint` treats the corresponding server-push offsets as a second socket endpoint and rewrites all six bytes (`internal/bap/replay.go:10191`). |
| `OpaqueTail` | The final 14 bytes are copied as an uninterpreted chunk in the proposed struct. In captured `0x12d` payloads, the entire `0x12c` report shape appears embedded at server payload offset `0x18:0x40`. |

## Captured 116-Byte Server Activity State

```go
type CapturedActivityState116 struct {
    OpaquePrefix [0x18]byte         // offset 0x00.
    Report       ActivityStateReport40 // offset 0x18.
    OpaqueMiddle [0x28]byte         // offset 0x40.
    TailMarker   uint32             // offset 0x68, observed 0x0c020004.
    WorldIP      [4]byte            // offset 0x6c.
    WorldToken   uint32             // offset 0x70.
}

func (p *CapturedActivityState116) RewriteWorldEndpoint(addr DemonwareSockAddr) {
    p.Report.PrivateEndpoint = addr
    p.Report.PublicEndpoint = addr
    p.WorldIP = addr.IP
}
```

Observed examples:

| Capture | Direction | Context | Endpoint fields |
| --- | --- | ---: | --- |
| `captures/ps3/traffic/20260529-001245/decrypted/decrypted_bap.jsonl`, frame order `7345` | server `0x12d` | `46` | `0x18=0024`, `0x1a=c0a81208020c`, `0x2c=b06b1a3e020c`, `0x68=0c020004`, `0x6c=03edf6cd`, token `50caaa8d` |
| `captures/ps3/traffic/20260529-001245/decrypted/decrypted_bap.jsonl`, frame order `11717` | server `0x12d` | `68` | same endpoint pair, `0x6c=03edf6cd`, token `fc6c8d16` |
| `captures/ps3/traffic/20260529-001245/decrypted/decrypted_bap.jsonl`, frame order `15949` | server `0x12d` | `79` | same endpoint pair, `0x6c=03edf6cd`, token `bef7ded7` |
| `captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl`, frame order `723` | server `0x12d` | `22` | `0x1a=c0a80107020c`, `0x2c=a10ad680020c`, `0x6c=03edf6cd`, token `aae1b8b0` |
| `captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl`, frame order `724` | server `0x12d` | `23` | `0x1a=c0a80066020c`, `0x2c=aa505f07020c`, `0x6c=03edf6cd`, token `004f9952` |
| `captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl`, frame order `3554` | server `0x12d` | `49` | `0x1a=c0a8019b020c`, `0x2c=4778134c020c`, `0x6c=03edf6cd`, token `faa55391` |

Field evidence:

| Field | Evidence |
| --- | --- |
| `OpaquePrefix` | Captured server payloads have 24 bytes before the embedded `0x0024` report marker. The direct-`0x12d` runtime marker records payload word `0x00`, but current server code does not interpret this prefix (`tools/patch_eboot.py:2760`). |
| `Report` | `looksLikeCapturedActivityStatePeerPayload` validates captured payload length `0x74`, report marker at `0x18:0x1a`, endpoint mask at `0x20:0x2c`, and tail marker at `0x68:0x6c` (`internal/bap/replay.go:10207`). The `0x12d` examples above place the complete `ActivityStateReport40` at `0x18:0x40`. |
| `Report.PrivateEndpoint` | `rewriteCaptureReplayActivityStatePeerUDPEndpoint` rewrites bytes `0x1a:0x20`; tests assert captured private endpoint `c0a81208020c` is removed and replaced (`internal/bap/replay.go:10191`, `internal/bap/replay_test.go:112`). |
| `Report.PublicEndpoint` | The same rewriter changes bytes `0x2c:0x32`; tests assert captured public endpoint `b06b1a3e020c` is removed and replaced (`internal/bap/replay.go:10192`, `internal/bap/replay_test.go:121`). |
| `OpaqueMiddle` | The direct-`0x12d` runtime marker records payload words at offsets `0x40`, `0x50`, and `0x58`, proving the client handler reads inside this span, but current captures and server code do not split it further (`tools/patch_eboot.py:2760`). |
| `TailMarker` | `looksLikeCapturedActivityStatePeerPayload` requires bytes `0x68:0x6c` to equal `0c020004` (`internal/bap/replay.go:10217`). The direct handler marker also records payload word `0x68` (`tools/patch_eboot.py:2766`). |
| `WorldIP` | `rewriteCaptureReplayActivityStatePeerUDPEndpoint` rewrites bytes `0x6c:0x70` to either zero or the configured IPv4 address (`internal/bap/replay.go:10193`). Tests assert the captured IP `03edf6cd` is removed (`internal/bap/replay_test.go:124`). |
| `WorldToken` | Network notes correlate the four bytes after the rewritten world IP with the first bytes of 78-byte UDP packets: token `50caaa8d` after the first rewritten frame and token `bef7ded7` in a later repeating stream (`notes/network-observations.md:219`). The struct names this as token material but leaves its cryptographic/session semantics opaque. |
| Binary handler | Runtime/Ghidra marker definitions identify the direct `0x12d` handler entry at `0x0051ca78`/instrumented instruction `0x0051ca88`, record-update return at `0x0051cb40`, and final result at `0x0051cb84` (`tools/rpcs3_rsp_probe.py:10296`, `tools/patch_eboot.py:2826`). The entry marker records payload words at offsets `0x00`, `0x10`, `0x40`, `0x50`, `0x58`, `0x68`, `0x6c`, and `0x7c`, matching the chunk boundaries above (`tools/patch_eboot.py:2760`). |
| Builder path | Ghidra MCP decompilation of `FUN_003050dc` shows the activity-state builder path uses activity slot/session data, resolves `PRIVATE`/`CURRENT` string labels, and calls `FUN_00257688` with payload-related arguments. The marker set instruments builder entry `0x003050dc` and exit `0x003052b8` and records payload words/halfwords at offsets `0x00`, `0x04`, `0x08`, `0x0c`, `0x58`, `0x5a`, `0x5c`, and `0x5e` (`tools/patch_eboot.py:2624`). |

## Synthetic Mode Builders

The synthetic builders are direct `0x12d` payload generators used by historical
bootstrap/probe push modes. They are not equivalent to captured endpoint-bearing
payloads because they omit the captured endpoint mask and `0x0c020004` tail
marker checked by `looksLikeCapturedActivityStatePeerPayload`.

```go
func BuildActivityStateMode4() []byte {
    payload := make([]byte, 0x74)
    binary.BigEndian.PutUint16(payload[0x18:0x1a], 0x24)
    binary.BigEndian.PutUint16(payload[0x6a:0x6c], 4)
    return payload
}

func BuildActivityStateMode16() []byte {
    payload := make([]byte, 0x80)
    copy(payload[0:0x10], []byte("d1-local-12d-key"))
    binary.BigEndian.PutUint64(payload[0x10:0x18], 1)
    binary.BigEndian.PutUint16(payload[0x18:0x1a], 0x24)
    copy(payload[0x1a:0x3e], []byte("d1-local-selected-activity-key-0001"))
    binary.BigEndian.PutUint64(payload[0x50:0x58], 1)
    binary.BigEndian.PutUint64(payload[0x58:0x60], 1)
    binary.BigEndian.PutUint16(payload[0x68:0x6a], 0)
    binary.BigEndian.PutUint16(payload[0x6a:0x6c], 0x10)
    binary.BigEndian.PutUint16(payload[0x6c:0x6e], 1)
    binary.BigEndian.PutUint16(payload[0x6e:0x70], 0)
    binary.BigEndian.PutUint32(payload[0x78:0x7c], 1)
    binary.BigEndian.PutUint32(payload[0x7c:0x80], 1)
    return payload
}
```

Builder evidence:

| Generator | Evidence |
| --- | --- |
| `BuildActivityStateMode4` | `mode4ActivityPayload` creates a `0x74`-byte payload, writes `0x0024` at `0x18`, and writes mode `4` at `0x6a` (`internal/bap/server.go:5817`). `TestBuildPushes` asserts the same length and fields (`internal/bap/server_test.go:6233`). |
| `BuildActivityStateMode16` | `mode16ActivityPayload` creates a `0x80`-byte payload and writes the fields shown above (`internal/bap/server.go:5824`). Tests assert length `0x80`, `0x18=0x24`, `0x6a=0x10`, `0x6c=1`, and `0x7c=1` (`internal/bap/server_test.go:6244`). |
| Push usage | Built-in bootstrap modes include direct `0x12d` pushes with mode-4 and mode-16 payloads (`internal/bap/server.go:2868`, `internal/bap/server.go:2894`, `internal/bap/server.go:2905`). |

## Server Structification Status

Captured endpoint-bearing `0x12c/0x12d` should be represented with the
`ActivityStateReport40` and `CapturedActivityState116` structs above. The
synthetic mode-4 and mode-16 payloads should stay named generator functions
because they are sparse local builders rather than decoded retail state.
