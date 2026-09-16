# September 15: server-controlled announcement dialogs, static RE

User requested headless Ghidra investigation of arbitrary post-login banners,
with all dynamic testing deferred. No RPCS3/server/console run, packet send,
or client patch was performed.

Result: main BAP `0x20/0x21` is a notice-query/response facility with optional
UTF-8 body/title and a required dialog-template hash. The current empty reply
hides this capability. See `notes/server-announcements.md` for the wire layout,
native anchors, capacity limits, lifecycle, and a future test payload.

## Investigation

Read current server/protocol/patching notes first. The existing HTTP `motd`
fallback was not evidence of a client feature. Executable string search found
the CUI alert/load-alert/dialog classes. Followed their registration records,
factory vtables, queue functions and callers in headless Ghidra.

The useful branch was custom-dialog caller `0x0048b920`: it converts two
strings from a small input object. Its caller `0x005b3054` is a BAP response
handler. Following its OPD/vtable and the codec identified `0x21`, protobuf
descriptor `0x013c4080`, and the 648-byte native object. Traced the descriptor
initializer, required-field validation, string length check and UTF-8
conversion to establish limits without live probing.

Checked raw instructions where decompiler output omitted stores: notably
`0x0048b9b0..0x0048b9d0` selects the default or packet-supplied template hash.
The PPC shared-register-save prologue frequently appears nonreturning in this
project; decompiling entry + 8 exposes the continuation body. The first
intermediate alert calls were only property registration, not message handlers.

Followed dismissal tick `0x0048bac0` back into request enqueueing. Internal
ordinal `0x19` maps through `0x0189ade4` to the descriptor for **wire `0x20`**;
it must not be documented as a new wire `0x19` acknowledgment. The request
helper is also called by world-controller callback `0x00367c14`.

Resolved the default template against existing extracted UI-global row and
English bank. It is the Error/Zebra fallback, so a custom title as well as
body is appropriate for the first neutral-text test. This is an existing
dialog layout, not a demonstrated illustrated marketing banner.

An offline scan of all `*bap*.jsonl` files under `captures/ps3/traffic` found
93 server `0x21` rows in 24 exports, all empty. Counts include duplicate
exports. The June 9 capture supplies requests before and after character
selection, making a post-selection matched response a conservative future
test point. No text-bearing capture was invented or inferred from these empty
packets.

## Reproduction and artifacts

Initial Ghidra runs used the root `destiny` project read-only. Intermittent
project-lock conflicts led to a local APFS-cloned project at
`.d1/ghidra-banners-static-20260915/`; no other process was terminated and no
source project annotations were modified.

Command shape:

```sh
/opt/homebrew/opt/ghidra/libexec/support/analyzeHeadless \
  .d1/ghidra-banners-static-20260915 destiny \
  -readOnly -noanalysis -process EBOOT.1.24.elf -scriptPath tools \
  -postScript GhidraDecompileFunction.java \
  0x0047bfa4 0x005b305c 0x0048b928 0x0048bac8 \
  -log /dev/null
```

Also used existing `GhidraFindRefs.java`, `GhidraDumpDataWords.java`,
`GhidraFindStringsXrefs.java` and the previous full ELF disassembly. Wide
string conversion is at `0x000bc234`; protobuf string bounds at `0x00bfc548`.
Generic protobuf descriptor entries are 19 bytes, **not** the unrelated BAP
resource/schema bitstream descriptors.

Raw decompilation and search output remain local under
`.d1/runlogs/server-banners-static-20260915/`. Durable derived evidence is
`progress_logs/evidence/20260915-server-dialogs/static-summary.json`: field
descriptors, selected code/data range digests, per-file capture counts, and
the proposed short synthetic payload. All six compared protocol/consumer
ranges match the pristine 1.24 ELF. Binary hashes are in that evidence file.
The project image uses the capture CA patch recorded in
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`;
this task created no EBOOT/SELF patch and needs no new patch manifest.

Only documentation and reduced static evidence were added. Server behavior is
unchanged. Visual presentation, post-selection timing, input dismissal and
continued gameplay remain explicitly untested.
