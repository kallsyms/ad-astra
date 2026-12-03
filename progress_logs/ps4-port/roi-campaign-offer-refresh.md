# 2026-12-01 Orbis purchased-offer refresh

This server/static lane used the installed56578 executable and the controller
owner's immutable `roi-appcontent-provider` run. It did not control an emulator,
change an active game cache, or synthesize an expansion grant.

The client recorded local offer `E010002E`, then sent “purchased offers request”
and entered `waiting_for_bap_refresh`. Outer BAP frame14 was message0x15,
context8, 504bytes. Field2 is a packed uint32 vector containing `E010002E`,
`E0000002`, `E0000001`; field3 is a private OAuth credential envelope. The
existing server returned only `00c8` in message0x16/frame15/context8. Its
misnamed `MsgIdentityCapabilityReq` case ignored the body. Native callback
`5a0690` treats the reply as completion and moves idle; it does not read an
account cache from the response. Successful enumeration/acknowledgement therefore
could not establish requirement6029. Original authenticated traffic remains
private; no credential or raw request was copied into this log or fixtures.

The independent [request/native-codec contract](roi-bap-offer-refresh-contract.json)
and [installed offer projection](roi-native-offer-projection.json) establish:

- The local array holds64 uint32 entries. Server bounds and duplicate rejection
  are defensive validation policy, not a claim about the native protobuf parser.
- Purchase row242 maps `E010002E` to scope2/runtime6029/account source slot254.
  The separate upsell `E0100032` is excluded.
- Account field14 is the512-entry native offer cache. Its element descriptor
  has width2/bias1. The exact decoder subtracts the bias, so wire3 means decoded
  owned2; wire2 is decoded1 and must not become ownership.
- `E010000C` has three independent installed operands: native slots249/219/220
  for Taken King/Dark Below/House of Wolves. RoI has no such operands.
- Native authority2 uses the local offer list. Authority1 alone uses the SignOn
  list. Changing a SignOn word or forcing an authority is unnecessary for the
  ordinary purchased-offer refresh and would not replace its missing account
  publication.

## Implementation boundary

The constants now name `MsgPurchasedOffersRequest`/`MsgPurchasedOffersResponse`.
The Orbis-only handler parses field2 (up to64 source-qualified unique keys) and
keeps field3 opaque. It requires the authenticated primary game account. PS3
retains its previous opaque success response. Malformed or unsupported requests
cannot publish or persist ownership. Native request traces retain only validated
public offer numbers; the credential is omitted even for malformed envelopes.

`PurchasedOffersAuthority` is injected. A missing/rejecting authority or an empty
verified intersection returns the ordinary success acknowledgement without an
ownership write. Successful protocol completion is separate from authorization.
The handler rejects authority results outside the original report, duplicates,
and unknown definitions. Positive observations persist in a new account/build
`platform_offers` table, independent of PS3 `account_offers`.

A current minimal native account field14 update precedes the ordinary empty
application response in one ordered transport batch. Resource and application
sequences use their existing owning counters. Failed publication leaves durable
positive facts available for an idempotent replay or later full account refresh;
it does not manufacture rewards or alter the legacy cache. Missing keys do not
revoke earlier observations: absence/revocation semantics remain unqualified.
The existing trusted Full Purchase legacy projection is preserved.

The Go authority adapter verifies the opaque access credential against the pinned
provider, binds that verified subject to the already authenticated game account,
and only then reads active title/service-scoped entitlements. The independently
authorized read-only provider extension is:

`GET /2.0/oauth/token/<access>/entitlements?title_id=CUSA00219&service_label=0`

It uses the existing application Basic client ID and the same expiring OAuth
grant; it does not use an administrator credential or persistent account token.
The provider checks the grant's original NP title, client and subject. The Go
client independently checks response subject/client/title/service/expiry and
active nonconsumable unified metadata. Only the qualified labels
`DESTINYRISEIRON1` and `DESTINYTAKENKING` currently supply approval. Each mapped
key must also appear in the unchanged client's authenticated report. Provider
RoI ownership cannot authorize a reported TTK key, and provider TTK ownership
alone cannot inject an unreported key. No Sony protected key is recovered or
created by this server path.

## Offline checks and handoff

Behavioral fixtures use synthetic credentials. They cover the live request
shape, malformed/duplicate/unknown keys, credential redaction, authenticated
account/build isolation, no verifier/rejection, reported/authorized intersection,
independent TTK operands, additive replay, failed-write retry, native slot254
wire3/decoded2, subsequent full refresh, durable reopen/copy and unchanged PS3
behavior. The provider client/adapter fixtures cover subject/client/title/service
and lifetime mismatch plus RoI-only provider authority against a TTK report.

The first focused BAP/DB/investment/ShadNet/app run passed. The dated server and
final package results are recorded in the following handoff addendum. Actual
King tooltip/launch acceptance belongs to the controller owner and is not
claimed by these static tests.

## 2026-12-01 corrected migration and controller handoff

The first dated binary (`f47a8eb3...`) failed before opening listeners on the
controller owner's retained version25 DB. The new migration had been inserted
ahead of the existing `login-client-build` step, changing the strict numbered
history. No offer trial reached that build. The implementation now appends
`native-platform-offers` at version26 and preserves version25 unchanged.
`TestPlatformOffersUpgradePreservesVersion25History` reconstructs that supported
pre-feature state, reopens it, checks the original receipt and legacy ownership,
then records a qualified platform observation through the upgraded table.

Corrected binary on epyc2:
`/home/nickgregory/d1-ps4-lab/roi-campaign/bin/d1-v2-server-20261201-purchased-offers-v26`.
SHA256: `06ecaa93e530da14742f8359ba93ef81ffc6187171287f4e76a884376f314a18`.
Its build manifest is the sibling `purchased-offers-build-v26.json` in the
private trial directory. No new flags or environment variables are required;
the existing `-shadnet-webapi` configuration injects the verified authority.

The focused BAP/DB/investment/ShadNet/app cohort passed, including the version25
upgrade regression (1.417s/0.461s/0.054s/0.054s/0.254s). Pinned Staticcheck
v0.8.1 passed across those packages and HTTP. The corrected binary was handed
to the sole controller owner. Broader package checks and native acceptance
remain separate from this handoff; this entry claims no gameplay result.

## 2026-12-01 ordinary native offer refresh observed

The controller owner reported that the unchanged Light0 Hunter's King tooltip
changed from `Requires Rise of Iron` / `More Info` to `Requires Better Gear` /
`Select`. The ownership gate cleared; the remaining gear requirement prevented
launch at this checkpoint. This is an ownership publication result, not a
campaign gameplay pass.

The actual server update was independently decoded with the native schema.
The compact public receipt is
`progress_logs/ps4-port/roi-campaign-live-offer-receipt.json`. Frame14 is the
ordinary authenticated request with context8, frame15 is account resource
`0x007b` with context9, and frame16 is ordinary `0x0016` with context8 and empty
success payload `00c8`. The account update contains field14 alone, parentflags0,
sequence56, checksum `6b30d2b4`. Native source slots219/220/249/254 all contain
wire3; the independently recovered bias1 decodes each to owned2. Those exact
source slots correspond to runtime flags2669/2670/5021/6029. The receipt retains
only the server account delta and source-snapshot hash; no credential or client
private payload is copied.

Focused race checks passed for DB (4.667s), ShadNet (1.070s) and app (3.011s).
The complete DB/investment/ShadNet/app/HTTP package tests passed. The initial
full BAP run required additional capture/progress fixtures in the isolated
snapshot; those were copied and the BAP package was rerun separately.

## 2026-12-01 final package validation

The full affected-package run passed for DB (22.078s), investment (0.327s),
ShadNet, app (0.438s) and HTTP. After adding the isolated snapshot's dynamically
named capture fixtures, the three remaining BAP failures passed directly
(0.675s). One was the parallel showcase seed's deadline under this many-core
host's default test parallelism. The complete BAP suite then passed with
`go test -parallel=8 -timeout=10m ./v2/internal/bap` (149.252s).

The focused ordinary streaming/purchased-offers run with `-tags=lockorder`
passed (1.371s). Pinned Staticcheck v0.8.1, focused race checks and diff/format
review also passed. These are the affected-package checks for this lane; the
coordinator owns the repository-wide workflow and PostgreSQL matrix. No push
was performed.
