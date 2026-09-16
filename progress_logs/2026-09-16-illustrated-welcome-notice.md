# Illustrated welcome notice — September 16, 2026

Changed login notices to title `Welcome to Ad Astra`, with native dialog record
`0xbdd0284e` (blue flame, fist and wrench) from the package survey documented in
`notes/server-announcements.md`.

No acknowledged revision: `Welcome Guardian.`, blank line, environment and
commit stamp. Returning after an update: environment and commit stamp, blank
line, then new subjects under `Changes:`. Unchanged revisions remain silent.
The environment is derived from the existing `-sandbox` flag, never a manually
configured display label. Both 511-byte and 269-character limits still apply.
Acknowledgement persistence and account scoping are unchanged.

Full Go tests and staticcheck passed. Tests cover both environment labels,
first-time versus returning text, revision deltas, UTF-8 truncation, exact
wire template ID, dismissal persistence and deferred response ordering.
Initial parallel builds exhausted local disk; deleting only Go build-cache
entries older than one day and serializing tests resolved this without touching
captures or game files.

## Headless visual trial

Used the existing custom RPCS3 on a7950x with `tools/rpcs3ctl.py`, a dedicated
X display, and an isolated server/DB copy. The account's announcement checkpoint
was cleared in the **copied test database** to exercise the welcome case while
retaining initialized display settings. History was exported at `418799f7`.
The test server used `-sandbox`, a loopback dummy OAuth consumer configuration
(no API mutations), and the existing isolated insecure local RPCN research mode.
Production authentication was not changed.

Client ELF provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No new client patches or memory writes. The initial test container inherited a
no-op image entrypoint; restarting it with the server entrypoint resolved the
resulting temporary unavailable-server screen before any notice was delivered.

After restarting the client against the running server, the welcome dialog
rendered at login and dismissed normally with Circle. The follow-up request
persisted `418799f7...`. To exercise the returning case without another full
content-verification cycle, changed only the copied test account checkpoint to
`a2a12ebd...`, then selected its Titan. The post-selection query displayed the
two new commit subjects with the environment/commit stamp and blank line. Circle
again acknowledged the revision and left the character in orbit.

The artwork renders an orange flame and fist/wrench with a blue border. This is
exactly dialog ID `0xbdd0284e`, not a substituted template; the prior static
extraction described it as blue. No client asset changes were necessary.

Durable screenshots and reduced notice-only wire evidence are under
`captures/rpcs3/analysis/20260916-welcome-notice/`. The test used a seeded copied
account solely to retain settings and verify orbit continuation; production
continues to use `-seed none`. The test server/emulator were stopped and the
client's original configuration restored after verification.
