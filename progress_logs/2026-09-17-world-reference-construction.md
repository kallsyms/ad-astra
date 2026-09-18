# Native C15 world-reference construction

Read-only follow-up to Warmind J's48/86308fe4 request. Used local
`.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`,
with patch provenance
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Headless Ghidra opened the existing project read-only; instruction conclusions
were checked with Capstone because save/restore stubs truncate some functions.
No emulator access or runtime change.

The current model and compact evidence are recorded in
`notes/client-world-architecture-static-re.md` and
`progress_logs/mission-input-20260917-evidence/world-reference-construction.json`.
The normal-z-leg builder accepts independent target and hash inputs, with
separate connection-member selectors upstream. There is no recovered server
allocation request here. The root agent independently found the two named
FNV dictionary preimages and audited outgoing J memberships; neither result
is represented as a recovered exact package connection record.

This corrects a diagnostic assumption, not the saved observation: J did
request48/86308fe4. Calling the hash an intrinsic Shore world identity was
too strong. A reverse corridor crossing is plausible under the native
builder, and the current server's forward-only classifier can miss it.
Legitimate reverse membership, peer reservation and ownership handling still
need their own state-machine implementation/validation; this audit adds none.

The bounded scan of the existing Restoration extracted-tag subset found no
raw occurrence of either86308fe4 or a9276ae3. No bulk package extraction or
new capture search was performed.
