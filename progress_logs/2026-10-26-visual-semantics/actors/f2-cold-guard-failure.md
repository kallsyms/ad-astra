# 2026-10-26 F2 cold fixture guard failure

Build4's first cold request, `b4-f2-cold-disabled-002`, failed with
`cold target acquired retained authority before writer`. It is a probe failure,
with no semantic negative or Enabled acceptance. Preflight had qualified fresh
Current152, initialized schemas80800868/808005d9, an unbound F2:28, zero native
parent F1:27 membership and the independent original tag parent reference.
`f2-shank-parent-provenance.json` records that source join.

The actual original S05 audit is NAS
`probe/b4-f2-cold-publication-audit-002.json`. Connection3 contained only the
earlier3-bit initializer for F2:28 at frame4102. No requested typed cold record
reached that stream. A later connection5 sent another3-bit initializer at
frame4501 after recovery; that is not the requested Generation1 publication.
The native lifetime changed and a subsequent inspect expired, so retained local
state was not used as a new baseline. The owned emulator/server were stopped.

The private projector calls publication guards before committing its prepared
authority, then the writer/drain validates them again after staging. Build4's
nil-only guard therefore rejected its own staged actor. Build5's request-owned
guard requires absence at preparation, then the exact requested marshaled actor
state, including Generation, during later checks. The parent and full live
scope remain fixed. A new guard cannot adopt already-staged authority. Focused
tests check the accepted boundary and reject missing state, changed generation,
changed Enabled, changed parent quota and new-request reuse. The original
build4 source is preserved; `private-build-receipt-005.json` pins the fix.

Build4 traces remain in their original directory. A frozen copy and hashes are
NAS `server/traces-build4-frozen` and `server/build4-trace-freeze.json`; full
decrypted trace SHA256 is
`d6b926171f04fff08f16bcf2ea6d7de946edc4b27b049fd7acdc44db94ec054e`.
The next launcher uses a unique `server/traces-build5-run001` path and an atomic
`mkdir` that refuses an existing directory before starting the server.

## 2026-10-26 bounded build5 retry

The one fresh-scope retry, `b5-f2-001-cold-disabled`, failed with
`cold actor differs from this request's exact staged authority`. The source
model in the focused test did not qualify the full projector's staging and
deferred-publication boundaries. No further cold fixture build was attempted.
Root directed that cold F2 remain a private-fixture limitation with no semantic
claim and that the next trial use an already-retained device.

NAS `probe/build5-cold-failure/` preserves the exact request, failure/inspect/
parent receipts, original F2 S05 extracts and manifest. Its source trace stays
unchanged at `server/traces-build5-run001/decrypted_bap.jsonl`, SHA256
`3827895a88fe0d110b9336d238a05491062fbbe99ed801bc4a0f84e52ff59250`.
The only F2:28 record after the request was a3-bit initialization reset in the
recovery connection; no requested typed cold seed was published successfully.
The compact tracked manifest is `f2-cold-build5-failure-manifest.json`.

Owned emulator/server were stopped, and the preserved working build4 probe was
selected with a new refuse-existing trace directory,
`server/traces-retained-device-run001`. Its cold action will not be exercised.
