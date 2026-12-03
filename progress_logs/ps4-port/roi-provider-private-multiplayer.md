# 2026-12-01: authenticated private multiplayer policy

The [native permission observation](roi-native-plus.md) proved that the existing
private shadNet SDK returned authorized, and Destiny consumed that result for
the current game identity. Catalog's later source join showed why the Director
still prompted for Plus: the unchanged client reports `E0000002` when its
multiplayer bit is true, while the server's trusted purchased-offer authority
accepted only the separate RoI and Taken King keys. The ordinary strike/raid
global access rule requires the corresponding current account tier. This is a
private-network permission boundary, not another DLC or Store subscription.

The coordinator authorized a separate, temporary private feature attestation.
Provider changes are the incremental
[0002 patch](../../patches/shadnet/0002-private-multiplayer-policy.patch), applied
after the [OAuth lookup extension](roi-provider-oauth-entitlements.md). Exact
before/after hashes, source revision and build evidence are in the
[manifest](../patch_manifests/ps4-provider/private-multiplayer-policy.patches.json).
No provider or game binary is tracked.

The same read-only endpoint retains its existing OAuth subject, Basic client
audience, exact title/service and unexpired-memory-grant validation:

```text
GET /2.0/oauth/token/<access>/entitlements?title_id=CUSA00219&service_label=0
```

Its new, independent response member is:

```json
{
  "private_features": {
    "multiplayer_allowed": true,
    "policy": "authenticated-private-network",
    "expires_at": "the same RFC3339 UTC expiry as the outer OAuth expiration"
  }
}
```

The provider configuration is deliberately opt-in:

```ini
PrivateMultiplayerScopes=CUSA00219:0
```

Only an exact configured `title:service` scope and a current existing, unbanned
OAuth subject can return true. The default empty list, absent configuration,
wrong service or banned subject returns an explicit false decision with the
same policy and expiry fields. No wildcard is interpreted. Config reload can
revoke the scope; the next authenticated lookup returns false. Older providers
without the member supply no affirmative authority.

This extension writes no entitlement, key, subscription, license or account
privilege. It exposes the operator's explicit private-network policy separately
from the active DLC list. The game server must bind the response to its already
verified subject, audience, title, service and expiration, intersect only an
actually reported `E0000002`, and retain the decision only for the current
session. Expiry, false, unavailable or invalid authority must clear that
projection. The ordinary feature is not a permanent commercial offer grant.
Catalog owns that separate game-server implementation and its regressions.

Release `shadnet` and the HTTP test target built successfully in an isolated
`d1-ps4-lab:net` container with no network. CTest exercised the real loopback
route: default denial, exact affirmative scope, service isolation, current ban,
scope revocation and unchanged existing authentication/query/DLC controls all
passed in 0.49s. The incremental patch passed forward checking against the
saved prior-extension source and reverse checking against the updated source.
An initial invocation with the emulator image lacked a compiler; using the
existing provider build image completed the same cached Release build.

The ignored remote release is
`roi-access-source/provider-oauth-entitlements/private-multiplayer/shadnet`,
SHA-256 `052670dd388fd45f65896db5014728139e183ff8b1ed3914532b10db0b08c31c`.
The previous provider binary is
`6e7afb1a84e6a967823ff7ea69827f84fa488d248e10a05e276d393e0a184fd6`.
No live provider, original shared service, account or profile was modified by
the build/analysis lane. Independent strike and raid controller owners received
the exact release, public configuration line and rollback procedure.

For a coordinated trial, first stop only that owner's client, game server,
local catalog and isolated provider. Preserve its current `shadnet` and `shadnet.cfg` as private
`*.before-private-multiplayer` backups. Copy the verified release and add only
the public scope line under its existing `[General]` section, preserving all
other bytes and keeping management disabled. Do not alter the DB, DLC grants
or AppContent fixture. Restart that provider, then its local catalog, before
fresh OAuth sign-in with the corrected game server. The catalog shares the
provider's container network namespace; retaining its old process across a
provider restart can leave it in the retired namespace. The preserved source
profiles/DBs remain unchanged.

Rollback while the same namespace is stopped restores those two private saved
files. No entitlement revocation or DB edit is part of feature rollback.
The controller owners retain their own start/stop and native acceptance
evidence; a successful provider response alone does not prove a raid launch.

The first Foundry rollout caught that catalog lifecycle omission in the original
handoff: the still-running catalog retained the previous namespace, and native
sign-in encountered Nightingale with local manifest port 8082 refused. The
controller owner restarted only its catalog after its provider and retried.
This startup failure establishes no negative multiplayer-policy result. The
corrected ordering above was sent to both independent trial owners.

The independent strike trial subsequently passed the native permission A/B:
the unchanged level-38/Easy Wretched Eye entry changed from Plus upsell to
ordinary Select, destination view and green Launch. The
[public A/B receipt](roi-strike-native-private-feature-ab.json) and
[launch-ready screen](roi-strike-native-launch-ready.png) retain that boundary.
Provider `052670dd…` and the corrected server used the same game DB, gear and
two retained local DLC grants; no SDK or licensed-content change supplied the
permission. Catalog independently decoded temporary native slot 12 as raw 3.
This establishes ordinary selection readiness, not in-world strike completion.
