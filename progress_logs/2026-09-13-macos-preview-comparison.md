# 2026-09-13: preview comparison after the Tower depth correction

User asked whether the Tower fix also resolves the Mac rainbow character
preview and the older progressive red saturation on rotation.

Started fresh Mac and Linux sessions using the preceding Tower comparison's
emulators, servers, and databases. Mac was fully headless; normal deterministic
menu controls selected the Titan and reached orbit. Opened Character with
Start, captured after initial rendering and a 30-second idle, rotated right
for two seconds, waited, rotated left for two seconds, and waited again.
Followed with eight pairs of one-second right/left sweeps and a 30-second idle.

Mac still has a bright multicolor pattern on the chest which Linux lacks.
The pattern remains on returning to the frontal view. Neither session showed
whole-body red saturation in this sequence. The Tower correction therefore
does not fully solve preview rendering; this run cannot establish whether it
changed the separate historical temporal-saturation behavior. Both previews
are dark, so the Linux screenshot is not claimed as hardware-verified absolute
material color. No renderer code or graphics settings changed in this test.

Evidence and configuration are preserved in
`captures/rpcs3/analysis/20260913-macos-preview/README.md`, including input
sequence JSON, timestamped checkpoint logs, and initial/returned/sweep images.
Client ELF provenance is
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Temporary automation and server traces remain at
`.d1/runlogs/macos-preview-20260913/`.

Stopped task-owned Mac RPCS3 PID 24382, Linux RPCS3 PID 429472, and server
PIDs 24376/24379. Disabled the headless marker as
`/tmp/d1-rpcs3-headless-vulkan-v2.disabled-20260913-preview-comparison`.
Preserved existing container/configuration and unrelated repository work.
