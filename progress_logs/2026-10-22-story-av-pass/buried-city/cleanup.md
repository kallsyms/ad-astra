# Accepted workspace cleanup

After root accepted the source and validation receipt, the exact remote source
workspace was archived to
`/mnt/nas/srv/tmp/d1-story-av-20261022/assets/buried-city/accepted-source-reviewed/accepted-source.tar.gz`.
The archive is31,771,553bytes with SHA256
`0b7267a0fd205778c43b04615fd6eb2ab70a04f62c246048b64929ef7282a83a`.

An actual extraction verified the exact names, sizes and SHA256 hashes of all
3,993regular files, including all43 accepted tested dependencies. There were no
symlinks. Only after that check, the owned source, extraction check, Go temporary
directory and built server binary were removed. Media, evidence, logs, helpers,
the immutable seed and shared warm cache remain in place.

This addendum leaves the accepted source and validation receipts unchanged.
See [cleanup-receipt.json](cleanup-receipt.json),
[cleanup-restoration-receipt.json](cleanup-restoration-receipt.json) and
[the compressed full source manifest](cleanup-source-manifest.json.gz).
