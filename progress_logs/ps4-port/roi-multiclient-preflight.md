# 2026-12-01 — offline Orbis multiplayer preflight

Fresh shadPS4 profiles are practical in the existing Linux/container setup.
The current source chooses `cwd/user` first, otherwise
`XDG_DATA_HOME/shadPS4` or `HOME/.local/share/shadPS4`. Existing trial wrappers
already give each client a separate HOME, runtime directory, Sway/Wayland socket,
input configuration, saves, shader state and opt-in entitlement snapshot. The
CLI's `--override-root` changes the guest filesystem root; it is not a user-data
profile selector. Read-only executable/package mounts can be shared. Each
controller owner must address only that client's runtime directory and display.
No emulator or service was started for this review.

Profiles alone do not supply independent platform players. The retained provider
has two accounts: one non-admin gameplay identity and the disposable operator.
The four local shadPS4 user IDs are local user slots, not four verified shadNet
subjects. Copying the gameplay profile or using multiple characters from that
same account does not qualify genuinely separate raid participants. This lane
was explicitly prohibited from creating accounts; additional pre-existing,
authorized gameplay identities and each one's normal entitlement/progression
qualification remain a prerequisite.

The current loopback network arrangement should not be cloned unchanged for
simultaneous clients. Its clients share the provider network namespace with the
game server. Native logs show attempts to bind fixed ports3074/3075 and2001/2002.
The first solo client falls back from the server's occupied3074 to3075. A second
client in that namespace risks port collisions and ambiguous loopback peer
addresses. This is source/log evidence of a constraint, not an observed
multi-client failure.

The clean topology is one private bridge with separate client network namespaces
and a shared authoritative provider/game backend. Backend listeners and advertised
service/peer addresses must be reachable on that bridge; per-client title/service
redirection must target those services instead of each client's loopback. Retain
the same provider issuer and backend DB for the deliberate multiplayer trial.
The SDK network-control code can retrieve each namespace's actual interface IP;
its loopback fallback must not silently become the peer address. Verify source
ports, STUN response addresses, managed-session membership and world UDP for both
clients before relying on peer connectivity. This topology has not been run.

The host's read-only resource snapshot reports64 logical CPUs, approximately
440GiB RAM and32GiB GPU VRAM. The accepted solo wrapper limits each client to
16 CPUs and18GiB RAM; six such CPU reservations exceed the host's CPU count.
Those figures do not establish six-client rendering/simulation performance.
Start validation with two genuinely distinct clients, measure simultaneous
render/simulation liveness and peak GPU memory, then scale only when the actual
mechanic needs more participants and the required identities are available.

A useful first native multiplayer boundary is two independently authenticated
characters in the same admitted scene, reciprocal visible movement/real actions,
and clean leave/rejoin with stable owner/generation handling. Wrath then requires
its real authored simultaneous mechanisms and distinct holder/participant facts;
extra windows, repeated input from one owner, or semantic server fixtures are
not that gameplay proof. The raid remains separately gated on its complete
production adapter and source-qualified unsupported interactions. Offline
participant/codec tests can continue without opening new accounts or claiming a
multiplayer playthrough.

The compact source hashes, account-count-only evidence, resource snapshot and
explicit untested boundaries are retained in
[`roi-multiclient-preflight.json`](roi-multiclient-preflight.json). No account
names, credentials or entitlement-key buffers are included.

The coordinator subsequently authorized distinct ordinary test identities on
the disposable private provider when required by actual raid mechanics. None
was created during this review. Multiplayer setup is deferred while the raid's
native mechanics and King's active gameplay boundaries are resolved; the
one-subject inventory above records the state at the read-only preflight.
