0019bee0 mflr         r0
0019bee4 bl           0xd989f4
0019bee8 stdu         r1, -0x100(r1)
0019beec std          r0, 0x110(r1)
0019bef0 ori          r25, r3, 0
0019bef4 bl           0x12fc8c
0019bef8 ori          r22, r25, 0
0019befc li           r30, 0
0019bf00 ori          r20, r22, 0
0019bf04 ori          r31, r3, 0
0019bf08 ori          r21, r30, 0
0019bf0c ori          r19, r20, 0
0019bf10 li           r3, -1
0019bf14 addic        r24, r22, 0x110
0019bf18 lis          r28, 0x1a2
0019bf1c addic        r29, r22, 0x108
0019bf20 stw          r3, 0x80(r1)
0019bf24 lwz          r4, 0x110(r22)
0019bf28 addic        r28, r28, -0x970
0019bf2c stw          r24, 0x88(r1)
0019bf30 stw          r4, 0x84(r1)
0019bf34 cmpwi        r4, -1
0019bf38 beq          0x19c068
0019bf3c ori          r27, r4, 0
0019bf40 lis          r5, 0x189
0019bf44 srawi        r3, r4, 0xd
0019bf48 clrlwi       r4, r4, 0x13
0019bf4c srwi         r6, r3, 0x12
0019bf50 lwz          r5, 0x6d50(r5)
0019bf54 ori          r6, r6, 0x3ff
0019bf58 and          r3, r6, r3
0019bf5c slwi         r3, r3, 6
0019bf60 lwz          r5, 0(r5)
0019bf64 addc         r3, r5, r3
0019bf68 clrldi       r3, r3, 0x20
0019bf6c lwz          r5, 0x30(r3)
0019bf70 mullw        r4, r4, r5
0019bf74 lwz          r5, 0x10(r3)
0019bf78 lwz          r3, 0x34(r3)
0019bf7c addc         r4, r5, r4
0019bf80 clrldi       r5, r4, 0x20
0019bf84 lwz          r5, 8(r5)
0019bf88 and          r3, r5, r3
0019bf8c subfc        r4, r3, r4
0019bf90 clrldi       r4, r4, 0x20
0019bf94 lwz          r3, 0x28(r4)
0019bf98 cmpw         r3, r31
0019bf9c bgt          0x19bff0
0019bfa0 lwz          r4, 0x34(r4)
0019bfa4 cmpwi        r4, -1
0019bfa8 beq          0x19bfc8
0019bfac lis          r3, 0x1a2
0019bfb0 lwz          r3, -0x8f0(r3)
0019bfb4 lwz          r5, 0(r3)
0019bfb8 lwz          r5, 4(r5)
0019bfbc lwz          r5, 0(r5)
0019bfc0 mtctr        r5
0019bfc4 bdnzctrl     
0019bfc8 ori          r3, r25, 0
0019bfcc ori          r4, r27, 0
0019bfd0 bl           0x19b6ac
0019bfd4 addic        r3, r1, 0x80
0019bfd8 bl           0xe22b30
0019bfdc ori          r4, r27, 0
0019bfe0 ori          r3, r28, 0
0019bfe4 bl           0x107dc8
0019bfe8 lwz          r4, 0x84(r1)
0019bfec b            0x19c05c
0019bff0 ori          r3, r25, 0
0019bff4 bl           0x19b190
0019bff8 lwz          r3, 0x84(r1)
0019bffc lis          r4, 0x189
0019c000 srawi        r5, r3, 0xd
0019c004 srwi         r6, r5, 0x12
0019c008 lwz          r4, 0x6d50(r4)
0019c00c ori          r6, r6, 0x3ff
0019c010 and          r5, r6, r5
0019c014 clrlwi       r6, r3, 0x13
0019c018 lwz          r4, 0(r4)
0019c01c slwi         r5, r5, 6
0019c020 addc         r4, r4, r5
0019c024 clrldi       r4, r4, 0x20
0019c028 lwz          r5, 0x30(r4)
0019c02c mullw        r5, r6, r5
0019c030 lwz          r6, 0x10(r4)
0019c034 lwz          r4, 0x34(r4)
0019c038 addc         r5, r6, r5
0019c03c clrldi       r6, r5, 0x20
0019c040 lwz          r6, 8(r6)
0019c044 stw          r3, 0x80(r1)
0019c048 and          r4, r6, r4
0019c04c subfc        r3, r4, r5
0019c050 clrldi       r3, r3, 0x20
0019c054 lwz          r4, 0(r3)
0019c058 stw          r4, 0x84(r1)
0019c05c ori          r27, r4, 0
0019c060 cmpwi        r27, -1
0019c064 bne          0x19bf40
0019c068 lwz          r23, 0x108(r22)
0019c06c addic        r3, r23, 1
0019c070 cmpwi        r3, 0
0019c074 beq          0x19c260
0019c078 lis          r4, 0x189
0019c07c srawi        r3, r23, 0xd
0019c080 srwi         r5, r3, 0x12
0019c084 lwz          r4, 0x6d50(r4)
0019c088 ori          r5, r5, 0x3ff
0019c08c and          r3, r5, r3
0019c090 clrlwi       r5, r23, 0x13
0019c094 slwi         r3, r3, 6
0019c098 lwz          r4, 0(r4)
0019c09c addc         r3, r4, r3
0019c0a0 clrldi       r3, r3, 0x20
0019c0a4 lwz          r4, 0x30(r3)
0019c0a8 mullw        r4, r5, r4
0019c0ac lwz          r5, 0x10(r3)
0019c0b0 lwz          r3, 0x34(r3)
0019c0b4 addc         r4, r5, r4
0019c0b8 clrldi       r5, r4, 0x20
0019c0bc lwz          r5, 8(r5)
0019c0c0 and          r3, r5, r3
0019c0c4 subfc        r27, r3, r4
0019c0c8 clrldi       r27, r27, 0x20
0019c0cc lwz          r3, 0x24(r27)
0019c0d0 cmpw         r3, r31
0019c0d4 bgt          0x19c260
0019c0d8 lwz          r3, 0(r27)
0019c0dc stw          r3, 0x108(r22)
0019c0e0 cmpwi        r3, -1
0019c0e4 bne          0x19c0f0
0019c0e8 li           r3, -1
0019c0ec stw          r3, 0x10c(r22)
0019c0f0 li           r5, -1
0019c0f4 addic        r3, r1, 0x7c
0019c0f8 addic        r4, r27, 4
0019c0fc stw          r5, 0(r27)
0019c100 bl           0xbee188
0019c104 lwz          r3, 4(r27)
0019c108 lwz          r5, 8(r27)
0019c10c lwz          r26, 0x7c(r1)
0019c110 cmpw         r3, r5
0019c114 bne          0x19c120
0019c118 cmpwi        r5, -1
0019c11c beq          0x19c138
0019c120 cmpwi        r26, -1
0019c124 bne          0x19c138
0019c128 ori          r3, r28, 0
0019c12c ori          r4, r23, 0
0019c130 bl           0x107dc8
0019c134 b            0x19c068
0019c138 ori          r3, r25, 0
0019c13c addic        r5, r1, 0x70
0019c140 stw          r21, 0x70(r1)
0019c144 ori          r4, r27, 0
0019c148 bl           0x19bc24
0019c14c cmpwi        r3, 0
0019c150 beq          0x19c1ac
0019c154 lwz          r3, 0x24(r27)
0019c158 lwz          r4, 0x70(r1)
0019c15c lwz          r5, 0x28(r27)
0019c160 addc         r3, r3, r4
0019c164 lwz          r4, 0x20(r27)
0019c168 lwz          r6, 0x2c(r27)
0019c16c stw          r3, 0x24(r27)
0019c170 subfc        r3, r4, r3
0019c174 lwz          r4, 0x70(r1)
0019c178 cmpw         r3, r6
0019c17c addc         r4, r5, r4
0019c180 stw          r4, 0x28(r27)
0019c184 bgt          0x19c19c
0019c188 ori          r3, r25, 0
0019c18c ori          r4, r23, 0
0019c190 ori          r5, r29, 0
0019c194 bl           0x19bb0c
0019c198 b            0x19c068
0019c19c ori          r3, r28, 0
0019c1a0 ori          r4, r23, 0
0019c1a4 bl           0x107dc8
0019c1a8 b            0x19c068
0019c1ac cmpwi        r26, -1
0019c1b0 beq          0x19c244
0019c1b4 lis          r4, 0x189
0019c1b8 srawi        r3, r26, 0xd
0019c1bc srwi         r5, r3, 0x12
0019c1c0 lwz          r4, 0x6d50(r4)
0019c1c4 ori          r5, r5, 0x3ff
0019c1c8 and          r3, r5, r3
0019c1cc clrlwi       r5, r26, 0x13
0019c1d0 slwi         r3, r3, 6
0019c1d4 lwz          r4, 0(r4)
0019c1d8 addc         r3, r4, r3
0019c1dc clrldi       r3, r3, 0x20
0019c1e0 lwz          r4, 0x30(r3)
0019c1e4 mullw        r4, r5, r4
0019c1e8 lwz          r5, 0x10(r3)
0019c1ec lwz          r3, 0x34(r3)
0019c1f0 addc         r4, r5, r4
0019c1f4 clrldi       r5, r4, 0x20
0019c1f8 lwz          r5, 8(r5)
0019c1fc and          r3, r5, r3
0019c200 subfc        r26, r3, r4
0019c204 clrldi       r26, r26, 0x20
0019c208 cmpwi        r26, 0
0019c20c beq          0x19c244
0019c210 addic        r3, r1, 0x74
0019c214 ori          r4, r26, 0
0019c218 bl           0xd1160
0019c21c lwz          r3, 0x74(r1)
0019c220 addic        r3, r3, 1
0019c224 cmpwi        r3, 0
0019c228 beq          0x19c244
0019c22c addic        r3, r1, 0x78
0019c230 ori          r4, r26, 0
0019c234 bl           0xd1160
0019c238 lwz          r4, 0x78(r1)
0019c23c ori          r3, r25, 0
0019c240 bl           0x19b890
0019c244 ori          r3, r25, 0
0019c248 ori          r4, r23, 0
0019c24c bl           0x19b470
0019c250 ori          r3, r24, 0
0019c254 ori          r4, r23, 0
0019c258 bl           0xe22c30
0019c25c b            0x19c068
0019c260 addic        r8, r20, 0x118
0019c264 ori          r4, r21, 0
0019c268 lwz          r7, 0x118(r20)
0019c26c cmpw         r4, r7
0019c270 bge          0x19c2dc
0019c274 lwz          r6, 8(r8)
0019c278 addic        r5, r8, 4
0019c27c cmpw         r6, r31
0019c280 bgt          0x19c2d0
0019c284 addic        r3, r7, -1
0019c288 ori          r9, r5, 0
0019c28c sldi         r5, r3, 3
0019c290 addc         r5, r20, r5
0019c294 addic        r3, r5, 0x11c
0019c298 cmpw         r9, r3
0019c29c beq          0x19c2c4
0019c2a0 clrldi       r3, r5, 0x20
0019c2a4 lwz          r5, 4(r8)
0019c2a8 lwz          r7, 0x11c(r3)
0019c2ac stw          r7, 4(r8)
0019c2b0 lwz          r7, 0x120(r3)
0019c2b4 stw          r7, 8(r8)
0019c2b8 stw          r5, 0x11c(r3)
0019c2bc stw          r6, 0x120(r3)
0019c2c0 lwz          r7, 0x118(r20)
0019c2c4 addic        r3, r7, -1
0019c2c8 stw          r3, 0x118(r20)
0019c2cc b            0x19c268
0019c2d0 addic        r8, r8, 8
0019c2d4 addic        r4, r4, 1
0019c2d8 b            0x19c268
0019c2dc ori          r4, r21, 0
0019c2e0 addic        r8, r19, 0xd9c
0019c2e4 lwz          r7, 0xd9c(r19)
0019c2e8 cmpw         r4, r7
0019c2ec bge          0x19c358
0019c2f0 lwz          r6, 8(r8)
0019c2f4 addic        r5, r8, 4
0019c2f8 cmpw         r6, r31
0019c2fc bgt          0x19c34c
0019c300 addic        r3, r7, -1
0019c304 ori          r9, r5, 0
0019c308 sldi         r5, r3, 3
0019c30c addc         r5, r19, r5
0019c310 addic        r3, r5, 0xda0
0019c314 cmpw         r9, r3
0019c318 beq          0x19c340
0019c31c clrldi       r3, r5, 0x20
0019c320 lwz          r5, 4(r8)
0019c324 lwz          r7, 0xda0(r3)
0019c328 stw          r7, 4(r8)
0019c32c lwz          r7, 0xda4(r3)
0019c330 stw          r7, 8(r8)
0019c334 stw          r5, 0xda0(r3)
0019c338 stw          r6, 0xda4(r3)
0019c33c lwz          r7, 0xd9c(r19)
0019c340 addic        r3, r7, -1
0019c344 stw          r3, 0xd9c(r19)
0019c348 b            0x19c2e4
0019c34c addic        r8, r8, 8
0019c350 addic        r4, r4, 1
0019c354 b            0x19c2e4
0019c358 addic        r30, r30, 1
0019c35c addic        r20, r20, 0xc84
0019c360 addic        r22, r22, 0x10
0019c364 addic        r19, r19, 0x204
0019c368 cmpwi        r30, 1
0019c36c blt          0x19bf10
0019c370 addi         r1, r1, 0x100
0019c374 b            0xd98a44
0019c378 stdu         r1, -0x70(r1)
0019c37c mflr         r0
0019c380 std          r0, 0x80(r1)
0019c384 lis          r3, 0x1a2
0019c388 lwz          r3, -0x97c(r3)
0019c38c cmpwi        r3, 0
0019c390 beq          0x19c398
0019c394 bl           0x19bee0
0019c398 ld           r0, 0x80(r1)
0019c39c mtlr         r0
0019c3a0 addi         r1, r1, 0x70
0019c3a4 blr          
