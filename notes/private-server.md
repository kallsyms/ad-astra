# Local Private Server

The Go server module is `github.com/kallsyms/d1-server`.

Run the development server:

```sh
go run ./cmd/d1-server
```

By default it listens on:

- HTTP: `127.0.0.1:8080`
- HTTPS: `127.0.0.1:8443`
- STUN/UDP: `127.0.0.1:3478`, `127.0.0.1:3074`

Do not bind UDP `3658` in the server. RPCS3 needs that port for its P2P socket and will pause with `SYS_NET_EADDRINUSE` if the local server owns it first.

For RPCS3 traffic redirected to port 443, run the HTTPS listener on `127.0.0.1:443`:

```sh
sudo go run ./cmd/d1-server -http 127.0.0.1:80 -https 127.0.0.1:443
```

macOS may require elevated privileges for ports below 1024. The built-in certificate is self-signed and useful for local server testing, but Destiny's SignOn path appears to use custom certificate trust. Expect the game to fail TLS until the client trust check is patched or a certificate chain accepted by the client is served.

## Loopback NAT Split

Destiny talks to `dev-stun.demonware.net` on UDP `3074`, which is also the port the game wants for its local P2P socket. Binding the fake STUN/NAT service to `127.0.0.1:3074` before RPCS3 starts makes the game fail with `SYS_NET_EADDRINUSE`.

A better local layout is to put fake STUN on a second loopback address and force RPCS3's game socket onto the primary loopback address:

```sh
sudo ifconfig lo0 alias 127.0.0.2 255.255.255.255
python3 tools/rpcs3ctl.py network --bind-address 127.0.0.1 --swap-list 'dev-stun.demonware.net=127.0.0.2&&*.deadorbit.net=127.0.0.1&&*.demonware.net=127.0.0.1&&*.bungie.net=127.0.0.1&&*.d.net=127.0.0.1&&*.gravityshavings.net=127.0.0.1'
sudo go run ./cmd/d1-server -http 127.0.0.1:80 -https 127.0.0.1:443 -stun 127.0.0.2:3478,127.0.0.2:3074
```

This does remove the UDP `3074` collision: RPCS3 binds `127.0.0.1:3074`, while the server binds `127.0.0.2:3074`. The next observed blocker was that the game then tried to bind `127.0.0.1:1001`, and macOS rejected that for non-root RPCS3 with `SYS_NET_EACCES`. Lowering `net.inet.ip.portrange.lowfirst` to `1000` did not change that privilege check. `PSN status: Simulated` avoided the RPCN path but froze later because Destiny calls PSN friend-list APIs and RPCS3 requires RPCN for those online features. Keep `PSN status: RPCN` and use `tools/patch_eboot.py` to create a patched decrypted ELF that moves the low client binds to local UDP `10001` and `10002`.

## Routing

The server accepts every Host header on the same listeners. This matches the RPCS3 DNS rewrite model where multiple game domains can be mapped to `127.0.0.1`.

Implemented routes:

- `*/SignOn` and `signon.*` hosts return a Bungie binary SignOn success payload.
- Demonware `*/auth/*` returns a structurally valid bdAuth JSON response with deterministic fake tickets.
- STUN binding requests receive a minimal RFC 5389 XOR-MAPPED-ADDRESS response.
- Demonware NAT type discovery packets receive a local `bdNATTypeDiscoveryPacketReply`-style response. Test `0x03` replies are sent from an ephemeral UDP source port because the client expects the second NAT test response from the same IP but not the primary port.
- Demonware NAT traversal keepalives that start with `0e 02 00` are logged and swallowed with no response. They are background NAT traversal traffic, not the current character-list blocker.
- Demonware lobby TCP currently handles the 210 header/client-auth/auth-done handshake and keeps idle connections open for a long timeout. It does not yet implement higher-level BAP/account/character service frames.
- Demonware lobby 210 record helpers now exist in `internal/demonware/record.go`.
  Server-to-client records use the post-auth server HMAC/AES keys, AES-CBC with
  the 16-byte IV in the record header, and an 8-byte truncated HMAC-SHA1 over
  the frame excluding the HMAC trailer. Client-to-server records are decoded and
  logged by `internal/lobby/server.go` once the lobby auth handshake derives
  matching keys. The logger extracts the inner message type and, for normal task
  payloads, the raw service id plus typed task id.
- `motd`, `version`, `manifest`, `content`, `ticket_drop`, and unknown paths return non-404 discovery stubs and log the request.

Every unexpected request is logged with host, path, query, content type, and a small body hex dump. Keep those logs as the source of truth for the next route to implement.

## Current Runtime Command

The current local run command uses privileged HTTP/HTTPS ports plus the split-loopback NAT layout:

```sh
sudo go run ./cmd/d1-server \
  -http 127.0.0.1:80 \
  -https 127.0.0.1:443 \
  -cert .d1/certs/d1-local.crt \
  -key .d1/certs/d1-local.key \
  -stun 127.0.0.2:3478,127.0.0.2:3074 \
  -lobby-tcp 127.0.0.1:3074
```

As of the latest clean run, this server gets the client through SignOn, Demonware bdAuth, lobby auth, and `/m`. The next visible blocker is missing post-auth account/profile/selected-character state. Watch the lobby logs for `demonware lobby 210 record`; if none appear after auth, the client is probably waiting for server-originated account/profile push data rather than issuing a normal encrypted task request first.
