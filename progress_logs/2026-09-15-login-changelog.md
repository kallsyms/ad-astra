# Account-scoped login changelog — 2026-09-15

Implemented the native announcement request/response documented in
`notes/server-announcements.md`. Main-stream `0x20` replies now optionally carry
`Ad Astra` and a Git-derived change list in `0x21`; activity streams remain empty.
The ordinary, intro and deferred Director response paths preserve their original
ordering and request contexts.

`account_announcements` stores the last acknowledged full revision per account,
independent of character selection. The next native request after a notice
acknowledges it, then receives an empty response. A disconnected, unacknowledged
session retries next login. Conditional updates prevent stale concurrent
acknowledgements overwriting another session's checkpoint. SQLite/PostgreSQL
migrations and database copying include the new table.

History is read once at startup with go-git. Subjects are newest first, excluding
all ancestors of the checkpoint (including merged branches); a missing checkpoint
uses labelled recent history. Text respects both 511 UTF-8 bytes and the client's
269 BMP character display limit, with `...` when truncated. Non-BMP characters
become `?`, as in the client's converter.

The image build exports a bare repository containing only reachable commit
objects at their original hashes. It excludes file trees/blobs, remotes, hooks,
credentials and unrelated refs. The runtime can inspect history without a Git
executable or network access. CI fetches complete history and the image smoke test
requires successful loading. `-changelog-git-dir` selects the repository (empty
explicitly disables); containers default to `/app/history.git`.

## Verification

- Full `go test ./...` passed against SQLite and PostgreSQL 17.
- Staticcheck v0.8.1 passed.
- Built the real AMD64 d1-server image on a7950x and passed the container smoke
  test (including read-only, non-root operation and history loading).
- Export contained 259 commit objects, no tree/blob objects; ordinary `git log`
  and the Go loader both read the original HEAD `a2a12ebd`.
- Focused tests cover ranges/merges, truncation, disconnected delivery retries,
  acknowledgement, reconnect suppression, subsequent deployments, account and
  character isolation, persistence and stale concurrent acknowledgements.

## Live trial setup

Isolated server/container/SQLite database on a7950x, with the existing custom
RPCS3 build and `tools/rpcs3ctl.py` on a dedicated headless X display. Original
client configuration backed up for restoration; no production service changes.
Used the existing signed-manifest/local-SignOn ELF, whose provenance is
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No new client patches or memory writes.

The fresh demo seed initially hit Porcupine during the first display-preferences
save (`0x02bd`), before character selection. This matches the previously recorded
startup failure in `progress_logs/2026-09-15-story-reward-integration.md`. The
notice had been offered but not acknowledged; the DB checkpoint remained absent.
Retried against the now-initialized account to isolate notice behavior.

## Live results

The initialized-account retry displayed the generated 269-character changelog
at character selection, title `Ad Astra`, commit `a2a12ebd`, newest subjects and
an ellipsis. The default template retains its red error icon. Circle dismissal
at 04:43:17 UTC September 16 caused the next `0x20`; its `0x21` was empty and
`account_announcements` contained the full current revision. Selecting the Titan
then reached orbit, with continued keepalives and no disconnect. The
post-character-selection announcement query also received an empty response.

Restarted RPCS3 and reconnected using the same DB/history. Character selection
appeared without another announcement, and the deterministic menu flow reached
orbit again. Both pre-selection and post-selection notice responses were empty.
A subsequent-deployment delta is covered by the focused test with two real Git
commits; the live runs used the same current revision throughout.

Durable evidence in `captures/rpcs3/analysis/20260915-login-changelog/`:
- `notice.png`: supplied text and native template.
- `orbit-after-dismissal.png`: successful character login after dismissal.
- `reconnect-character.png`: fresh connection without repeated dialog.
- `protocol-summary.json`: only notice packets, timing, keepalive endpoints and
  the acknowledged checkpoint; no login credentials or unrelated wire payloads.

The initial-preferences Porcupine remains a separate known startup issue; the
retry does not establish its cause or fix it. No disconnect was observed from
acknowledging the announcement itself.

Stopped only this trial's emulator/server, restored the prior RPCS3 config, and
removed the temporary PostgreSQL test container/tunnel. Production was not
changed by these trials. Final focused tests additionally verify both immediate
and deferred Director notice response contexts/order, and staticcheck passed
again after adding those tests.
