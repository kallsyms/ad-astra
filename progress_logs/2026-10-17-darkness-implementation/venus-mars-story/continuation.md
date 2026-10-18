Queen15 delivered both old-claim acknowledgements and the primary acquisition,
then stalled without a source preload. Replaying all77 selected requests
sequentially on unchanged15 does publish that preload with real ownership and
acquisition receipts. The [native boundary receipt](../shared-runtime/native-diagnostics/queen15-first-missing-preload-boundary.json)
therefore remains an unresolved concurrency/topology difference, not an accessor
failure or a recovery pass.

An independent deterministic test proved a separate scheduling defect: holding
the retained Requested mutex across the last acquisition callback drops the
automatic wake. Releasing it supplies no further client input, and the old
source has no publication timer. One explicit diagnostic resumer immediately
publishes the same eligible demand. The original negative remains in the
[contention receipt](../shared-runtime/native-diagnostics/queen15-contention/receipt.json).

The [five-leaf fix](continuation-source-manifest.json) arms the existing source
publication timer when immutable Requested is retained. The same half-second
worker retries missed activity/intent locks and acquisition waits, flushes an
older frozen slot first, and retires only the matching wake on completion,
cancellation or supersession. It creates no request queue and changes no
checkpoint-session, ownership, final Current or fresh-player gate. A retired
worker cannot close its replacement transport. Fatal socket-write policy stays
unchanged; a fake transport test observes that close and frozen demand, without
claiming real socket recovery.

The original private15 contention sequence passes independently after the fix
without a resumer call or new client packet. Maintained tests use the already
sanitized Queen13 full prefix, actual constructors/handlers/writers, both lock
contentions, cancellation and replacement, failed receipts, and later real
Current followed by ordinary publication. [Validation](continuation-validation.json)
separates the initial test-only observer cut from the final normal/race run and
preserves the setup failure. The [complete77-control evidence](continuation/queen15-full-selected-receipt.json)
retains no original private peer descriptor. Native Queen recovery still needs
final Current/State5, fresh owned player readiness, rearm and regained control.
