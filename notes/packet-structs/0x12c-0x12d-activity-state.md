# 0x12c/0x12d Activity State

## Current generated implementation (2026-09-26)

`internal/bapwire/activity_state.go` now implements the common native layout
and separate `ActivityStateIPv4`/`ActivityStateMode16` serializers and strict
parsers. There is no `CapturedActivityState116`, opaque prefix/middle, or
second independent synthetic layout. `ActivityStateReport` names the initial
short `PeerKeyLength`, embeds the existing typed `worldwire.PeerAddress`, and
keeps the final short separately as `Unknown26`. The 36-byte address is the
native lookup key; the two shorts are excluded.

Native block intent was rechecked through `00478b80`, `005b45a0`, `002a78f0`
and `00becf3c`. Unknown blocks retain their exact native boundaries and offset
names. Mode16's eight shorts remain `Unknown68`; an IPv6 interpretation is
plausible but unproven. Ordinary C12c responses preserve the current report
and configured endpoint behavior, with zero unowned session blocks. Explicit
debug mode4/mode16 pushes use the same codecs and synthetic diagnostic values.
Historical capture loading is confined to `_test.go`. One-off independent
capture and old diagnostic byte comparisons passed and were removed.

The older Go proposals and historical replay names below are wire evidence,
not current serving implementations. See
`progress_logs/2026-09-26-director-capture-replacement.md` for RE provenance.


> **2026-08-10 static-audit correction:** an older version of this note treated
> patch-marker addresses `0x003050dc`/`0x003052b8` and
> `0x0051ca78`/`0x0051ca88` as a proven `0x12d` builder and handler. Those
> attributions do not match the current `EBOOT.1.24.elf`. Keep the capture-based
> wire splits below, but do not use those marker sites as semantic evidence.

## Wire Shapes

Tracked captures show client `0x12c` reports with 40-byte payloads and server
`0x12d` activity-state payloads with 116-byte payloads. Static v1.24 decoding
now explains both direct `0x12d` lengths: mode `4` consumes `0x74` wire bytes,
while mode `16` consumes `0x80`. The captured endpoint-bearing form is the
mode-4 variant; the older 0x80-byte synthetic form selects mode 16.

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
    KeyTail         [12]byte          // offset 0x1a; part of the 36-byte table key.
    ReportTailCode  uint16            // offset 0x26; observed 2 in all 23 reports.
}
```

The current Go parser keeps `KeyTail` and `ReportTailCode` combined as a
14-byte `OpaqueTail`. That is byte-preserving, but the real `0x12d` apply path
proves the last two bytes are outside the 36-byte record lookup key.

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
| `KeyTail` | The first 12 bytes of the old 14-byte opaque tail complete the table's 36-byte key: report bytes `[2:38]` are private endpoint, mask, public endpoint, and this tail. `FindOrAddBapActivityStateRecordByKey36` compares all 36 bytes. |
| `ReportTailCode` | Report bytes `[38:40]` are read separately by the `0x12d` decoder and excluded from the persistent table key. All 23 tracked 40-byte `0x12c` reports end in `0002`; exact meaning remains unknown. |

The server form embeds the client report byte-for-byte. Capture comparison
found:

- May 29 server frames `7345`, `11717`, and `15949` all contain the exact
  report later observed at client frame `11712`;
- June 9 server frame `723` contains the exact client context-39 report from
  frame `716`, server frame `724` contains the context-38 report from that same
  frame order, and server frame `3554` contains the exact client frame `3541`
  report.

This is direct evidence that `0x12c` publishes a client's activity/peer report
and `0x12d` distributes that report with server-added session blocks,
mode-specific world endpoint data, and a UDP token/cookie.

## Server Activity-State Wire Variants

```go
type ActivityStateCommon108 struct {
    Header0    [0x10]byte            // offset 0x00.
    Header10   [0x08]byte            // offset 0x10.
    Report     ActivityStateReport40 // offset 0x18.
    State40    [0x10]byte            // offset 0x40.
    State50    [0x08]byte            // offset 0x50.
    State58    [0x10]byte            // offset 0x58.
    ModePrefix uint16                // offset 0x68, observed 0x0c02.
    Mode       uint16                // offset 0x6a: 4 or 16.
}

type ActivityStateMode4Wire116 struct {
    ActivityStateCommon108
    WorldIP    [4]byte // offset 0x6c.
    WorldToken uint32  // offset 0x70.
}

type ActivityStateMode16Wire128 struct {
    ActivityStateCommon108
    ModeValues [8]uint16 // offset 0x6c.
    FinalWord  uint32    // offset 0x7c.
}

func (p *ActivityStateMode4Wire116) RewriteWorldEndpoint(addr DemonwareSockAddr) {
    p.Report.PrivateEndpoint = addr
    p.Report.PublicEndpoint = addr
    p.WorldIP = addr.IP
}
```

The current Go `CapturedActivityState116` stores bytes `0x68:0x6c` as one
`uint32 TailMarker`. That remains byte-preserving, but the client decoder proves
the better field split is `ModePrefix=0x0c02` plus `Mode=4`.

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
| `Header0` / `Header10` | `DecodeBapActivityState12d` copies exactly 128 bits into decoded `+0x00` and 64 bits into `+0x10`. Their semantic roles remain unknown. |
| `Report` | `looksLikeCapturedActivityStatePeerPayload` validates captured payload length `0x74`, report marker at `0x18:0x1a`, endpoint mask at `0x20:0x2c`, and the combined prefix/mode bytes at `0x68:0x6c` (`internal/bap/replay.go:10207`). The `0x12d` examples above place the complete `ActivityStateReport40` at `0x18:0x40`. |
| `Report.PrivateEndpoint` | `rewriteCaptureReplayActivityStatePeerUDPEndpoint` rewrites bytes `0x1a:0x20`; tests assert captured private endpoint `c0a81208020c` is removed and replaced (`internal/bap/replay.go:10191`, `internal/bap/replay_test.go:112`). |
| `Report.PublicEndpoint` | The same rewriter changes bytes `0x2c:0x32`; tests assert captured public endpoint `b06b1a3e020c` is removed and replaced (`internal/bap/replay.go:10192`, `internal/bap/replay_test.go:121`). |
| `State40` / `State50` / `State58` | The real decoder copies 128, 64, and 128 bits into decoded offsets `+0x40`, `+0x50`, and `+0x58`. The handler passes all three blocks to `FUN_002a78f0`; their roles remain unknown but the boundaries are static, not guessed. |
| `ModePrefix` | The decoder reads a 16-bit value into decoded `+0x78`. Captured mode-4 bytes are `0x0c02`; the decoder does not compare this field to a constant. |
| `Mode` | The next signed 16-bit value is stored at decoded `+0x7a`. The decoder accepts exactly mode `4` or mode `16`; other values take the failure path. This splits the previously combined raw marker `0x0c020004`. |
| `WorldIP` | `rewriteCaptureReplayActivityStatePeerUDPEndpoint` rewrites bytes `0x6c:0x70` to either zero or the configured IPv4 address (`internal/bap/replay.go:10193`). Tests assert the captured IP `03edf6cd` is removed (`internal/bap/replay_test.go:124`). |
| `ModeValues` | In mode 16, the decoder reads eight consecutive 16-bit values into decoded `+0x68..+0x77` instead of the mode-4 `WorldIP` word. This is the exact reason the mode-16 wire form is 12 bytes longer. |
| `WorldToken` / `FinalWord` | Both modes finish with a 32-bit word stored at decoded `+0x7c`. In captured mode 4, network notes correlate this word with the first bytes of 78-byte UDP packets: token `50caaa8d` after the first rewritten frame and token `bef7ded7` in a later stream (`notes/network-observations.md:219`). The cryptographic/session semantics remain opaque. |

## Real v1.24 Codec and Handler

The current static dispatch path is now grounded independently of the stale
patch markers:

| Address | Name | Evidence |
| ---: | --- | --- |
| `0x00478acc` | `GetBapIdActivityStateReport12c` | Returns `0x12c`; codec vtable xrefs lead to the exact-copy helpers below. |
| `0x00478ad4` | `EncodeBapActivityStateReport40` | Copies exactly 40 bytes and advances the output length by `0x28`. |
| `0x00478b20` | `DecodeBapActivityStateReport40` | Requires exact input length `0x28`, copies 40 bytes, and reports decoded length `0x28`. |
| `0x00478b78` | `GetBapIdActivityState12d` | Returns `0x12d`; vtable xrefs at `0x01859180` and `0x0185e9d8` connect it to the decoder and apply handler. |
| `0x00478b80` | `DecodeBapActivityState12d` | Bit-reader decoder for the common blocks and the mode-4/mode-16 union described above. It requires report marker `0x24`, accepts only mode `4` or `16`, and verifies the bitstream completes cleanly. |
| `0x005b2eb0` | `HandleBapActivityStateReport12c` | Forwards the decoded 40-byte client report through `FUN_0099e380`. |
| `0x005b45a0` | `HandleBapActivityState12d` | Receives the decoded 0x80-byte object, copies the 36-byte report span at `+0x1a`, gathers the union/control words at `+0x68..+0x7c`, and calls `FUN_002a78f0` with common blocks `+0x00`, `+0x10`, `+0x1a`, `+0x40`, `+0x50`, and `+0x58` before subsystem notification/cleanup. |

Ghidra truncates `0x00478b80` and `0x005b45a0` immediately after their shared
register-save calls. The field analysis above follows the disassembled
instructions through `0x00478d70` and `0x005b46d4`, not the truncated
decompiler bodies.

### Persistent activity-state record table

`HandleBapActivityState12d` calls
`FindOrAddBapActivityStateRecordByKey36` at `0x002a78f0`. That helper exposes
the client-side object model behind the wire blob:

```go
type BapActivityStateRecord struct { // stride 0x6c
    FinalWord  uint32    // +0x00; mode-4 UDP token/cookie.
    ModeWords  [5]uint32 // +0x04; decoded +0x68..+0x7b.
    Key36      [36]byte  // +0x18; wire/decoded +0x1a..+0x3d.
    Block00Head [8]byte  // +0x3c; first 8 bytes of decoded +0x00.
    Block10    [8]byte   // +0x44; copied from decoded +0x10.
    Block40Head [8]byte  // +0x4c; first 8 bytes of decoded +0x40.
    Block50    [8]byte   // +0x54; copied from decoded +0x50.
    Block58    [16]byte  // +0x5c; copied from decoded +0x58.
}

type BapActivityStateRecordTable struct {
    Records         [38]BapActivityStateRecord // +0x0000..+0x1007.
    ActiveMaskWords [2]uint32                  // +0x1008; 38 bits used.
    // Additional table state begins at +0x1010.
}
```

The exact sizing is algebraically confirmed:
`38 * 0x6c == 0x1008`, the active-mask offset. The helper compares the incoming
36-byte `Key36`—the embedded report bytes `[2:38]`—against active records,
updates an existing match, or allocates the first free slot. It stores the
selected slot index in a 20-byte result object and initializes its trailing
16-bit field to `0xfffe`.

For mode 4, `ModeWords[0]` is the world IPv4 word and `ModeWords[4]` packs
`ModePrefix` and `Mode`; `FinalWord` is the world UDP token/cookie. For mode 16,
`ModeWords[0:4]` contain the eight 16-bit mode values and `ModeWords[4]` again
packs prefix/mode. This proves that `0x12d` installs or refreshes a keyed table
of up to 38 activity/world peer-state records. Rewriting only endpoints leaves
the record key, common block heads, mode state, and final token coupled to the
captured session.

Ghidra now defines `BapActivityStateRecord` and
`BapActivityStateRecordTable`, applies the table type at `0x01ab5238`, and names
the getter at `0x002a77d4`. It also defines the wire/native structures
`BapActivityStateReport40`, `BapActivityStateMode4Wire116`,
`BapActivityStateMode16Wire128`, and `BapActivityStateDecoded128`.

The inverse path confirms what the record key selects:

- `ResolveBapActivityStateRecordKey36` at `0x002a7da8` validates the 20-byte
  handle (`slot < 38`, sentinel `-2` at `+0x12`) and copies that slot's key.
- `ResolveActivityClientForBapActivityStateHandle` at `0x008995f8` uses the key
  to scan up to 38 live activity-client objects of stride `0x2628`, comparing
  against a 36-byte key at activity-client offset `+0x1bcc`.
- `ProcessBapActivityStateHandleForClientSlot` at `0x008998c0` invokes the
  resolved client's connection object at `+0x1b98`, updates connection masks
  and timestamps, and applies later client state.

Thus a `0x12d` record is not only cached. Its server-wrapped client report is
resolved back to a concrete activity-client connection slot. A foreign key can
install successfully yet fail later when no matching local activity client or
connection state exists—the static counterpart of the observed `NO
CONNECTION` behavior.

## Invalidated Static Attribution

The patcher still describes `0x003050dc` as an original `mflr r0` and
`0x0051ca88` as an original `ori r31,r7,0`. Reading the current v1.24 program
at those virtual addresses gives different instructions:

| Address | Current bytes/instruction | Old expected instruction | Verdict |
| ---: | --- | --- | --- |
| `0x003050dc` | `908306f0`, `stw r4,0x6f0(r3)` | `mflr r0` | Not a function entry and not the claimed builder marker. |
| `0x003052b8` | `7c0802a6`, `mflr r0` | `ori r3,r31,0` | Start of a different function, not the claimed builder exit. |
| `0x0051ca88` | `54843032`, `rlwinm ...` | `ori r31,r7,0` | Not the claimed direct-handler marker. |

The surrounding current functions have different, more conservative roles:

- `AppendUniqueResolvedThreeWordRecord` at `0x00305014` resolves an input
  object, scans at most eight 12-byte records at object offset `+0x6f0`, and
  appends a unique record while incrementing the count at `+0x6ec`.
- `ApplyResolvedSubrecords68And74` at `0x0051ca48` resolves a handle-backed
  object, obtains descriptor-backed subrecords at offsets `+0x68` and `+0x74`,
  applies them in modes `0` and `2`, and sets byte `+0x115`.

Neither old function proves a `0x12d` wire builder or handler. The real codec
and handler are the `0x00478...`/`0x005b45a0` path above. The corresponding
Ghidra functions now carry names and warning comments. Patch modes that depend
on the stale original-byte assertions should be considered unusable against
this ELF until relocated from this fresh dispatch chain.

## Synthetic Mode Builders

The synthetic builders are direct `0x12d` payload generators used by historical
bootstrap/probe push modes. They are not equivalent to captured endpoint-bearing
payloads because they omit the captured endpoint mask and, for the sparse
mode-4 builder, the captured `ModePrefix=0x0c02` checked together with mode `4`
by `looksLikeCapturedActivityStatePeerPayload`.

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

Captured endpoint-bearing `0x12c/0x12d` should be represented with
`ActivityStateReport40`, `ActivityStateCommon108`, and explicit mode-4/mode-16
unions. The synthetic mode-4 and mode-16 payloads should stay named generator
functions because they are sparse local builders rather than decoded retail
state.

The September 15 v2 audit replaced the peerful June 9 fixture with a local
mode-4 response carrying the client's current report and configured endpoint.
Unowned opaque/security fields and WorldToken are zero. This removes foreign
session state; it does not implement an external authoritative-world DTLS
service. Historical replay builders above remain research tools. The active
shared-world peer coordination uses its own instance/session state.
