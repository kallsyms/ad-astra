# Operator dialog investigation — September 16, 2026

Requested an OS-admin-only CLI broadcast of the native title/body dialog, with
an extensible control channel. During the work the user clarified that a quick
RE investigation and a notes entry were sufficient if unsolicited notices were
not available.

## Findings

Resolved the 13-entry native push table and its constructor/vtables in headless
Ghidra against PS3 1.24. `0x21` is not a registered push. The outer `0xab`
handler uses the same table, so wrapping `0x21` is not a demonstrated workaround.
Traced `0x2f` to a named NAT-punch queue and `0x1b` to the previously documented
counted profile buffer; neither established a UI notification. Current addresses
and limitations are recorded in `notes/server-announcements.md`.

## Prototype and trial

Built a generic, versioned JSON command channel over a Unix socket with a
private directory, strict ownership/mode checks, exclusive advisory lock,
non-socket/symlink rejection, bounded requests and deadlines. Added a temporary
`admin wall` client, native string validation, bounded per-main-session queues,
and an experiment retaining an empty announcement request. Activity streams
were excluded to avoid duplicate dialogs. No public route or port was added.

Focused transport, application, announcement and queue tests passed. However,
the headless RPCS3 trial on a7950x failed with Weasel immediately after the
initial announcement query was withheld. Client context 7 was retained;
context 8 continued through `0x15/0x16`, then the connection closed. An A/B
baseline disabling the operator path and restoring normal replies reached the
Titan character selector with the same DB and emulator process. The baseline
was stopped cleanly from character selection; no in-world operator notice was
verified. This was not an unsolicited-`0x21` or `0xab` injection test.

Both trials used isolated server address `172.30.13.9`. They produced existing
alternate-source NAT-probe warnings and slow content verification before BAP;
the normal-reply baseline nevertheless succeeded. No live VM sessions or DB
were used or modified. RPCS3 ran headlessly in `d1-tower-pair-1-20260913`, using
its custom `/run/rpcs3` and the standard `tools/rpcs3ctl.py` controls. ELF
provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

The failing delivery experiment and the unshipped CLI/IPC prototype were removed
from the working production code. A local prototype copy and full static output
remain in ignored `.d1/runlogs/operator-wall-20260916/` for convenience only;
they are not a durable implementation. Reduced, non-secret wire timing and ID
sequences are tracked in
`progress_logs/evidence/20260916-operator-dialogs/trial-summary.json`.

Stopped the research emulator and both research server containers, restored the
client's original network configuration, and verified RPCS3 was no longer
running. Unrelated 60 FPS research files and changes were preserved. No
production push/deployment was performed.
