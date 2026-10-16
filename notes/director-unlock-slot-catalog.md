# Director And Unlock-Flag Slot Catalog

This is a generated, evidence-qualified naming catalog for the active Destiny 1.24 PS3 selected-character unlock source. The package source rows contain no canonical names. Each derived name below means only **used by this known consumer**; it is not yet a claim that the slot exclusively controls that feature.

The catalog labels **339 of 1628** selected-character source slots: every mapped runtime flag referenced by the 144 active Director compound expressions and 2 inline Director group expressions, every mapped runtime flag in the 128 active Activity-node simple-requirement records, and every selected-character public flag referenced through a flag-named field in the checked public manifest.

## Inputs And Coverage

The separate October 16 research inventory adds installed vendor and full
Director group contexts, bringing combined reference coverage to 757 slots.
It preserves expression polarity and unresolved namespaces; it does not change
the 339-entry server naming catalog generated here. See
`notes/unlock-expression-contexts.md` and `tools/package_unlock_contexts.py`.

- Active source map: `0x80a5f249`, SHA-256 `c94b217f8b694a821863a0bfb18df2889437d2621bc225627d92c6470eb32a95`.
- Active compound-expression row: `0x80a5f219`, SHA-256 `cf85c5f7e09e25f6d975d7b4df2e48337c27fd60780dd771febe8fa9394952d6`.
- Active Director group-ref rows: 22 `0x80801e7b` rows, normalized set SHA-256 `ef5787bbcaf659a295146ae3651223542b846df1596e8168e227f678d0ca6539`.
- Active Activity-node row: `0x80a60d9f`, SHA-256 `9081ce0817fb51efaa5f6c8bcf2fa96bd2864e6768c704f043dc765c0c10ed48`.
- Bungie world manifest version `88857.20.11.05.1145-2`, SHA-256 `3ce3f398ff6f5b209e7690565bdfd6859f7dbb1e1ea3754dcd70984a3a4ee262`; scanned 17399 definition rows and found 455 matching flag references outside the bare unlock-definition table.
- Public manifest names are labels for hashes used by the active PS3 rows, not proof that the public expression is byte-identical to the active package expression.

Regenerate this file and the server-side catalog with `tools/generate_director_unlock_slot_catalog.py`; the exact command is documented in `tools/README.md`.

Related-build generated Bungie types now provide one exact FNV1 preimage for
an otherwise unnamed compound expression: `0xa6ada445 = black_market`. In D1,
that hash is Director compound expression 35 and step 0 maps to runtime unlock
ID `0x0b08`. This names the expression relationship, not necessarily the
exclusive purpose of slot `0x0b08`; see
`notes/newer-bungie-types-cross-title-re.md`.

## Named Source Slots

| Source slot | Public hash | Runtime ID | Derived name / used by | Evidence classes |
| ---: | ---: | ---: | --- | --- |
| 18 | `0xfda0817a` | `0x004b` | Director compound expression 0 (0xe89f3051) | compound expression x1 |
| 23 | `0x50f3fa49` | `0x0065` | Activity "Patrol Cosmodrome" (completionFlagHash); Activity "Patrol the Cosmodrome" (completionFlagHash) | manifest reference x2 |
| 24 | `0x75e3fcdb` | `0x0066` | Activity "Patrol Mars" (completionFlagHash) | manifest reference x2 |
| 25 | `0x08a787d3` | `0x0067` | Activity "Patrol the Moon" (completionFlagHash) | manifest reference x2 |
| 26 | `0x0756c1af` | `0x0068` | Activity "Patrol Venus" (completionFlagHash) | manifest reference x2 |
| 36 | `0x3cfa3501` | `0x007d` | Activity "Vault of Glass" (completionFlagHash) | manifest reference x1 |
| 37 | `0x7d30f0c8` | `0x007e` | Activity "Vault of Glass" (completionFlagHash) | manifest reference x3 |
| 38 | `0xceb17d17` | `0x007f` | Activity "Vault of Glass" (completionFlagHash) | manifest reference x1 |
| 39 | `0xe6b2aa01` | `0x0081` | Activity "Destiny Credits" (completionFlagHash) | manifest reference x1 |
| 40 | `0xbb9062da` | `0x0082` | Activity "A Guardian Rises" (completionFlagHash) | manifest reference x1 |
| 41 | `0x9b5f5a52` | `0x0083` | Activity "A Guardian Rises" (completionFlagHash) | manifest reference x1 |
| 42 | `0xd0eafb80` | `0x0084` | Activity "Restoration" (completionFlagHash) | manifest reference x2 |
| 43 | `0xfb8e73af` | `0x0086` | Activity "The Dark Within" (completionFlagHash) | manifest reference x3 |
| 44 | `0x32c8eb1a` | `0x0088` | Activity "The Warmind" (completionFlagHash) | manifest reference x3 |
| 46 | `0x5a0fd54c` | `0x008c` | Activity "The Last Array" (completionFlagHash) | manifest reference x4 |
| 48 | `0xd4139425` | `0x0090` | Activity "Exclusion Zone" (completionFlagHash) | manifest reference x3 |
| 50 | `0xf2c0fb3b` | `0x0094` | Activity "The Buried City" (completionFlagHash) | manifest reference x4 |
| 52 | `0xcbaeabf9` | `0x0098` | Activity "The Garden's Spire" (completionFlagHash) | manifest reference x4 |
| 53 | `0x667e29e0` | `0x009a` | Activity "A Rising Tide" (completionFlagHash) | manifest reference x4 |
| 54 | `0xe8f9050f` | `0x009c` | Activity "The Black Garden" (completionFlagHash) | manifest reference x4 |
| 55 | `0xc4579167` | `0x009e` | Activity "A Hero's Return" (completionFlagHash) | manifest reference x1 |
| 56 | `0xfc068601` | `0x009f` | Ocean of Storms, Moon book visibility; Activity "The Dark Beyond" (completionFlagHash) | book visibility x1, manifest reference x3 |
| 57 | `0x8dbdce17` | `0x00a1` | Activity "The World's Grave" (completionFlagHash); Director compound expression 7 (0xf3b26f48) | compound expression x1, manifest reference x3 |
| 58 | `0x601252ce` | `0x00a3` | Activity "The Sword of Crota" (completionFlagHash) | manifest reference x4 |
| 59 | `0xabaea74d` | `0x00a5` | Activity "Chamber of Night" (completionFlagHash) | manifest reference x4 |
| 60 | `0x0f3b0eb4` | `0x00a7` | Activity "Shrine of Oryx" (completionFlagHash) | manifest reference x4 |
| 62 | `0x8e61ff49` | `0x00aa` | Ishtar Sink, Venus book visibility; The Reef, Asteroid Belt book visibility; Activity "A Stranger's Call" (completionFlagHash) | book visibility x2, manifest reference x3 |
| 63 | `0xa9074e61` | `0x00ac` | Activity "The Awoken" (completionFlagHash) | manifest reference x1 |
| 64 | `0x7e0f5530` | `0x00ad` | Activity "Ishtar Collective" (completionFlagHash) | manifest reference x3 |
| 67 | `0x50876575` | `0x00b3` | Activity "The Archive" (completionFlagHash) | manifest reference x4 |
| 68 | `0x354e44bc` | `0x00b5` | Activity "Scourge of Winter" (completionFlagHash) | manifest reference x4 |
| 69 | `0xaa782a8b` | `0x00b7` | Activity "Eye of a Gate Lord" (completionFlagHash) | manifest reference x4 |
| 70 | `0xc08af40b` | `0x00b9` | Meridian Bay, Mars book visibility; Activity "A Key Awaits" (completionFlagHash); Director compound expression 116 (0x163ab17a) | book visibility x1, compound expression x1, manifest reference x1 |
| 71 | `0x8b589f41` | `0x00ba` | Activity "The Devils' Lair" (completionFlagHash) | manifest reference x6 |
| 78 | `0x31e97e03` | `0x00c1` | Activity "Dust Palace" (completionFlagHash) | manifest reference x6 |
| 82 | `0xeb6059ae` | `0x00c5` | Activity "Cerberus Vae III" (completionFlagHash) | manifest reference x6 |
| 85 | `0x5b5815cb` | `0x00c8` | Activity "The Summoning Pits" (completionFlagHash) | manifest reference x6 |
| 88 | `0x5b25cce7` | `0x00cb` | Activity "The Nexus" (completionFlagHash) | manifest reference x6 |
| 91 | `0xfefce6d2` | `0x00ce` | Activity "Winter's Run" (completionFlagHash) | manifest reference x6 |
| 106 | `0xabacec9e` | `0x00e8` | Activity "Crota's End" (completionFlagHash) | manifest reference x1 |
| 107 | `0x665092f3` | `0x00ea` | Activity "Crota's End" (completionFlagHash) | manifest reference x3 |
| 108 | `0x6387b903` | `0x00ed` | Activity "Siege of the Warmind" (completionFlagHash) | manifest reference x4 |
| 113 | `0x759ce328` | `0x00f3` | Activity "The Wakening" (completionFlagHash) | manifest reference x4 |
| 118 | `0x1615d507` | `0x00f9` | Activity "Fist of Crota" (completionFlagHash) | manifest reference x3 |
| 126 | `0x6f9f5e59` | `0x0101` | Activity "The Will of Crota" (completionFlagHash) | manifest reference x11 |
| 129 | `0xaaf5179e` | `0x0104` | Activity "The Undying Mind" (completionFlagHash) | manifest reference x6 |
| 145 | `0x985a92b4` | `0x0123` | Activity "Prison of Elders" (completionFlagHash) | manifest reference x1 |
| 146 | `0x45e875a0` | `0x0124` | Activity "The Ruling House" (completionFlagHash) | manifest reference x4 |
| 147 | `0x366d5320` | `0x0126` | Activity "A Kell Rising" (completionFlagHash) | manifest reference x3 |
| 148 | `0x323302c3` | `0x0128` | Activity "Queen's Ransom" (completionFlagHash) | manifest reference x4 |
| 149 | `0x90eb5971` | `0x012a` | Activity "The Silent Fang" (completionFlagHash) | manifest reference x3 |
| 150 | `0x3e643c0a` | `0x012b` | Activity "The Archon-Slayer" (completionFlagHash) | manifest reference x1 |
| 151 | `0xd8e35c50` | `0x012c` | Activity "Wolves' Gambit" (completionFlagHash) | manifest reference x3 |
| 153 | `0x6341290a` | `0x012e` | Activity "The Shadow Thief" (completionFlagHash) | manifest reference x11 |
| 424 | `0xf97e5cc2` | `0x07ad` | Activity "Weekly Heroic Strike" (completionFlagHash) | manifest reference x10 |
| 425 | `0xf97e5cc3` | `0x07ae` | Activity "Weekly Heroic Strike" (completionFlagHash) | manifest reference x10 |
| 426 | `0xf97e5cc0` | `0x07af` | Activity "Weekly Heroic Strike" (completionFlagHash) | manifest reference x10 |
| 427 | `0xf97e5cc1` | `0x07b0` | Activity "Weekly Nightfall Strike" (completionFlagHash) | manifest reference x10 |
| 469 | `0x1dd579f0` | `0x0929` | Director node 0x010e: Dreadnaught, Rings of Saturn / Regicide | node requirement x1 |
| 470 | `0x1dd579f1` | `0x092a` | Director node 0x010e: Dreadnaught, Rings of Saturn / Regicide | node requirement x1 |
| 477 | `0x7445b0e7` | `0x0931` | Director node 0x000f: Ocean of Storms, Moon / Crota's End | node requirement x1 |
| 478 | `0x7445b0e6` | `0x0932` | Director node 0x000f: Ocean of Storms, Moon / Crota's End | node requirement x1 |
| 479 | `0x7445b0e5` | `0x0933` | Director node 0x000f: Ocean of Storms, Moon / Crota's End | node requirement x1 |
| 480 | `0x7445b0e4` | `0x0934` | Director node 0x000f: Ocean of Storms, Moon / Crota's End | node requirement x1 |
| 481 | `0x7445b0e3` | `0x0935` | Director node 0x000f: Ocean of Storms, Moon / Crota's End | node requirement x1 |
| 482 | `0x7445b0e2` | `0x0936` | Director node 0x000f: Ocean of Storms, Moon / Crota's End | node requirement x1 |
| 483 | `0x83ccf17a` | `0x0937` | Director node 0x0010: Crota's End | node requirement x1 |
| 484 | `0x83ccf17b` | `0x0938` | Director node 0x0010: Crota's End | node requirement x1 |
| 485 | `0x83ccf178` | `0x0939` | Director node 0x0010: Crota's End | node requirement x1 |
| 486 | `0x83ccf179` | `0x093a` | Director node 0x0010: Crota's End | node requirement x1 |
| 487 | `0x83ccf17e` | `0x093b` | Director node 0x0010: Crota's End | node requirement x1 |
| 488 | `0x83ccf17f` | `0x093c` | Director node 0x0010: Crota's End | node requirement x1 |
| 495 | `0x76f67d01` | `0x0943` | Director node 0x000c: Ishtar Sink, Venus / Vault of Glass | node requirement x1 |
| 496 | `0x76f67d00` | `0x0944` | Director node 0x000c: Ishtar Sink, Venus / Vault of Glass | node requirement x1 |
| 497 | `0x76f67d03` | `0x0945` | Director node 0x000c: Ishtar Sink, Venus / Vault of Glass | node requirement x1 |
| 498 | `0x76f67d02` | `0x0946` | Director node 0x000c: Ishtar Sink, Venus / Vault of Glass | node requirement x1 |
| 499 | `0x76f67d05` | `0x0947` | Director node 0x000c: Ishtar Sink, Venus / Vault of Glass | node requirement x1 |
| 500 | `0x76f67d04` | `0x0948` | Director node 0x000c: Ishtar Sink, Venus / Vault of Glass | node requirement x1 |
| 501 | `0x76f67d07` | `0x0949` | Director node 0x000c: Ishtar Sink, Venus / Vault of Glass | node requirement x1 |
| 502 | `0x76f67d06` | `0x094a` | Director node 0x000c: Ishtar Sink, Venus / Vault of Glass | node requirement x1 |
| 503 | `0x76f67d09` | `0x094b` | Director node 0x000c: Ishtar Sink, Venus / Vault of Glass | node requirement x1 |
| 504 | `0x76f67d08` | `0x094c` | Director node 0x000c: Ishtar Sink, Venus / Vault of Glass | node requirement x1 |
| 505 | `0x1df3e298` | `0x094d` | Director node 0x000d: Vault of Glass | node requirement x1 |
| 506 | `0x1df3e299` | `0x094e` | Director node 0x000d: Vault of Glass | node requirement x1 |
| 507 | `0x1df3e29a` | `0x094f` | Director node 0x000d: Vault of Glass | node requirement x1 |
| 508 | `0x1df3e29b` | `0x0950` | Director node 0x000d: Vault of Glass | node requirement x1 |
| 509 | `0x1df3e29c` | `0x0951` | Director node 0x000d: Vault of Glass | node requirement x1 |
| 510 | `0x1df3e29d` | `0x0952` | Director node 0x000d: Vault of Glass | node requirement x1 |
| 511 | `0x1df3e29e` | `0x0953` | Director node 0x000d: Vault of Glass | node requirement x1 |
| 512 | `0x1df3e29f` | `0x0954` | Director node 0x000d: Vault of Glass | node requirement x1 |
| 513 | `0x1df3e290` | `0x0955` | Director node 0x000d: Vault of Glass | node requirement x1 |
| 514 | `0x1df3e291` | `0x0956` | Director node 0x000d: Vault of Glass | node requirement x1 |
| 515 | `0x69108dbf` | `0x0957` | Director node 0x000e: Vault of Glass | node requirement x1 |
| 516 | `0x69108dbe` | `0x0958` | Director node 0x000e: Vault of Glass | node requirement x1 |
| 517 | `0x69108dbd` | `0x0959` | Director node 0x000e: Vault of Glass | node requirement x1 |
| 518 | `0x69108dbc` | `0x095a` | Director node 0x000e: Vault of Glass | node requirement x1 |
| 519 | `0x69108dbb` | `0x095b` | Director node 0x000e: Vault of Glass | node requirement x1 |
| 520 | `0x69108dba` | `0x095c` | Director node 0x000e: Vault of Glass | node requirement x1 |
| 521 | `0x69108db9` | `0x095d` | Director node 0x000e: Vault of Glass | node requirement x1 |
| 522 | `0x69108db8` | `0x095e` | Director node 0x000e: Vault of Glass | node requirement x1 |
| 523 | `0x69108db7` | `0x095f` | Director node 0x000e: Vault of Glass | node requirement x1 |
| 524 | `0x69108db6` | `0x0960` | Director node 0x000e: Vault of Glass | node requirement x1 |
| 525 | `0x68805c84` | `0x0961` | Director node 0x00a1: Old Russia, Earth / A Guardian Rises | node requirement x1 |
| 526 | `0x68805c85` | `0x0962` | Director node 0x00a1: Old Russia, Earth / A Guardian Rises | node requirement x1 |
| 527 | `0xcb1b4bee` | `0x0963` | Director node 0x00a3: Old Russia, Earth / Restoration | node requirement x1 |
| 528 | `0x17f968ea` | `0x0964` | Director node 0x00a5: Old Russia, Earth / The Dark Within | node requirement x1 |
| 529 | `0xdfa0a778` | `0x0965` | Director node 0x00a5: Old Russia, Earth / The Dark Within | node requirement x1 |
| 530 | `0xb68ac953` | `0x0966` | Director node 0x00a7: Old Russia, Earth / The Warmind | node requirement x1 |
| 531 | `0xd1bdb813` | `0x0967` | Director node 0x00a7: Old Russia, Earth / The Warmind | node requirement x1 |
| 532 | `0x0f12f002` | `0x0968` | Director node 0x00a7: Old Russia, Earth / The Warmind | node requirement x1 |
| 533 | `0xd37d40d0` | `0x0969` | Director node 0x00a7: Old Russia, Earth / The Warmind | node requirement x1 |
| 534 | `0xf192eea6` | `0x096a` | Director node 0x00a7: Old Russia, Earth / The Warmind | node requirement x1 |
| 535 | `0xf192eea7` | `0x096b` | Director node 0x00a7: Old Russia, Earth / The Warmind | node requirement x1 |
| 536 | `0xe1860d35` | `0x096c` | Director node 0x00a9: Old Russia, Earth / The Last Array | node requirement x1 |
| 537 | `0xe2c94129` | `0x096d` | Director node 0x00a9: Old Russia, Earth / The Last Array | node requirement x1 |
| 538 | `0x7dc673ec` | `0x096e` | Director node 0x00a9: Old Russia, Earth / The Last Array | node requirement x1 |
| 539 | `0x2703972e` | `0x096f` | Director node 0x00a9: Old Russia, Earth / The Last Array | node requirement x1 |
| 540 | `0x0af4f1c0` | `0x0970` | Director node 0x00a9: Old Russia, Earth / The Last Array | node requirement x1 |
| 546 | `0x7d6ba53f` | `0x0976` | Director node 0x00ce: Old Russia, Earth / Siege of the Warmind | node requirement x1 |
| 547 | `0x15195e67` | `0x0977` | Director node 0x00ce: Old Russia, Earth / Siege of the Warmind | node requirement x1 |
| 555 | `0x11b33610` | `0x097f` | Director node 0x00c1: Meridian Bay, Mars / Exclusion Zone | node requirement x1 |
| 556 | `0xd6746c1a` | `0x0980` | Director node 0x00c1: Meridian Bay, Mars / Exclusion Zone | node requirement x1 |
| 557 | `0x50e73ef1` | `0x0981` | Director node 0x00c3: Meridian Bay, Mars / The Buried City | node requirement x1 |
| 558 | `0x50e73ef0` | `0x0982` | Director node 0x00c3: Meridian Bay, Mars / The Buried City | node requirement x1 |
| 559 | `0xd0fd962b` | `0x0983` | Director node 0x00c5: Meridian Bay, Mars / The Garden's Spire | node requirement x1 |
| 560 | `0xd0fd962a` | `0x0984` | Director node 0x00c5: Meridian Bay, Mars / The Garden's Spire | node requirement x1 |
| 561 | `0xd0fd9629` | `0x0985` | Director node 0x00c5: Meridian Bay, Mars / The Garden's Spire | node requirement x1 |
| 562 | `0x43ec278e` | `0x0986` | Director node 0x00c7: Meridian Bay, Mars / A Rising Tide | node requirement x1 |
| 563 | `0x43ec278f` | `0x0987` | Director node 0x00c7: Meridian Bay, Mars / A Rising Tide | node requirement x1 |
| 564 | `0x9986d34a` | `0x0988` | Director node 0x00c9: Meridian Bay, Mars / The Black Garden | node requirement x1 |
| 565 | `0xfa12b558` | `0x0989` | Director node 0x00c9: Meridian Bay, Mars / The Black Garden | node requirement x1 |
| 566 | `0xc53045db` | `0x098a` | Director node 0x00c9: Meridian Bay, Mars / The Black Garden | node requirement x1 |
| 567 | `0xbfe4585b` | `0x098b` | Director node 0x00c9: Meridian Bay, Mars / The Black Garden | node requirement x1 |
| 568 | `0x0956e1f0` | `0x098c` | Director node 0x00c9: Meridian Bay, Mars / The Black Garden | node requirement x1 |
| 569 | `0x27831c7a` | `0x098d` | Director node 0x00c9: Meridian Bay, Mars / The Black Garden | node requirement x1 |
| 570 | `0xd5f9d73c` | `0x098e` | Director node 0x00ab: Ocean of Storms, Moon / The Dark Beyond | node requirement x1 |
| 571 | `0x442b321e` | `0x098f` | Director node 0x00ab: Ocean of Storms, Moon / The Dark Beyond | node requirement x1 |
| 572 | `0x568a0af2` | `0x0990` | Director node 0x00ab: Ocean of Storms, Moon / The Dark Beyond | node requirement x1 |
| 573 | `0xec95c535` | `0x0991` | Director node 0x00ad: Ocean of Storms, Moon / The World's Grave | node requirement x1 |
| 574 | `0x307aab43` | `0x0992` | Director node 0x00ad: Ocean of Storms, Moon / The World's Grave | node requirement x1 |
| 575 | `0x4f77f423` | `0x0993` | Director node 0x00ad: Ocean of Storms, Moon / The World's Grave | node requirement x1 |
| 576 | `0xc0f3e150` | `0x0994` | Director node 0x00af: Ocean of Storms, Moon / The Sword of Crota | node requirement x1 |
| 577 | `0x810c9dd7` | `0x0995` | Director node 0x00b1: Ocean of Storms, Moon / Chamber of Night | node requirement x1 |
| 578 | `0x810c9dd6` | `0x0996` | Director node 0x00b1: Ocean of Storms, Moon / Chamber of Night | node requirement x1 |
| 579 | `0xe0db839d` | `0x0997` | Director node 0x00b3: Ocean of Storms, Moon / Shrine of Oryx | node requirement x1 |
| 580 | `0x55baf1d1` | `0x0998` | Director node 0x00b3: Ocean of Storms, Moon / Shrine of Oryx | node requirement x1 |
| 581 | `0xfd0eb934` | `0x0999` | Director node 0x00b3: Ocean of Storms, Moon / Shrine of Oryx | node requirement x1 |
| 582 | `0x94a64a16` | `0x099a` | Director node 0x00b3: Ocean of Storms, Moon / Shrine of Oryx | node requirement x1 |
| 583 | `0xc300f43f` | `0x099b` | Director node 0x00b3: Ocean of Storms, Moon / Shrine of Oryx | node requirement x1 |
| 584 | `0x037c3367` | `0x099c` | Director node 0x00b3: Ocean of Storms, Moon / Shrine of Oryx | node requirement x1 |
| 585 | `0xd29161d9` | `0x099d` | Director node 0x00d0: Ocean of Storms, Moon / The Wakening | node requirement x1 |
| 586 | `0xd29161d8` | `0x099e` | Director node 0x00d0: Ocean of Storms, Moon / The Wakening | node requirement x1 |
| 587 | `0xd29161db` | `0x099f` | Director node 0x00d0: Ocean of Storms, Moon / The Wakening | node requirement x1 |
| 588 | `0xd29161da` | `0x09a0` | Director node 0x00d0: Ocean of Storms, Moon / The Wakening | node requirement x1 |
| 589 | `0xc337d35b` | `0x09a1` | Director node 0x00b5: Ishtar Sink, Venus / A Stranger's Call | node requirement x1 |
| 590 | `0xc337d35a` | `0x09a2` | Director node 0x00b5: Ishtar Sink, Venus / A Stranger's Call | node requirement x1 |
| 591 | `0xca5e4fbe` | `0x09a3` | Director node 0x00b8: Ishtar Sink, Venus / Ishtar Collective | node requirement x1 |
| 592 | `0xca5e4fbf` | `0x09a4` | Director node 0x00b8: Ishtar Sink, Venus / Ishtar Collective | node requirement x1 |
| 595 | `0xfec7ba5f` | `0x09a7` | Director node 0x00ba: Ishtar Sink, Venus / The Archive | node requirement x1 |
| 596 | `0xfec7ba5e` | `0x09a8` | Director node 0x00ba: Ishtar Sink, Venus / The Archive | node requirement x1 |
| 597 | `0xcc7a2392` | `0x09a9` | Director node 0x00bc: Ishtar Sink, Venus / Scourge of Winter | node requirement x1 |
| 598 | `0xcc7a2393` | `0x09aa` | Director node 0x00bc: Ishtar Sink, Venus / Scourge of Winter | node requirement x1 |
| 599 | `0xcc7a2390` | `0x09ab` | Director node 0x00bc: Ishtar Sink, Venus / Scourge of Winter | node requirement x1 |
| 600 | `0x26777256` | `0x09ac` | Director node 0x00be: Ishtar Sink, Venus / Eye of a Gate Lord | node requirement x1 |
| 601 | `0x1566a3dc` | `0x09ad` | Director node 0x00be: Ishtar Sink, Venus / Eye of a Gate Lord | node requirement x1 |
| 602 | `0x63e8b7a0` | `0x09ae` | Director node 0x00be: Ishtar Sink, Venus / Eye of a Gate Lord | node requirement x1 |
| 603 | `0x63e8b7a3` | `0x09af` | Director node 0x00be: Ishtar Sink, Venus / Eye of a Gate Lord | node requirement x1 |
| 722 | `0xf72ce97e` | `0x0ba1` | Activity "Broken Legion" (completionFlagHash) | manifest reference x2 |
| 723 | `0x86789f7e` | `0x0ba2` | Activity "The Forever Eater" (completionFlagHash) | manifest reference x2 |
| 724 | `0xa98316d3` | `0x0ba3` | Activity "Machine Wrath" (completionFlagHash) | manifest reference x2 |
| 725 | `0x98df61f0` | `0x0ba4` | Activity "Cult of the Worm" (completionFlagHash) | manifest reference x2 |
| 726 | `0x798d619e` | `0x0ba5` | Activity "Urrox's Grudge" (completionFlagHash) | manifest reference x2 |
| 727 | `0x445d756a` | `0x0ba6` | Activity "Skolas's Revenge" (completionFlagHash) | manifest reference x1 |
| 728 | `0xea3a848a` | `0x0bd5` | Director node 0x00d3: Ishtar Sink, Venus / A Kell Rising | node requirement x1 |
| 729 | `0xfdf4c8d4` | `0x0bd6` | Director node 0x00d3: Ishtar Sink, Venus / A Kell Rising | node requirement x1 |
| 730 | `0x7a871a36` | `0x0bd7` | Director node 0x00d3: Ishtar Sink, Venus / A Kell Rising | node requirement x1 |
| 731 | `0x7bc47f25` | `0x0bd8` | Director node 0x00d5: Old Russia, Earth / The Ruling House | node requirement x1 |
| 732 | `0xcef2e2b9` | `0x0bd9` | Director node 0x00d5: Old Russia, Earth / The Ruling House | node requirement x1 |
| 733 | `0x3cad685c` | `0x0bda` | Director node 0x00d5: Old Russia, Earth / The Ruling House | node requirement x1 |
| 734 | `0xcddf69be` | `0x0bdb` | Director node 0x00d5: Old Russia, Earth / The Ruling House | node requirement x1 |
| 735 | `0xeda41cf5` | `0x0bdc` | Director node 0x00d7: Ishtar Sink, Venus / Queen's Ransom | node requirement x1 |
| 736 | `0x02c5a1df` | `0x0bdd` | Director node 0x00d9: Old Russia, Earth / The Silent Fang | node requirement x1 |
| 738 | `0xd32642d2` | `0x0bdf` | Director node 0x00dc: Ishtar Sink, Venus / Wolves' Gambit | node requirement x1 |
| 740 | `0xbd35bf00` | `0x0be1` | Director node 0x00db: Ocean of Storms, Moon / The Archon-Slayer | node requirement x1 |
| 785 | `0xf822a80b` | `0x0c96` | Director compound expression 81 (0x54164339) | compound expression x1 |
| 786 | `0x27797e91` | `0x0c97` | Director compound expression 82 (0x54164339) | compound expression x1 |
| 794 | `0x1d0d657f` | `0x0cb2` | Director compound expression 80 (0x7723763f) | compound expression x1 |
| 795 | `0x2af16805` | `0x0cb3` | Director compound expression 79 (0x7723763f) | compound expression x1 |
| 797 | `0x31cc6491` | `0x0d2c` | Activity "Patrol the Dreadnaught" (completionFlagHash) | manifest reference x1 |
| 798 | `0xbbf4b003` | `0x0d32` | Activity "The Speaker" (completionFlagHash) | manifest reference x1 |
| 871 | `0xb5c9876b` | `0x0ec7` | Director node 0x00e8: The Coming War | node requirement x1 |
| 872 | `0xb5c9876a` | `0x0ec8` | Director node 0x00e8: The Coming War | node requirement x1 |
| 873 | `0xe7eddc8a` | `0x0ec9` | Director node 0x00eb: Lost to Light | node requirement x1 |
| 874 | `0xe7eddc8b` | `0x0eca` | Director node 0x00eb: Lost to Light | node requirement x1 |
| 875 | `0x0eb9c41f` | `0x0ecb` | Director node 0x00ed: Dreadnaught, Rings of Saturn / Summoner's Circle | node requirement x1 |
| 876 | `0xb5704606` | `0x0ecc` | Director node 0x00ee: Old Russia, Earth / Cayde's Stash | node requirement x1 |
| 877 | `0xb5704607` | `0x0ecd` | Director node 0x00ee: Old Russia, Earth / Cayde's Stash | node requirement x1 |
| 878 | `0x39df4256` | `0x0ece` | Director node 0x010b: Dreadnaught, Rings of Saturn / Outbound Signal; Director node 0x010c: Dreadnaught, Rings of Saturn / Outbound Signal | node requirement x2 |
| 879 | `0x7fce2e45` | `0x0ecf` | Director node 0x0110: Dreadnaught, Rings of Saturn / The Dreadnaught \| Director overview / The Dreadnaught | node requirement x1 |
| 880 | `0x027fbf69` | `0x0ed0` | Director node 0x0112: Old Russia, Earth / The Promethean Code | node requirement x1 |
| 882 | `0x6cb63de6` | `0x0ed2` | Director node 0x009d: Dreadnaught, Rings of Saturn / King's Fall | node requirement x1 |
| 883 | `0x6cb63de5` | `0x0ed3` | Director node 0x009d: Dreadnaught, Rings of Saturn / King's Fall | node requirement x1 |
| 884 | `0x6cb63de4` | `0x0ed4` | Director node 0x009d: Dreadnaught, Rings of Saturn / King's Fall | node requirement x1 |
| 885 | `0x6cb63de3` | `0x0ed5` | Director node 0x009d: Dreadnaught, Rings of Saturn / King's Fall | node requirement x1 |
| 886 | `0x6cb63de2` | `0x0ed6` | Director node 0x009d: Dreadnaught, Rings of Saturn / King's Fall | node requirement x1 |
| 887 | `0x6cb63de1` | `0x0ed7` | Director node 0x009d: Dreadnaught, Rings of Saturn / King's Fall | node requirement x1 |
| 888 | `0x6cb63de0` | `0x0ed8` | Director node 0x009d: Dreadnaught, Rings of Saturn / King's Fall | node requirement x1 |
| 889 | `0x6cb63def` | `0x0ed9` | Director node 0x009d: Dreadnaught, Rings of Saturn / King's Fall | node requirement x1 |
| 891 | `0x7c3d7e7b` | `0x0edb` | Director node 0x009e: Dreadnaught, Rings of Saturn / King's Fall | node requirement x1 |
| 892 | `0x7c3d7e78` | `0x0edc` | Director node 0x009e: Dreadnaught, Rings of Saturn / King's Fall | node requirement x1 |
| 893 | `0x7c3d7e79` | `0x0edd` | Director node 0x009e: Dreadnaught, Rings of Saturn / King's Fall | node requirement x1 |
| 894 | `0x7c3d7e7e` | `0x0ede` | Director node 0x009e: Dreadnaught, Rings of Saturn / King's Fall | node requirement x1 |
| 895 | `0x7c3d7e7f` | `0x0edf` | Director node 0x009e: Dreadnaught, Rings of Saturn / King's Fall | node requirement x1 |
| 896 | `0x7c3d7e7c` | `0x0ee0` | Director node 0x009e: Dreadnaught, Rings of Saturn / King's Fall | node requirement x1 |
| 897 | `0x7c3d7e7d` | `0x0ee1` | Director node 0x009e: Dreadnaught, Rings of Saturn / King's Fall | node requirement x1 |
| 898 | `0x7c3d7e72` | `0x0ee2` | Director node 0x009e: Dreadnaught, Rings of Saturn / King's Fall | node requirement x1 |
| 899 | `0xe534c20c` | `0x0ee3` | Activity "King's Fall" (completionFlagHash) | manifest reference x1 |
| 900 | `0xacb99f18` | `0x0ee4` | Activity "King's Fall" (completionFlagHash) | manifest reference x3 |
| 902 | `0x7a281944` | `0x0ee6` | Activity "Tenebrous Tunnels" (completionFlagHash) | manifest reference x1 |
| 903 | `0xdc514ffe` | `0x0ee7` | Activity "Shadows at Twilight" (completionFlagHash) | manifest reference x1 |
| 904 | `0x0ddee05c` | `0x0ee8` | Activity "Entropy's Pinnacle" (completionFlagHash) | manifest reference x3 |
| 905 | `0xbc0e92fe` | `0x0ee9` | Activity "Hangar Stakes" (completionFlagHash) | manifest reference x1 |
| 906 | `0x8127624c` | `0x0eea` | Activity "Lost to Light" (completionFlagHash) | manifest reference x1 |
| 907 | `0x4924aee8` | `0x0eeb` | Activity "Oryx Triumphant" (completionFlagHash) | manifest reference x1 |
| 908 | `0x4d5f5b48` | `0x0eec` | Activity "The Taken King: Prelude" (completionFlagHash) | manifest reference x1 |
| 909 | `0x8a0ab27f` | `0x0eed` | Activity "The Coming War" (completionFlagHash) | manifest reference x1 |
| 910 | `0x6b9cb40c` | `0x0eee` | Activity "The Coming War" (completionFlagHash); Director compound expression 10 (0xd3c4ad89); Director compound expression 30 (0x163ab17a); +2 more consumers | compound expression x4, manifest reference x4 |
| 911 | `0x3850f72e` | `0x0eef` | Activity "Dread Patrol" (completionFlagHash) | manifest reference x1 |
| 912 | `0x443d0d11` | `0x0ef0` | Activity "Lost to Light" (completionFlagHash) | manifest reference x4 |
| 913 | `0xe188628e` | `0x0ef1` | Activity "Summoner's Circle" (completionFlagHash) | manifest reference x1 |
| 914 | `0x897b8125` | `0x0ef2` | Activity "Cayde's Stash" (completionFlagHash) | manifest reference x4 |
| 915 | `0x8efebda9` | `0x0ef3` | Activity "Shadow Call" (completionFlagHash) | manifest reference x1 |
| 916 | `0x50e40673` | `0x0ef4` | Activity "The Prime's Path" (completionFlagHash) | manifest reference x3 |
| 917 | `0x0c34bdfb` | `0x0ef5` | Activity "Knock Knock" (completionFlagHash) | manifest reference x1 |
| 918 | `0x2aa12e36` | `0x0ef6` | Activity "A Ranger Found" (completionFlagHash) | manifest reference x1 |
| 919 | `0x61c437a0` | `0x0ef7` | Activity "Bound by Fire" (completionFlagHash) | manifest reference x1 |
| 920 | `0xcb768b8b` | `0x0ef8` | Activity "Bottle the Arc" (completionFlagHash) | manifest reference x1 |
| 921 | `0xed997136` | `0x0ef9` | Activity "Fear's Embrace" (completionFlagHash) | manifest reference x2 |
| 922 | `0xa3c729ab` | `0x0efa` | Activity "Fear's Embrace" (completionFlagHash) | manifest reference x1 |
| 923 | `0x9950f3dd` | `0x0efb` | Activity "Blood in the Garden" (completionFlagHash) | manifest reference x1 |
| 924 | `0xe2590658` | `0x0efc` | Activity "Enemy of My Enemy" (completionFlagHash) | manifest reference x4 |
| 925 | `0x5d8c8617` | `0x0efd` | Activity "A New Den" (completionFlagHash) | manifest reference x3 |
| 926 | `0x71b04c25` | `0x0efe` | Activity "A Spark in Shadow" (completionFlagHash) | manifest reference x1 |
| 927 | `0xd6d7713a` | `0x0eff` | Activity "Paradox" (completionFlagHash) | manifest reference x3 |
| 928 | `0x7bee3c09` | `0x0f00` | Activity "Blighted Coven" (completionFlagHash) | manifest reference x3 |
| 929 | `0xe54cf6bb` | `0x0f01` | Activity "The First Firewall" (completionFlagHash) | manifest reference x1 |
| 930 | `0x5753baea` | `0x0f02` | Activity "A March of Fire" (completionFlagHash) | manifest reference x1 |
| 931 | `0xcc89a060` | `0x0f03` | Activity "A Ranger Lost" (completionFlagHash) | manifest reference x1 |
| 932 | `0x2659ba68` | `0x0f04` | Activity "Kings of Decay" (completionFlagHash) | manifest reference x3 |
| 933 | `0x287c9f8e` | `0x0f05` | Activity "Last Rites" (completionFlagHash) | manifest reference x4 |
| 934 | `0x39c87d6b` | `0x0f06` | Activity "Outbound Signal" (completionFlagHash) | manifest reference x4 |
| 935 | `0xe4864a2a` | `0x0f07` | Activity "Regicide" (completionFlagHash) | manifest reference x4 |
| 936 | `0x9bfc89f8` | `0x0f08` | Dreadnaught, Rings of Saturn book visibility; Activity "The Dreadnaught" (completionFlagHash); Location "unnamed Location 0xa5fcf4c6" (flagHash) | book visibility x1, manifest reference x6 |
| 937 | `0x4cb7b5ce` | `0x0f09` | Activity "The Promethean Code" (completionFlagHash) | manifest reference x4 |
| 938 | `0xa27d3c93` | `0x0f0a` | Activity "The Promethean Code" (completionFlagHash) | manifest reference x1 |
| 939 | `0xc4a7c083` | `0x0f0b` | Activity "Blighted Chalice" (completionFlagHash) | manifest reference x10 |
| 940 | `0x6800e024` | `0x0f0c` | Activity "Dust Palace" (completionFlagHash) | manifest reference x9 |
| 941 | `0xdfc02fc1` | `0x0f0d` | Activity "Cerberus Vae III" (completionFlagHash) | manifest reference x9 |
| 942 | `0xf7597ff2` | `0x0f0e` | Activity "The Undying Mind" (completionFlagHash) | manifest reference x9 |
| 943 | `0x6d8c262f` | `0x0f0f` | Activity "The Undying Mind" (completionFlagHash) | manifest reference x1 |
| 944 | `0x36bafdac` | `0x0f10` | Activity "Shield Brothers" (completionFlagHash); Director compound expression 12 (0xd3c4ad89) | compound expression x1, manifest reference x12 |
| 945 | `0x7752e3ee` | `0x0f11` | Activity "The Sunless Cell" (completionFlagHash) | manifest reference x12 |
| 946 | `0x9406b115` | `0x0f12` | Activity "Vanguard Legacy" (completionFlagHash) | manifest reference x1 |
| 947 | `0xda98ff72` | `0x0f13` | Activity "Taken War" (completionFlagHash) | manifest reference x1 |
| 948 | `0xc77ab397` | `0x0f14` | Activity "Fallen S.A.B.E.R." (completionFlagHash) | manifest reference x12 |
| 949 | `0xa4c554fd` | `0x0f15` | Activity "Echo Chamber" (completionFlagHash) | manifest reference x10 |
| 950 | `0xe67ee8ce` | `0x0f16` | Activity "Taken War Heroic" (completionFlagHash) | manifest reference x1 |
| 960 | `0xa0491b08` | `0x0fa7` | Director compound expression 98 (0x0e6ec405) | compound expression x1 |
| 961 | `0xa0491b0e` | `0x0fa8` | Director compound expression 98 (0x0e6ec405) | compound expression x1 |
| 962 | `0x33925f79` | `0x0fa9` | Activity "Arsenal" (completionFlagHash) | manifest reference x1 |
| 964 | `0x05c2bf92` | `0x0fad` | Activity "Clash" (completionFlagHash) | manifest reference x1 |
| 965 | `0xc30d52d6` | `0x0faf` | Activity "Control" (completionFlagHash) | manifest reference x1 |
| 966 | `0x007e0d06` | `0x0fb1` | Activity "Rumble" (completionFlagHash) | manifest reference x1 |
| 967 | `0x89d87a82` | `0x0fb3` | Activity "Salvage" (completionFlagHash) | manifest reference x1 |
| 968 | `0xcb2dfabf` | `0x0fb5` | Activity "Skirmish" (completionFlagHash) | manifest reference x1 |
| 969 | `0x6c55af4d` | `0x0fb7` | Activity "Doubles" (completionFlagHash) | manifest reference x1 |
| 970 | `0xe550e672` | `0x0fbb` | Activity "Elimination" (completionFlagHash) | manifest reference x1 |
| 971 | `0x1d0b1a05` | `0x0fbe` | Activity "Inferno 3v3" (completionFlagHash) | manifest reference x1 |
| 972 | `0xee8a6af1` | `0x0fc1` | Activity "Inferno 6v6" (completionFlagHash) | manifest reference x1 |
| 973 | `0xf4bd3c8a` | `0x0fc4` | Activity "Inferno Clash" (completionFlagHash) | manifest reference x1 |
| 974 | `0x938805ce` | `0x0fc7` | Activity "Inferno Control" (completionFlagHash) | manifest reference x1 |
| 975 | `0x4e864805` | `0x0fca` | Activity "Inferno Doubles" (completionFlagHash) | manifest reference x1 |
| 976 | `0x5eeae12e` | `0x0fcd` | Activity "Inferno Rumble" (completionFlagHash) | manifest reference x1 |
| 977 | `0xe2e76b4a` | `0x0fd0` | Activity "Inferno Salvage" (completionFlagHash) | manifest reference x1 |
| 978 | `0x3cd827d7` | `0x0fd3` | Activity "Inferno Skirmish" (completionFlagHash) | manifest reference x1 |
| 979 | `0x31953d08` | `0x0fd6` | Activity "Iron Banner Clash" (completionFlagHash) | manifest reference x1 |
| 980 | `0x212d38d8` | `0x0fd9` | Activity "Iron Banner Control" (completionFlagHash) | manifest reference x1 |
| 981 | `0x45d219d6` | `0x0fdc` | Activity "Iron Banner Rift" (completionFlagHash) | manifest reference x1 |
| 982 | `0x4fab3f15` | `0x0fdf` | Activity "Classic 3v3" (completionFlagHash) | manifest reference x1 |
| 983 | `0x3bd72901` | `0x0fe1` | Activity "Classic 6v6" (completionFlagHash) | manifest reference x1 |
| 984 | `0x24d5b444` | `0x0fe3` | Activity "Classic Free-For-All" (completionFlagHash) | manifest reference x1 |
| 985 | `0xb61fd540` | `0x0fe5` | Activity "Mayhem Clash" (completionFlagHash) | manifest reference x1 |
| 986 | `0x51539118` | `0x0fe8` | Activity "Mayhem Rumble" (completionFlagHash) | manifest reference x1 |
| 987 | `0x12059956` | `0x0feb` | Activity "Freelance 3v3" (completionFlagHash) | manifest reference x1 |
| 988 | `0xf1f8d592` | `0x0fee` | Activity "Freelance 6v6" (completionFlagHash) | manifest reference x1 |
| 989 | `0xb8b6a944` | `0x0ff1` | Activity "Crimson Doubles" (completionFlagHash) | manifest reference x1 |
| 990 | `0x8ef23a48` | `0x0ff4` | Activity "Rift" (completionFlagHash) | manifest reference x1 |
| 991 | `0x16875baa` | `0x0ff7` | Activity "Trials of Osiris" (completionFlagHash) | manifest reference x1 |
| 992 | `0x11d3cc73` | `0x0ffa` | Activity "Zone Control" (completionFlagHash) | manifest reference x1 |
| 993 | `0x612a4cd9` | `0x0ffd` | Activity "Sparrow Racing" (completionFlagHash) | manifest reference x1 |
| 1079 | `0x383b7b34` | `0x12c5` | Director compound expression 32 (0x163ab17a) | compound expression x1 |
| 1080 | `0x001b1faf` | `0x12c6` | Director compound expression 6 (0xf3b26f48) | compound expression x1 |
| 1143 | `0x276dbf57` | `0x1306` | Director compound expression 137 (0x135062aa) | compound expression x1 |
| 1170 | `0x7029b854` | `0x1321` | Director compound expression 93 (0xfe7c7ba3) | compound expression x1 |
| 1171 | `0xb9ad8c1f` | `0x1322` | Director compound expression 88 (0xd745f67c) | compound expression x1 |
| 1172 | `0xa30dafe9` | `0x1323` | Director compound expression 91 (0x0a6717f7) | compound expression x1 |
| 1173 | `0x2a116bf9` | `0x1324` | Director compound expression 89 (0x6c94ed20) | compound expression x1 |
| 1174 | `0x88a468e7` | `0x1325` | Director compound expression 92 (0x2207b0a3) | compound expression x1 |
| 1175 | `0xd82cb596` | `0x1326` | Director compound expression 90 (0x6bc7a0f5) | compound expression x1 |
| 1176 | `0x29e1ee57` | `0x1327` | Director compound expression 95 (0xb307cec2); Director compound expression 96 (0x5ded1eaf); Director compound expression 97 (0x001e6126) | compound expression x3 |
| 1177 | `0x29e1ee42` | `0x1328` | Director compound expression 94 (0xdf514c23) | compound expression x1 |
| 1214 | `0x7b4c71d4` | `0x13cc` | Director compound expression 24 (0xfdf7f277) | compound expression x1 |
| 1216 | `0x7934acbc` | `0x13d2` | Director compound expression 15 (0xf3b26f48) | compound expression x1 |
| 1217 | `0x20c6f56a` | `0x13d3` | Director compound expression 15 (0xf3b26f48) | compound expression x1 |
| 1219 | `0x265005f6` | `0x13d6` | Director compound expression 15 (0xf3b26f48) | compound expression x1 |
| 1221 | `0x6cd8869f` | `0x13d8` | Director compound expression 29 (0x2f2facd4) | compound expression x1 |
| 1224 | `0x5dbf3fe5` | `0x13de` | Director compound expression 31 (0x163ab17a) | compound expression x1 |
| 1231 | `0xb7cc9cb8` | `0x13eb` | Director compound expression 137 (0x135062aa) | compound expression x1 |
| 1238 | `0x8bd56a4d` | `0x1415` | Director compound expression 22 (0xf9166fc7) | compound expression x1 |
| 1239 | `0x4f32a2d4` | `0x1416` | Director compound expression 22 (0xf9166fc7) | compound expression x1 |
| 1240 | `0xb254a249` | `0x1417` | Director compound expression 22 (0xf9166fc7) | compound expression x1 |
| 1246 | `0x6a37c4a3` | `0x1520` | Activity "Prison of Elders" (completionFlagHash) | manifest reference x1 |
| 1247 | `0xee54642d` | `0x1522` | Activity "Challenge of the Elders" (completionFlagHash) | manifest reference x2 |
| 1248 | `0x39d0680e` | `0x1524` | Activity "Prison of Elders" (completionFlagHash) | manifest reference x1 |
| 1249 | `0xef0b97a2` | `0x1527` | Activity "Prison of Elders: Taken" (completionFlagHash) | manifest reference x1 |
| 1250 | `0x973072d2` | `0x152a` | Activity "Challenge of the Elders" (completionFlagHash) | manifest reference x2 |
| 1252 | `0x1027ca3a` | `0x1530` | Activity "Pretender to the Throne" (completionFlagHash) | manifest reference x1 |
| 1253 | `0xb59c063e` | `0x1537` | Activity "Winter's Run" (completionFlagHash) | manifest reference x9 |
| 1273 | `0x08a4592a` | `0x15db` | Director compound expression 142 (0x7723763f) | compound expression x1 |
| 1274 | `0x53160ac9` | `0x15dc` | Director compound expression 142 (0x7723763f) | compound expression x1 |
| 1275 | `0x79fa31d5` | `0x15dd` | Director compound expression 143 (0x7723763f) | compound expression x1 |
| 1563 | `0x54b03391` | `0x174c` | Director compound expression 2 (0xf3b26f48) | compound expression x1 |
| 1564 | `0x16b258ae` | `0x174d` | Director compound expression 3 (0xf3b26f48) | compound expression x1 |
| 1565 | `0x272cb947` | `0x174e` | Director compound expression 4 (0xf3b26f48) | compound expression x1 |
| 1566 | `0x4a7cde74` | `0x174f` | Director compound expression 5 (0xf3b26f48) | compound expression x1 |
| 1567 | `0x92614596` | `0x1750` | Director compound expression 1 (0xf3b26f48) | compound expression x1 |
| 1619 | `0x83749f6b` | `0x1784` | Director compound expression 136 (0x135062aa) | compound expression x1 |
| 1620 | `0x27573df7` | `0x1785` | Director compound expression 134 (0x5d46da2e) | compound expression x1 |
| 1621 | `0x66d8528a` | `0x1786` | Director compound expression 135 (0x5d46da2e) | compound expression x1 |

The debug API returns the complete per-slot `usages` list, including exact expression indices/hashes, node short IDs/public hashes, manifest definition hashes, and JSON field paths. Use `GET /debug/unlock_flags?used_only=true` for only the rows in this table, or `q=<text>` to search the derived names and usage evidence.

## Runtime IDs Without A Selected-Character Slot Join

These runtime IDs are used by the active Director rows but do not occur in the selected-character source mapping. They likely come from an account/profile/other merged source, or their source bridge has not been identified. They are listed so the expression audit does not silently drop them.

| Runtime ID | Used by |
| ---: | --- |
| `0x0169` | Director compound expression 128 (0x5b92c36b), step 7; Director compound expression 129 (0x5b92c36b), step 7; Director compound expression 130 (0x5b92c36b), step 7; Director compound expression 131 (0x5b92c36b), step 3; Director compound expression 132 (0x5b92c36b), step 1 |
| `0x0188` | Director compound expression 134 (0x5d46da2e), step 1; Director compound expression 135 (0x5d46da2e), step 1 |
| `0x018d` | Director compound expression 127 (0x6d9011fe), step 8 |
| `0x01b3` | Director compound expression 10 (0xd3c4ad89), step 5; Director compound expression 107 (0xd3c4ad89), step 4; Director compound expression 110 (0x13bcdd5d), step 4; Director compound expression 113 (0x22c51330), step 4; Director compound expression 116 (0x163ab17a), step 0; Director compound expression 23 (0x13bcdd5d), step 3; Director compound expression 8 (0x22c51330), step 5; Director compound expression 9 (0x13bcdd5d), step 5; Director compound expression 99 (0xf9166fc7), step 4 |
| `0x0344` | Director compound expression 135 (0x5d46da2e), step 2; Director compound expression 141 (0x163ab17a), step 1 |
| `0x048f` | Director compound expression 26 (0x5d46da2e), step 3 |
| `0x09b9` | Director compound expression 10 (0xd3c4ad89), step 3; Director compound expression 107 (0xd3c4ad89), step 5; Director compound expression 108 (0xd3c4ad89), step 4; Director compound expression 109 (0xd3c4ad89), step 7; Director compound expression 118 (0x2f2facd4), step 0; Director compound expression 119 (0x2f2facd4), step 0; Director compound expression 46 (0xb307cec2), step 1; Director compound expression 95 (0xb307cec2), step 1 |
| `0x09cf` | Director compound expression 110 (0x13bcdd5d), step 5; Director compound expression 111 (0x13bcdd5d), step 4; Director compound expression 112 (0x13bcdd5d), step 7; Director compound expression 120 (0x2f2facd4), step 0; Director compound expression 121 (0x2f2facd4), step 0; Director compound expression 47 (0x001e6126), step 1; Director compound expression 9 (0x13bcdd5d), step 3; Director compound expression 97 (0x001e6126), step 1 |
| `0x09d6` | Director compound expression 113 (0x22c51330), step 5; Director compound expression 114 (0x22c51330), step 4; Director compound expression 115 (0x22c51330), step 7; Director compound expression 122 (0x2f2facd4), step 0; Director compound expression 123 (0x2f2facd4), step 0; Director compound expression 48 (0x5ded1eaf), step 1; Director compound expression 8 (0x22c51330), step 3; Director compound expression 96 (0x5ded1eaf), step 1 |
| `0x09e7` | Director compound expression 101 (0xf9166fc7), step 3; Director compound expression 102 (0xf9166fc7), step 3 |
| `0x09ec` | Director compound expression 103 (0xf9166fc7), step 3; Director compound expression 107 (0xd3c4ad89), step 3; Director compound expression 110 (0x13bcdd5d), step 3; Director compound expression 113 (0x22c51330), step 3; Director compound expression 18 (0x13bcdd5d), step 4 |
| `0x09f2` | Director compound expression 104 (0x06601935), step 3; Director compound expression 108 (0xd3c4ad89), step 3; Director compound expression 111 (0x13bcdd5d), step 3; Director compound expression 114 (0x22c51330), step 3 |
| `0x09f7` | Director compound expression 10 (0xd3c4ad89), step 4; Director compound expression 8 (0x22c51330), step 4; Director compound expression 9 (0x13bcdd5d), step 4 |
| `0x09fd` | Director compound expression 105 (0x2f2facd4), step 3 |
| `0x0a04` | Director compound expression 141 (0x163ab17a), step 3; Director compound expression 25 (0x9c905060), step 11 |
| `0x0a05` | Director compound expression 14 (0x22c51330), step 7 |
| `0x0a06` | Director compound expression 21 (0xf3b26f48), step 7; Director compound expression 26 (0x5d46da2e), step 4 |
| `0x0a07` | Director compound expression 18 (0x13bcdd5d), step 3 |
| `0x0a08` | Director compound expression 106 (0xf9166fc7), step 3; Director compound expression 12 (0xd3c4ad89), step 8; Director compound expression 124 (0x5d46da2e), step 8; Director compound expression 136 (0x135062aa), step 0; Director compound expression 138 (0xf9166fc7), step 3; Director compound expression 139 (0x9c905060), step 2; Director compound expression 140 (0x9c905060), step 2; Director compound expression 19 (0x13bcdd5d), step 7 |
| `0x0a09` | Director compound expression 0 (0xe89f3051), step 0; Director compound expression 134 (0x5d46da2e), step 2; Director compound expression 135 (0x5d46da2e), step 3; Director compound expression 99 (0xf9166fc7), step 3 |
| `0x0a22` | Director compound expression 26 (0x5d46da2e), step 5 |
| `0x0a49` | Director compound expression 79 (0x7723763f), step 1 |
| `0x0a4d` | Director compound expression 32 (0x163ab17a), step 8 |
| `0x0a6e` | Director group 0x80a5f256 child 0x80a5e24b expression, step 0 |
| `0x0a6f` | Director compound expression 7 (0xf3b26f48), step 4 |
| `0x0b01` | Director compound expression 127 (0x6d9011fe), step 7 |
| `0x0b08` | Director compound expression 35 (0xa6ada445), step 0 |
| `0x0b09` | Director compound expression 33 (0x5b06d63a), step 0 |
| `0x0b0a` | Director compound expression 75 (0x693ac432), step 0 |
| `0x0b0b` | Director compound expression 37 (0xfe7c7ba3), step 0; Director compound expression 38 (0x4db06927), step 0 |
| `0x0b0c` | Director compound expression 41 (0x0a6717f7), step 0 |
| `0x0b0d` | Director compound expression 76 (0x0e6ec405), step 0 |
| `0x0b0e` | Director compound expression 46 (0xb307cec2), step 0; Director compound expression 47 (0x001e6126), step 0; Director compound expression 48 (0x5ded1eaf), step 0 |
| `0x0b0f` | Director compound expression 49 (0xb307cec2), step 0 |
| `0x0b10` | Director compound expression 51 (0x001e6126), step 0 |
| `0x0b11` | Director compound expression 53 (0x5ded1eaf), step 0 |
| `0x0b12` | Director compound expression 55 (0x7879db8f), step 0 |
| `0x0b13` | Director compound expression 56 (0xdf514c23), step 0 |
| `0x0b14` | Director compound expression 57 (0xd745f67c), step 0; Director compound expression 58 (0x6c94ed20), step 0; Director compound expression 59 (0x6bc7a0f5), step 0 |
| `0x0b15` | Director compound expression 69 (0x1b6696cd), step 0 |
| `0x0b16` | Director compound expression 71 (0x9fc82609), step 0 |
| `0x0b17` | Director compound expression 73 (0x2207b0a3), step 0 |
| `0x0c42` | Director compound expression 40 (0x60080a18), step 0 |
| `0x0c43` | Director compound expression 78 (0x163ab17a), step 0 |
| `0x0c9c` | Director compound expression 124 (0x5d46da2e), step 0; Director compound expression 125 (0x5d46da2e), step 0; Director compound expression 126 (0x5d46da2e), step 0 |
| `0x0d30` | Director compound expression 2 (0xf3b26f48), step 4 |
| `0x1023` | Director compound expression 138 (0xf9166fc7), step 4 |
| `0x1027` | Director compound expression 119 (0x2f2facd4), step 2 |
| `0x1029` | Director compound expression 121 (0x2f2facd4), step 2 |
| `0x102b` | Director compound expression 123 (0x2f2facd4), step 2 |
| `0x11e2` | Director compound expression 23 (0x13bcdd5d), step 8 |
| `0x1298` | Director compound expression 132 (0x5b92c36b), step 0 |
| `0x129a` | Director compound expression 1 (0xf3b26f48), step 0 |
| `0x12fa` | Director compound expression 23 (0x13bcdd5d), step 6 |
| `0x1366` | Director compound expression 83 (0x8c457d5c), step 0 |
| `0x1367` | Director compound expression 84 (0x56791384), step 0 |
| `0x1368` | Director compound expression 85 (0x849b17ea), step 0 |
| `0x1369` | Director compound expression 86 (0xa9c539e6), step 0 |
| `0x136b` | Director compound expression 87 (0xf8584d83), step 0 |
| `0x1388` | Director compound expression 119 (0x2f2facd4), step 1; Director compound expression 121 (0x2f2facd4), step 1; Director compound expression 123 (0x2f2facd4), step 1 |
| `0x1389` | Director compound expression 118 (0x2f2facd4), step 1; Director compound expression 120 (0x2f2facd4), step 1; Director compound expression 122 (0x2f2facd4), step 1 |
| `0x138a` | Director compound expression 117 (0x2f2facd4), step 0 |
| `0x138b` | Director compound expression 134 (0x5d46da2e), step 0; Director compound expression 135 (0x5d46da2e), step 0; Director compound expression 139 (0x9c905060), step 0; Director compound expression 140 (0x9c905060), step 0; Director compound expression 141 (0x163ab17a), step 0; Director compound expression 23 (0x13bcdd5d), step 4; Director group 0x80a5f256 child 0x80a5e24e expression, step 0 |
| `0x138f` | Director compound expression 23 (0x13bcdd5d), step 5 |
| `0x13c1` | Director compound expression 3 (0xf3b26f48), step 4 |
| `0x13c2` | Director compound expression 4 (0xf3b26f48), step 4 |
| `0x13c3` | Director compound expression 5 (0xf3b26f48), step 4 |
| `0x13c4` | Director compound expression 6 (0xf3b26f48), step 4 |
| `0x13f7` | Director compound expression 36 (0xb3a61fd4), step 0 |
| `0x13f8` | Director compound expression 34 (0xe89f3051), step 0 |
| `0x13f9` | Director compound expression 39 (0xb3a61fd4), step 0 |
| `0x13fa` | Director compound expression 61 (0x60080a18), step 0 |
| `0x13fb` | Director compound expression 65 (0xe6251f03), step 0 |
| `0x13fc` | Director compound expression 42 (0xf3b26f48), step 0 |
| `0x13fd` | Director compound expression 43 (0x5b92c36b), step 0 |
| `0x13fe` | Director compound expression 64 (0x6cddc825), step 0 |
| `0x13ff` | Director compound expression 66 (0xfdf7f277), step 0 |
| `0x1400` | Director compound expression 77 (0x0e6ec405), step 0 |
| `0x1401` | Director compound expression 44 (0x18bedda9), step 0 |
| `0x1402` | Director compound expression 45 (0xb938c70a), step 0 |
| `0x1403` | Director compound expression 50 (0xd3c4ad89), step 0 |
| `0x1404` | Director compound expression 52 (0x13bcdd5d), step 0 |
| `0x1405` | Director compound expression 54 (0x22c51330), step 0 |
| `0x1406` | Director compound expression 67 (0x0d0ed646), step 0 |
| `0x1407` | Director compound expression 62 (0x163ab17a), step 0 |
| `0x1408` | Director compound expression 60 (0x06601935), step 0 |
| `0x1409` | Director compound expression 68 (0xf9166fc7), step 0 |
| `0x140a` | Director compound expression 70 (0x5d46da2e), step 0 |
| `0x140b` | Director compound expression 72 (0x135062aa), step 0 |
| `0x140c` | Director compound expression 63 (0x9c905060), step 0 |
| `0x140d` | Director compound expression 74 (0x2f2facd4), step 0 |
| `0x1421` | Director compound expression 133 (0x135062aa), step 3 |
| `0x1590` | Director compound expression 139 (0x9c905060), step 1; Director compound expression 140 (0x9c905060), step 1; Director compound expression 141 (0x163ab17a), step 2; Director compound expression 143 (0x7723763f), step 1 |
| `0x1617` | Director compound expression 127 (0x6d9011fe), step 9 |
