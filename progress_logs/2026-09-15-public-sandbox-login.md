# 2026-09-15 — Second public IP and real sandbox login

## Persistent network configuration

User allocated `140.82.49.139` in Vultr and power-cycled the VM. On inspection,
Vultr cloud-init had already populated `/etc/netplan/50-cloud-init.yaml` with
`140.82.49.139/32` on `enp1s0`, MAC matching, and `dhcp4: true`. The primary
address remains `149.28.208.10/23`, with DHCP default gateway `149.28.208.1`.
`netplan get`, `netplan generate`, generated systemd-networkd configuration,
source-address routing, and SSH through the secondary IP all passed. No manual
`ip addr add` or redundant default route was necessary.

**DNS:** the user added `stun-alt.ad-astra.ghost.enterprises` pointing to
`140.82.49.139`. This names the alternate STUN source; game/STUN discovery still
uses the primary IP. Accounts/OAuth retain the shared
`ad-astra.ghost.enterprises` hostname, and the sandbox API is at
`sandbox.ad-astra.ghost.enterprises`.

Under the deployment lock, backed up DB/config, set
`STUN_ALTERNATE_IP=140.82.49.139`, and recreated sandbox. A subsequent controlled
VM reboot verified that both IPs and all enabled services return automatically.
Live remained stopped. Deployment health checks passed after startup retries.
No game-server code or authentication-policy changes were necessary.

SignOn probes 1/2/4 pass on both UDP 3074 and 3478 when tested without the local
NAT: probe2 responds from the secondary IP, others from the primary. Repeated
probe2 checks also passed after reboot. External VM packet capture confirms
alternate replies leaving the NIC. The local home NAT assigns different source
ports per destination and filters the alternate reply to the primary mapping;
external socket timeouts there are not proof of a server send failure. The game
continued through login with that NAT behavior. This trial does not establish
public multiplayer/P2P reachability.

## RPCS3 compatibility and live trial

Used a7950x container `d1-tower-pair-1-20260913`, its dedicated Xvfb display,
custom RPCS3 with PINE/pad support, and `tools/rpcs3ctl.py`. Saved its original
network/RPCN configurations privately before temporarily installing the existing
public RPCN account profile and routing all Destiny endpoints/STUN to
`149.28.208.10`. Public RPCN stayed at `np.rpcs3.net`.

The preserved Linux build expected RPCN protocol30 and failed before SignOn
with `buffalo`; public RPCN reports32. Upstream bumps30→31 and31→32 add optional
trophy synchronization/deletion commands without changing the login/ticket
framing. The Mac custom tree already had the version adjustment. Added its
narrow equivalent as `patches/rpcs3/d1-public-rpcn32.patch` and rebuilt the custom
Linux tree. This does not backport trophy features or relax authentication.
Build SHA256: `37e4ecd361112e761253b596c7f8dd6430cd2669f66911a1ad9ac982c528e9ce`.

The build overlay required lowerdirs in order current/version/base; reversing
the first two caused missing graphics diagnostic declarations and was corrected.
Kept the original emulator binary. The compatible binary is stored separately
inside the client as `/run/public-rpcn32/rpcs3`; the basename must remain `rpcs3`
for the control helper's process discovery. The temporary build container was
stopped and its RPCN source restored to the pre-trial version afterward.

Game ELF provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No game binary changes, memory writes, seeded characters or auth bypasses in
this trial. Sandbox image: `sha-5119a716bbb3d8e61610c32cc4e075125bd9ccf7`.

Observed successful path (UTC timestamps are September16):

- Public RPCN protocol handshake and account login succeed.
- 04:19:39 and04:20:06: strict signed-ticket SignOn returns200. The second
  request follows declining the optional email signup with Circle.
- Sandbox serves the signed retail content manifest from its own HTTP origin.
  Content verification takes approximately one minute in this setup.
- 04:21:06: authenticated main BAP connects to public TCP10000 and exchanges
  encrypted bootstrap/resource messages and ongoing keepalives.
- Completed screen bounds, brightness and subtitle choices via normal pad input.
  04:23:28: the1092-byte settings request is acknowledged with an account delta.
- Reached **Choose Your Class**, with visible Titan/Hunter/Warlock choices and
  rendered Titan preview. Durable screenshot:
  `captures/rpcs3/analysis/20260915-public-sandbox-login/choose-class.png`.
- PostgreSQL has one authenticated RPCN identity, issued login sessions, saved
  account preferences, and zero characters. Left creation unfinished for the
  next Bungie import test.

Stopped only this trial's RPCS3 process and restored its original network/RPCN
configuration. Sandbox/accounts remain running on the VM. This demonstrates
remote login through character creation, not mission gameplay or Bungie import.
