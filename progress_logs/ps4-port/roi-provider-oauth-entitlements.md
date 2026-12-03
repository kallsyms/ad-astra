# 2026-12-01 — OAuth-bound provider entitlement lookup

The existing console entitlement WebAPI authenticates the provider's persistent
`account.token`. It cannot authenticate the memory OAuth access token verified
by SignOn through `/2.0/oauth/token/<access>`. Its title scope also follows the
current/last console login. Using that route with an unrelated credential or
reading a copied provider DB from the game server would not establish the
required authority.

The coordinator explicitly authorized a narrow read-only provider extension.
It is retained in
[`0001-oauth-entitlement-lookup.patch`](../../patches/shadnet/0001-oauth-entitlement-lookup.patch),
with exact source/binary provenance in
[`oauth-entitlement-lookup.patches.json`](../patch_manifests/ps4-provider/oauth-entitlement-lookup.patches.json).
The source revision is `a53dad52ae04aba321e62bcff8dc3743ba3e4814`.
Existing routes and their authentication remain unchanged. No entitlement key,
license, account token or administrative credential is returned by the extension.

The endpoint is:

```text
GET /2.0/oauth/token/<access>/entitlements?title_id=CUSA00219&service_label=0
Authorization: Basic <the existing OAuth client ID and empty secret>
```

It validates the same unexpired in-memory access grant as token introspection,
the caller's client ID, the existence of the granted user, and exact equality of
the requested title with the OAuth grant's recorded `npTitleId`. Title and
service parameters must occur exactly once; malformed, ambiguous or additional
parameters fail closed. It uses `EntitlementDb.ListVisible` for that subject,
explicit title and service, returning only currently active records. The
underlying provider semantics preserve title-specific overrides of all-title
rows. The route does not use mutable console context or an admin API.

A successful response has this public structure:

```json
{
  "user_id": "1",
  "client_id": "the verified OAuth audience",
  "title_id": "CUSA00219",
  "service_label": 0,
  "expiration": "2026-12-01T19:00:00.000Z",
  "entitlements": [
    {
      "id": "DESTINYRISEIRON1",
      "entitlement_type": "unified",
      "active_flag": true,
      "active_date": 1796142979,
      "is_consumable": false
    }
  ]
}
```

`expiration` uses the existing token introspection RFC3339 format with
milliseconds. Active/inactive dates use integer Unix seconds; `inactive_date`
is omitted when absent. Responses are `Cache-Control: no-store`. The illustrative
expiry above is not a captured token or authorization receipt.

The game server adapter must independently match this subject to its verified
SignOn account, match audience/title/service/expiry, accept only active
nonconsumable unified records, then intersect the source-qualified label/key
mapping with the actually reported C15 keys. Client-reported keys alone are not
authority. Empty/rejected/unavailable lookup must not create an offer grant.
Campaign owns that adapter, persistence and normal resource publication.

The remote isolated source/build is
`roi-access-source/provider-oauth-entitlements/{src,build}`. The Release provider
and opt-in HTTP test target built successfully. CTest exercised the actual route
with a private in-memory DB and ephemeral loopback listener: positive ownership,
foreign user/title/service exclusion, future/expired grants, missing/wrong Basic
client, invalid token/missing subject, ambiguous/unknown query rejection,
no-store response and unchanged stored entitlements all passed. No external
registration or email was sent. Tests are disabled by default; enable them with
`-DSHADNET_BUILD_AUTH_TESTS=ON`, build `oauth_entitlements_test`, then run CTest.
The patch also passed reverse-application checking against the isolated tree.

Only the stopped second-copy fixture provider received the new binary:
`d1ps4-roi-prerequisite-provider`, private `/platform/shadnet`, SHA-256
`6e7afb1a84e6a967823ff7ea69827f84fa488d248e10a05e276d393e0a184fd6`.
The old binary remains beside it as `shadnet.before-oauth-entitlements`.
Original source/provider and the single-RoI provider copy remain unchanged.
Management remains disabled. The two grants and AppContent snapshot were not
changed by this extension. The controller owner received the provider green
light and owns its next start/stop and the corrected-server native trial.

Rollback after the controller confirms shutdown: restore the second provider's
saved binary, leave management disabled, and remove only the copied profile's
active opt-in JSON after preserving its private snapshot. If revoking the
separately authorized prerequisite, use the existing authenticated operator
DELETE for title `CUSA00219`, service0, label `DESTINYTAKENKING` in that copy;
verify the retained RoI row, then disable management and stop. The original
single-grant fixture does not require rollback.
