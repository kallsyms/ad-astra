# 2026-09-21: Embedded payload reconstruction

Reviewed production Go payload literals across both server generations and
SignOn/API support, including concatenated hex, base64, and byte arrays.
Replaced the identified messages with native schema records, peer codecs,
tagged SignOn fields, and application-challenge fields. Converted the normalized
unlock catalog to hash/ID records and updated both metadata generators.

Current findings, native addresses, inventory, and limitations are recorded in
`notes/embedded-payload-layouts.md`. Ghidra analysis used the existing retail
1.24 project read-only, with `GhidraDecompileFunction.java`; raw PPC disassembly
supplemented functions whose saved-register helpers obscured the entry point.
No emulator or game binary patches were used.

The six peer blobs share native encoders. In particular, the previously named
control/state/extended-state blobs are a connect request, join request, and a
packet containing both. Local endpoint substitution now changes address fields
before encoding. A one-off comparison against the old offset-based projection
at 10.20.30.40:34567 confirmed identical output for all three packets.

The SignOn configuration's string lengths are varints; replacing the old
BE32-length byte patch also avoids corrupting tags for longer configured URLs.
The 244-byte opaque authentication value inside the SignOn ticket could not be
internally reconstructed: the client copies it without parsing it. Its unchanged
value is explicit in `internal/signon/retail_auth_ticket.bin`, with the known
length prefix encoded by `SessionTicket`. This remains a documented RE gap.

One-off checks compared each serialized output against its original bytes,
including authenticated re-encryption of the legacy challenge. The table below
records those original identities. Temporary full-payload comparison tests were
removed after passing; no new permanent snapshot tests were retained.

| Reference output | Bytes | SHA-256 |
| --- | ---: | --- |
| blackGardenRuntimeTemplate | 155 | `7bc58a12cd9a1dcf952d64a2562990de2a2effc77b13cbd12b332a91c0f87f99` |
| blackGardenClusterTemplate | 155 | `d7996a8c9582d5507c7d4e222cf843758f889770d3d2b9879bc3fee02a5b1d2b` |
| vaultItemTemplate | 155 | `4c48a2e11bbf90560bfe5b6c24ae33eabd309b3cf5f1eff1853da2aae4abcc3a` |
| vaultAccountTemplate | 249 | `8c12edf9fd37715ab7284ee7004640d641ffa77fbc768dd757730d4352343ad5` |
| vaultSelectedTemplate | 238 | `becf9b1cda55e3aa36a0ed30af97e0be8da145319937405e3a222f5e23d4a663` |
| patrolDeltasGlobalActivity | 195 | `d31c3451a641e8f933d7d676bc66688c9f7aaeb1ef4ec18248a60f81a70e9df1` |
| legacyChallenge | 84 | `b4745e874e570e5344981989071a3616cfd80b2f0637e513f10442da2025f1e4` |
| initialQuestProgression | 5630 | `49a3af08946e8945e6d4bc6ae5ab601eb1e5440959f30a1dc2f1c33063f7d9a8` |
| initialQuestCharacter | 87 | `bd585d8168ac4555c2ac434233f930cb3ecbf0d28479c011710f5cb9edf72a47` |
| rahoolDecryption | 4657 | `861b7be250785c5da71609d46b363a6bd91c45c39028f1930ac41a29af893ecc` |
| xanderQuestAcceptance | 4573 | `cd816ff616e3588e11971a96a4c59adefab3f7e04c3711feeaf94f92288868d2` |
| sterlingItemReceived | 518 | `e11d5e3b0da40f33dde84387a13133661b34e6324351c5465f437c0fdf86d263` |
| sterlingContainerClaim | 530 | `4b7f8629d5ad28668a0394f7c401e30f8e225c3dad89e2a4f47f13da26c7b96d` |
| questStep98BA | 4596 | `72a8590dba3fcacba02a2b3f79586a1e234560da04de7245d40d5f62ffec77c4` |
| xanderMembershipBody | 1701 | `8519d66a79e4d1a8b741b06a8a8af670e8ddf3bf193266aa77a3667e3351c12b` |
| xanderPreSelectorBody | 62 | `bedcd8feb6ab40e8414a3f52a1bd5ad1399263dc44c2928cd13be0f108344b69` |
| guardianAdmissionTemplate | 43 | `5ab7abcd5426dbff556a3b89877901e615043fae94100e7c8e309ab6b2534d41` |
| challenge | 29 | `59e64fc06333a2593a197f5e03e5aa756cb32973961913dedff3dc4a7c904247` |
| SignOn content configuration | 544 | `43185dcc463344778531234996dac3d136aa13a655adc9b9585e11ca153a218c` |
| unlock catalog | 9768 | `7f672a28e8acad17d3950a521ede3dca57f27e71827b494ec53a848e6888b47c` |
| Tower QoS | 88 | `8437f46ea762efd988845a08e4f27e482655f1b3157f8754c25d48d74b902bd8` |
| Venus QoS | 85 | `fd91cfc35f55e817d68575e72cd470ea9975c42900bfc53f96d0f48033290ebf` |
| remote-host QoS | 82 | `f0c99541b2114c546f09d68f0a4ffed0927f691db04178a0bebdd1a28ce34598` |
| connect-request | 48 | `805bc544ec147301b9397d0bb8d3a190fde8a1c85771ad57268f9b77e9b36e99` |
| join-request | 196 | `10a7d6a6a332a19cd5d7d3ac75b3320504127b024bf40b7ce77da6dc6f3d8a37` |
| join + connect requests | 242 | `e10a1fbeb2d20d5d69da23ae565acda0c7df39b59ebaba22e7497f68637a1160` |
| authority envelope | 37 | `a04c172c8c489916857630b1eec954e3e665caaeaa7547a58f3990280734de9b` |
| stage-20 address | 36 | `ee9a4cf3cf5558d917c25bc056d2b6684cbfe18dc735ca6854cebdc59dcc8fa2` |
| SignOn session ticket | 248 | `10cee57ec683ccc6540aa17b0b6fb425c0a69cd672260667837a3f17cb99e51e` |

Validation:

- All reference comparisons above passed, plus local endpoint projection.
- `go test -p 2 ./...` passed after clearing the rebuildable Go cache. The first
  full run exhausted local disk space during compilation; limiting build
  parallelism resolved this. A capture hex decoder still used by tests was
  moved into test code after removing its production callers.
- `staticcheck@v0.8.1 ./...`, Go formatting, and `git diff --check` passed.
- Both generated metadata/catalog files were reproduced from the local retail
  ELF and extracted active row; the regenerated catalog matched byte-for-byte.
- The final literal scan found only checksum strings and cryptographic material
  at the audited sizes, apart from the explicitly retained opaque ticket file.
- No emulator gameplay validation, commit, or push was performed.
