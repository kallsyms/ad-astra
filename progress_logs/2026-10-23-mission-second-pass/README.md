# Mission reconstruction second pass

Fresh Sol 6.1 xhigh workers revisit the 39 story/tutorial/special missions and
six standalone film handoffs from the previous story pass. Scope is enemy
populations and wave timing, VO, music, related presentation, and concrete
correctness problems discovered while validating those behaviors. This is
offline work; no RPCS3, commit or push is requested.

The frozen baseline is the accepted final strike-pass source, including its
shared passive actor-availability repair. All 2,599 local source/testdata pins
matched that baseline before dispatch. The prior full Go/build result and final
test-message-only lint successor boundary remain documented in
[strike integration](../2026-10-22-strike-second-pass/integration-final/README.md).

Use the [coordination ledger](coordination.json) for ownership and acceptance,
and the [worker contract](worker-contract.md) for evidence and resource rules.
Prior story reports are evidence to challenge, not conclusions to reproduce.

All 45 reviews are complete. See the [coverage table](coverage.md),
[findings and remaining gaps](synthesis.md), [review lessons](review-lessons.md)
and [combined validation](integration-final/README.md). Fifteen missions receive
implementation corrections; the other reviews strengthen regressions, narrow
evidence claims or retain behavior where a safe change remains unsupported.
