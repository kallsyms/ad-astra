# Client Patches

## Bind Breakpoints

RPCS3 can break on the game-side bind path, but PINE does not expose breakpoint control. Use the RPCS3 debugger for interactive breakpoints. The useful targets for this bind are:

- `0x00f0fcb4`: the EBOOT import stub for `sys_net` `bind`.
- `0x01dd10a4`: the `libnet` HLE implementation PC that RPCS3 logs for `sys_net_bnet_bind`.

The log line's module address is inside `libnet`, not the game caller. Static xref scanning found two direct EBOOT calls to the `bind` import:

- `0x00a4cafc`: a small wrapper that builds a `sockaddr_in`, calls `bind`, and closes the socket on failure.
- `0x00b1a458`: a thinner wrapper that converts an address object and calls `bind` directly.

## Demonware Local UDP Port

The first low local bind path is Demonware game socket setup. Its caller chain is:

```text
0x00a45708 -> 0x00a44704 -> 0x00c6afac -> 0x00a4cafc -> 0x00f0fcb4
```

`0x00a44704` is Demonware socket setup. It extracts the requested local port from an address object, tries to bind it, and has retry/error logging nearby for socket create/bind failure. Strings in the same pointer table include `Create socket failed`, `Socket bind failed, but subsequent close succeeded!`, and `Game socket failed to close with an error`.

For local private-server work, force this Demonware game socket onto an unprivileged loopback port:

```text
VA 0x00a44748:
  7c7d1b78  or r29,r3,r3
  3ba02711  li r29,10001
```

For the decrypted EBOOT ELF layout, the file offset is `0x00a34748` because the first load segment is mapped at `0x10000`.

## Voice-Adjacent UDP Port

After the Demonware path is moved to `10001`, a separate bind still tries `127.0.0.1:1001` immediately before `cellVoiceInit`. That bind goes through the second direct wrapper:

```text
0x007a1330 / 0x007a147c -> 0x001143c0 -> 0x001158fc -> 0x00b1a458 -> 0x00f0fcb4
```

The relevant source constant is not one of the unrelated `1001` thread-priority literals. The client initializes a small global network config at `0x00116f18`:

```text
VA 0x00116f18:
  386003e8  li r3,1000
  388003e9  li r4,1001
  907e0188  stw r3,0x188(r30)
  909e018c  stw r4,0x18c(r30)
```

The getter at `0x00117230` returns the second value. The call sites at `0x007a1330` and `0x007a147c` use that value while creating a socket/address object that later reaches the `0x001158fc` bind path. Runtime ordering places this socket setup immediately before the `cellVoice` API calls, so this is best treated as voice-adjacent local socket setup rather than a Demonware game socket.

Patch the initialized second port to an unprivileged loopback port:

```text
VA 0x00116f1c:
  388003e9  li r4,1001
  38802712  li r4,10002
```

The file offset is `0x00106f1c`.

## Usage

Use the helper to create a patched copy without modifying `EBOOT.BIN` or the original decrypted `EBOOT.elf`:

```sh
python3 tools/patch_eboot.py
python3 tools/rpcs3ctl.py start --boot-path "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.d1patch.elf"
```

Default replacement ports:

- Demonware game socket: UDP `10001`.
- Voice-adjacent socket: UDP `10002`.

Verification:

- `python3 -m py_compile tools/patch_eboot.py` passes.
- `python3 tools/patch_eboot.py --dry-run` shows both expected byte replacements.
- Booting `EBOOT.d1patch.elf` logs two Demonware binds to `127.0.0.1:10001`.
- The later voice-adjacent bind logs `127.0.0.1:10002` and no longer fails with `SYS_NET_EACCES` before `cellVoiceInit`.
