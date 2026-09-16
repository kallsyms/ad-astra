# Account website cleanup and API reference — September 16, 2026

## Changes

- Landing page now contains the Ad Astra heading and sign-in/create card;
  removed the tagline, environment subtitle and preservation footer.
- Extracted the home template into an embedded, formatted HTML file. Updated
  the import and API token descriptions to the requested copy.
- Bungie linked status comes from the saved identity, independent of provider
  availability/token expiry. Hide Connect Bungie.net once linked. Expired
  access has an Authorize character import action in the import card, using
  the existing OAuth/CSRF flow. Removed credential/expiry boilerplate.
- Added expandable RPCN linking instructions, OS configuration locations,
  and an anonymous standalone helper download hosted by the account service.
  The source repository is private, so a raw GitHub URL would not work for
  ordinary users. The `tools/rpcn_link_ticket.py` entry point now wraps the
  same Python implementation embedded in the auth binary.
- The helper's old default CA verification failed against public RPCN's
  self-signed certificate. Compared SHA-256 through the Mac and deployment
  VM network paths and pinned the matching certificate only for the public
  RPCN endpoint. This is operator bootstrapping, not an upstream-published
  certificate assertion. Custom endpoints retain CA verification or explicit
  CA/pin overrides. Unexpected pin changes fail before login credentials.
- Added anonymous `/docs/` and `/docs/openapi.json`. The HTML page derives
  from the checked-in OpenAPI 3.0.3 spec, including environment URLs, bearer
  requirements, examples, schemas and common sandbox controls. No external
  renderer scripts/CDN or OAuth client secrets appear in the response.
- Added bounded metrics route labels for the docs and helper download.

## Verification

- Public RPCN login and ticket issuance succeeded with the saved Mac test
  account while RPCS3 was stopped. Submitted the fresh ticket to an isolated
  local auth service; signature verification and linking succeeded. Deleted
  the generated ticket afterwards. No production account/database changes.
- Downloaded the standalone helper through the actual HTTP route, checked
  attachment headers and byte equality, and ran its CLI outside the repo
  wrapper. Rendered docs and configured Sandbox URL were checked over HTTP.
- Python helper tests: fragmented replies, version/size rejection, pin
  rejection before credentials, and public/custom-host trust isolation pass.
- `go test -race ./v2/internal/accountservice ./v2/internal/observability`
  passes locally. Includes persisted Bungie linked status across valid,
  expired and failed-provider cases, anonymous docs/downloads, private
  consumer-field exclusion, and documented endpoint authentication.
- `go test ./...` and staticcheck v0.8.1 passed in the existing remote source
  workspace on a3950x after syncing the changed Go packages/assets.
- OpenAPI spec validated with `openapi-spec-validator`; `gofmt` and
  `git diff --check` passed.
- Browser skill discovery found no connected browser on this headless Mac.
  No visual browser review was possible; rendered HTML and HTTP form flows
  were verified. Local test service stopped after verification.

This work was not pushed or deployed during this pass.

## September 16 addendum: import result feedback

Replaced the account page's raw import API envelope with a plain completion
message and a yellow warning panel. Each returned warning is rendered as an
escaped HTML list item; zero warnings omit the panel. Already-imported and
application-error responses have separate messages. Flash state is consumed
once and cleared when another import starts. No import/game API contract changed.

Account-service tests passed, including the real form/redirect/render path for
success, warnings, existing imports and rejected results, plus HTML escaping
and flash consumption.
