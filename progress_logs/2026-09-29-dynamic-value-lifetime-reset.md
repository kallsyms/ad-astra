# September 29: dynamic sensed value and full lifetime reset

The production DecodeStorySense now accepts the second187-byte C06 in July30
frame54007 (connection25), previously rejected as unsupported type-34
schema8080244d. Type34 is the dynamic-value encoding inside a family4 sensor,
not sensor family34. The first494-byte C06 in that frame is a different row.

Native descriptor0115b6fc has five fields: +00 type3, six bits biased by3;
+01 type2 boolean; +04/+08 type5 signed32 biased by0x80000000; and optional
+0c type11 with four quantized bits and descriptor bounds0..1. The live decoder
preserves +0c as Unknown0CQuantized, including absent versus present-zero.
It does not guess a float conversion or gameplay meaning. A bounded intent
search found no direct descriptor xrefs, raw big-endian pointers, or lis/addi
materializations of the descriptor/schema handle. Read-only Ghidra evidence is
under a7950x:/dev/shm/d1-peer-parity-20260929/sense-value-244d-{refs,descriptor,
fields,tail,consumers}.log. The CA1.24 ELF SHA256 is
c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8;
patch manifest: progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json.
No executable was changed.

The compact independent input fixture is
captures/ps3/analysis/peer-parity-20260929/dynamic-value-244d.json. The normal
regression decodes the captured value and the three following squad records
75179c09:1:20/25/29, all sequence2; it also removes the optional value
structurally and checks truncation rejection. The initial test mistakenly
expected following sequence1; direct bit extraction established sequence2 and
the expectation was corrected. The fixture contains input, not a preserved
server response assertion, and is explicitly copied into the remote checkout
because the source snapshot helper excludes captures. A full July30 C06 survey
now reports no decode failures; the eight fresh passenger records remain exact.

The shared missionCommandRecord now sets reset for complete ActivityLifetimeState
as it already does for complete PassengerSensorState. All222 full lifetime
observations in three independent runs use reset1 and exactly match the typed
full schema: June16 has73, corrected May28 Guardian22, July30 has127. Phases
0/1/3/4/6/7/8 are represented. There were no unparsed S05 rows in this survey.
This is schema/reset evidence, not a claim that reserializing target-derived
values proves causal generation. Native001df644 reads reset at001df7dc and
calls001dbcbc/002785e4 before applying full fields. Sparse optional controllers
retain their previous reset policy. Normal command-transition coverage checks
full retained lifetime values and a nonreset sparse sequence update.

Results timer coupling and Unknown4C4 policy are unchanged. The latter still
retains only Countdown/Results to Results; earlier phase scalar/sample semantics
remain open. This removes the known earlier lifetime reset-bit difference,
not every earlier lifetime value or companion-window difference.

Exact source:1225 files, manifest
5316554d646c2db5c4b14f8802a62cb91852eec7bc271e6b88cfb98496f58e78.
Compact file hashes, capture hashes, counts and check receipts are in
captures/ps3/analysis/peer-parity-20260929/decoder-lifetime-proof.json.
Remote check logs are under a3950x:/home/nickgregory/d1-generated-acceptance-20260926:

- decoder-lifetime-full.log: full BAP17.605s.
- decoder-lifetime-race.log: affected decoder/lifetime/results/delivery/idle5.352s.
- decoder-lifetime-static.log: pinned staticcheckv0.8.1, offlineaudit, clean.
- decoder-lifetime-audit.log:222-record survey and preserved three complete
  actual elapsed-results selected-account windows,1.464s.
- decoder-lifetime-c06-corpus.log: July30 input/sensed survey,0.809s.
- decoder-lifetime-passenger.log: earlier-state fresh record and attach/release
  records remain exact2/2,0.750s; whole selected windows remain0/2.

All700 Go files format cleanly; git diff --check passes. Two survey setup
attempts used incorrect capture paths (package-relative path, then a July27
decoded path that does not exist); no production change was made for them.
Full native baseline validation follows this checkpoint. Walker companions,
Ishtar cross-stream/retained-local windows, captured BAP framing/encryption and
Mars exit classification remain queued; this checkpoint does not close them.
