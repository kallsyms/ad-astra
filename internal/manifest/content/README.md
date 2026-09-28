# PS3 content metadata

`ps3-51273.json` is a normalized `manifest.Document`, serialized and validated by
`internal/manifest/document.go`. It describes the supported content registration
set, not a saved HTTP/protocol response. Package header IDs are unsigned 64-bit
integers; editors must preserve their exact values and array ordering.

Provenance: `captures/ps3/content/cdn-manifest-51273.pb`, SHA256
`71b93e17069eeaa6288da7ceb4abc12a295fe5dea887dd33d8de1a875d3203c0`.
The original HTTP metadata records content version 51273, Last-Modified
2016-07-27, retrieved 2026-05-28. Its required 35 entitlements, 855 package
registrations and GUID have been decoded individually. The named signature is
retained cryptographic metadata, not an encoded response body.

`manifest-signing-public.pem` is the public RSA verification key from the PS3
1.24 client at native address `012b8160`. The signature independently verifies
as RSA-PSS/SHA256 with a 16-byte salt. The server has no signing key; editing
signed metadata makes validation fail. Explicit unsigned custom catalogs omit
`signature` and require the corresponding existing client configuration.

See `notes/content-manifest.md` and
`progress_logs/2026-09-26-content-manifest-generation.md` for native layouts,
unknown members, validation and remaining live acceptance work.
