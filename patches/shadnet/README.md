# Private provider extensions

These patches apply to supplied shadNet source revision
`a53dad52ae04aba321e62bcff8dc3743ba3e4814`, in order:

```sh
git apply /path/to/d1/patches/shadnet/0001-oauth-entitlement-lookup.patch
git apply /path/to/d1/patches/shadnet/0002-private-multiplayer-policy.patch
```

Patch 0001 adds the subject/audience/title-bound read-only OAuth entitlement
lookup. Patch 0002 adds a separate private-network feature attestation with
default denial. Neither creates a license, subscription or entitlement row.
The explicit optional configuration is `PrivateMultiplayerScopes=CUSA00219:0`.
The server must independently validate the response and keep that feature
decision temporary; a client-reported key alone is insufficient authority.

With the upstream build dependencies available:

```sh
cmake -S . -B build -DCMAKE_BUILD_TYPE=Release -DSHADNET_BUILD_AUTH_TESTS=ON
cmake --build build --target shadnet oauth_entitlements_test --parallel 4
ctest --test-dir build -R oauth_entitlements_test --output-on-failure
```

The test target is opt-in and uses an in-memory DB with a temporary loopback
HTTP listener. It sends no registration or email externally. The qualified
build used GCC 14.2 and Qt 6.8.2; exact source, patch, environment and binary
hashes are in the
[provider manifests](../../progress_logs/patch_manifests/ps4-provider/).

See the [OAuth route contract](../../progress_logs/ps4-port/roi-provider-oauth-entitlements.md)
and [private feature rollout](../../progress_logs/ps4-port/roi-provider-private-multiplayer.md)
for authentication, scopes, native evidence and rollback. Each trial's local
catalog shares its provider namespace and must restart after that provider.
No provider binary or secret configuration belongs in this directory.
