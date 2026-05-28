# PS3 Capture 20260527 BAP Insights

Source:
`.d1/ps3-captures/20260527-002932/decrypted-retail-preface/decrypted_bap.jsonl`

The live PS3 run reached the Cosmodrome and decrypted two BAP-shaped TCP
connections. The startup/service connection is:

```text
192.168.1.195:58443 -> 172.97.56.77:7501
```

It contains 267 BAP frames total across both connections, with 21 server
`0x7b` resource pushes and 13 client/server generated `0x0a`/`0x0b` pairs on
the startup connection.

## Generated `0x0b` Responses

The real server does not answer large Stage20 generated requests with the
previous guessed sentinel/key-alignment body. The common live response shape is
a compact 9-byte status envelope:

```text
00 c8 <request-token-u16> 18 <server-sequence-u32>
```

Observed examples:

```text
client ctx=13 0x0a starts 02 bd e0... -> server ctx=13 0x0b 00c802bd1800000140
client ctx=14 0x0a starts 02 be e0... -> server ctx=14 0x0b 00c802be1800000150
client ctx=18 0x0a starts 00 69...   -> server ctx=18 0x0b 00c800691800000160
client ctx=22 0x0a starts 00 68...   -> server ctx=22 0x0b 00c800681800000170
client ctx=25 0x0a starts 02 be e0... -> server ctx=25 0x0b 00c802be1800000180
client ctx=29 0x0a starts 02 be e0... -> server ctx=29 0x0b 00c802be1800000190
client ctx=30 0x0a starts 02 be e0... -> server ctx=30 0x0b 00c802be18000001d0
client ctx=32 0x0a starts 02 be e0... -> server ctx=32 0x0b 00c802be18000001e0
client ctx=38 0x0a starts 02 bd e0... -> server ctx=38 0x0b 00c802bd1800000210
```

The last word tracks the associated server resource sequence: `0x140` for
`0x7b` sequence `0x14`, `0x150` for sequence `0x15`, and so on. The earlier
special generated responses are longer:

```text
ctx=4  request token 0x01f7 -> 56-byte response
ctx=5  request token 0x00ce -> 2149-byte response
ctx=19 request token 0x00cd -> 36-byte response
```

Implication: the previous Stage20 `0x02bd` response-body work was largely
guessing the wrong shape. Keep outer status `0xc8`, but model the live compact
ack and its sequence reference before doing more response-body RE.

## Live `0x7b` Resource Shape

The live `0x7b` payloads follow the existing parent/child list framing, but the
keys and child tokens are not the synthetic values used by the emulator server.

All 21 startup `0x7b` pushes use parent key:

```text
4000000007bad13f
```

Child keys are usually:

```text
4000000007bad13f
200000000ef35ec8
```

The largest early child burst also contains per-row child keys:

```text
60000019d42416a4..60000019d42416af
60000019d424127f
60000019d424152a
```

Observed parent/child token summary:

```text
parent type 4, key 4000000007bad13f: 16 pushes
parent type 2, key 4000000007bad13f:  4 pushes
parent type 0, key 4000000007bad13f:  1 push

child token b5df2907, key 4000000007bad13f: 6 uses
child token eb4b8439, key 200000000ef35ec8: 11 uses
child token e274e8af, key 200000000ef35ec8: 4 uses
child token 0eb6ac38, keys 60000019d424....: 13 uses
child token 1d7bb8f6, key 4000000007bad13f: 1 use
child token 30d274d2, key 200000000ef35ec8: 1 use
child token 3e3ace74, key 4000000007bad13f: 1 use
```

The old synthetic bootstrap centered on parent type 4 key
`0000000100000000` and hard-coded class tokens such as `88190fe1`. Those do not
appear in this live trace.

## Stage20 Interpretation

The latest manual RE boundary was the Stage20 local-event/current-row path:
the client produced `0x24` scalar output rows, but the
`80822009/003c0000` dispatch object reached `0x0076fda4` with `object+0x60 == 0`.
The work had narrowed into row selectors, active/sibling owner flags, and
forcing `0x20000` on the active owner.

The live capture strongly suggests that boundary is downstream of incomplete
server data rather than a missing local force point:

- The real server sends a much larger ordered `0x7b` corpus than the synthetic
  six-push bootstrap.
- The real keys are session/content-derived values like
  `4000000007bad13f`, `200000000ef35ec8`, and `60000019d42416a*`, not the
  fixed key `1` / `0000000100000000` family used by most probes.
- The real generated `0x0b` acknowledgements are compact, token-preserving,
  and sequence-linked; the private server's best sentinel response was a
  parser discriminator, not the production response.

Next direction: build a capture-driven BAP replay/minimizer. First replay the
startup connection's live server frames against the emulator after SignOn/BAP
login, preserving server frame order and `0x0b` sequence references. Once that
advances beyond the Stage20 boundary, bisect the 21 `0x7b` pushes and 13
generated responses to identify the minimal rows that populate the missing
`object+0x60` path. More blind pure RE of the row-selector boundary should be
deprioritized until the live corpus is replayable.
