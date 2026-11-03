00c8d988 mflr         r0
00c8d98c addic        r12, r1, -8
00c8d990 bl           0xd98ac8
00c8d994 bl           0xd98b28
00c8d998 stdu         r1, -0x8f0(r1)
00c8d99c std          r0, 0x900(r1)
00c8d9a0 ori          r31, r3, 0
00c8d9a4 lis          r3, 0x189
00c8d9a8 ori          r28, r4, 0
00c8d9ac li           r29, 0
00c8d9b0 lwz          r5, 0(r31)
00c8d9b4 lwz          r3, 0x6d50(r3)
00c8d9b8 srawi        r6, r5, 0xd
00c8d9bc clrlwi       r5, r5, 0x13
00c8d9c0 srwi         r7, r6, 0x12
00c8d9c4 ori          r7, r7, 0x3ff
00c8d9c8 lwz          r3, 0(r3)
00c8d9cc and          r6, r7, r6
00c8d9d0 slwi         r6, r6, 6
00c8d9d4 addc         r3, r3, r6
00c8d9d8 lwz          r6, 4(r31)
00c8d9dc clrldi       r3, r3, 0x20
00c8d9e0 li           r7, -1
00c8d9e4 lwz          r8, 0x30(r3)
00c8d9e8 mullw        r5, r5, r8
00c8d9ec lwz          r8, 0x10(r3)
00c8d9f0 lwz          r3, 0x34(r3)
00c8d9f4 addc         r4, r8, r5
00c8d9f8 clrldi       r5, r4, 0x20
00c8d9fc lwz          r5, 8(r5)
00c8da00 stw          r29, 0xa8(r1)
00c8da04 and          r3, r5, r3
00c8da08 stw          r29, 0x98(r1)
00c8da0c addic        r5, r1, 0xac
00c8da10 stw          r7, 0x9c(r1)
00c8da14 subfc        r3, r3, r4
00c8da18 stw          r29, 0x94(r1)
00c8da1c cmpwi        r5, 0
00c8da20 addc         r30, r3, r6
00c8da24 clrldi       r30, r30, 0x20
00c8da28 lwz          r4, 0x44(r30)
00c8da2c beq          0xc8da38
00c8da30 addic        r29, r1, 0xa4
00c8da34 subfc        r29, r29, r5
00c8da38 li           r5, 0x800
00c8da3c li           r6, 0
00c8da40 stw          r29, 0xa4(r1)
00c8da44 li           r7, -1
00c8da48 addic        r3, r1, 0x94
00c8da4c stw          r5, 0xa0(r1)
00c8da50 stw          r6, 0xa8(r1)
00c8da54 stw          r6, 0x98(r1)
00c8da58 stw          r7, 0x9c(r1)
00c8da5c stw          r6, 0x94(r1)
00c8da60 bl           0x1f7f74
00c8da64 lis          r29, 0x1a2
00c8da68 cmpwi        r3, 0
00c8da6c addic        r29, r29, 0x1cb0
00c8da70 beq          0xc8dcc0
00c8da74 addic        r26, r1, 0x94
00c8da78 ori          r3, r26, 0
00c8da7c bl           0x1f83f0
00c8da80 ori          r27, r3, 0
00c8da84 lis          r4, 0x18e
00c8da88 lis          r5, 0x18e
00c8da8c lbz          r3, 0x68(r27)
00c8da90 ori          r6, r3, 0x40
00c8da94 ori          r3, r26, 0
00c8da98 stb          r6, 0x68(r27)
00c8da9c lwz          r4, -0xb20(r4)
00c8daa0 lwz          r5, -0xb24(r5)
00c8daa4 lwz          r4, 0(r4)
00c8daa8 lwz          r5, 0(r5)
00c8daac bl           0x1f7724
00c8dab0 cmpwi        r3, 0
00c8dab4 beq          0xc8dac0
00c8dab8 li           r4, 1
00c8dabc stb          r4, 8(r3)
00c8dac0 addic        r3, r1, 0x94
00c8dac4 bl           0x201780
00c8dac8 ori          r26, r3, 0
00c8dacc cmpwi        r26, 0
00c8dad0 beq          0xc8db60
00c8dad4 lwz          r3, 0x10(r26)
00c8dad8 cmpwi        r3, 0x20
00c8dadc beq          0xc8db60
00c8dae0 ori          r3, r31, 0
00c8dae4 bl           0x20fb58
00c8dae8 lwz          r4, 0(r28)
00c8daec subfc        r3, r4, r3
00c8daf0 extsw        r3, r3
00c8daf4 std          r3, 0x18(r1)
00c8daf8 ori          r3, r31, 0
00c8dafc lfd          f1, 0x18(r1)
00c8db00 fcfid        f1, f1
00c8db04 frsp         f31, f1
00c8db08 bl           0x20fc00
00c8db0c extsw        r3, r3
00c8db10 std          r3, 0x18(r1)
00c8db14 lwz          r3, 0x10(r26)
00c8db18 lfd          f1, 0x18(r1)
00c8db1c fcfid        f1, f1
00c8db20 slwi         r5, r3, 5
00c8db24 addic        r3, r3, 1
00c8db28 lis          r4, 0x1c3
00c8db2c addc         r5, r26, r5
00c8db30 li           r6, 0x70
00c8db34 stw          r3, 0x10(r26)
00c8db38 clrldi       r3, r5, 0x20
00c8db3c lwz          r4, -0x5e70(r4)
00c8db40 li           r5, 0x30
00c8db44 frsp         f1, f1
00c8db48 stw          r4, 0x20(r3)
00c8db4c fdivs        f1, f31, f1
00c8db50 stfs         f1, 0x70(r1)
