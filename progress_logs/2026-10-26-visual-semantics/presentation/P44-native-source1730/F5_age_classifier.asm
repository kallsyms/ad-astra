00c8dff0 mflr         r0
00c8dff4 addic        r12, r1, -8
00c8dff8 bl           0xd98ad0
00c8dffc bl           0xd98b28
00c8e000 stdu         r1, -0xb0(r1)
00c8e004 std          r0, 0xc0(r1)
00c8e008 ori          r30, r3, 0
00c8e00c lis          r3, 0x189
00c8e010 ori          r31, r4, 0
00c8e014 li           r29, 2
00c8e018 lwz          r5, 0(r30)
00c8e01c lwz          r3, 0x6d50(r3)
00c8e020 srawi        r6, r5, 0xd
00c8e024 clrlwi       r5, r5, 0x13
00c8e028 srwi         r7, r6, 0x12
00c8e02c ori          r7, r7, 0x3ff
00c8e030 lwz          r3, 0(r3)
00c8e034 and          r6, r7, r6
00c8e038 slwi         r6, r6, 6
00c8e03c addc         r3, r3, r6
00c8e040 lwz          r6, 4(r30)
00c8e044 clrldi       r3, r3, 0x20
00c8e048 lwz          r4, 0x30(r3)
00c8e04c mullw        r4, r5, r4
00c8e050 lwz          r5, 0x10(r3)
00c8e054 lwz          r3, 0x34(r3)
00c8e058 addc         r4, r5, r4
00c8e05c clrldi       r5, r4, 0x20
00c8e060 lwz          r5, 8(r5)
00c8e064 and          r3, r5, r3
00c8e068 subfc        r3, r3, r4
00c8e06c addc         r28, r3, r6
00c8e070 clrldi       r28, r28, 0x20
00c8e074 lwz          r3, 0x44(r28)
00c8e078 cmpwi        r3, -1
00c8e07c beq          0xc8e14c
00c8e080 lbz          r3, 0x54(r28)
00c8e084 extsb        r3, r3
00c8e088 addic        r3, r3, -2
00c8e08c cmpwi        r3, 0
00c8e090 beq          0xc8e104
00c8e094 lis          r3, 4
00c8e098 lfs          f31, 0x48(r28)
00c8e09c addi         r3, r3, -0x40e0
00c8e0a0 lfs          f1, 0(r3)
00c8e0a4 fcmpu        cr0, f31, f1
00c8e0a8 cror         cr1eq, cr0lt, cr0eq
00c8e0ac beq          cr1, 0xc8e104
00c8e0b0 ori          r3, r30, 0
00c8e0b4 bl           0x20fc00
00c8e0b8 extsw        r3, r3
00c8e0bc std          r3, 0x18(r1)
00c8e0c0 lfd          f1, 0x18(r1)
00c8e0c4 fcfid        f1, f1
00c8e0c8 frsp         f1, f1
00c8e0cc fmuls        f1, f31, f1
00c8e0d0 bl           0x996d74
00c8e0d4 fctiw        f1, f1
00c8e0d8 ori          r3, r30, 0
00c8e0dc stfd         f1, 0x70(r1)
00c8e0e0 lwz          r4, 0(r31)
00c8e0e4 ld           r5, 0x70(r1)
00c8e0e8 slwi         r5, r5, 0
00c8e0ec addc         r31, r4, r5
00c8e0f0 bl           0x20fb58
00c8e0f4 cmpw         r3, r31
00c8e0f8 ble          0xc8e104
00c8e0fc li           r29, 0
00c8e100 b            0xc8e150
00c8e104 ori          r3, r30, 0
00c8e108 bl           0xc8ddf4
00c8e10c cmpwi        r3, 0
00c8e110 beq          0xc8e150
00c8e114 lbz          r3, 0x54(r28)
00c8e118 extsb        r3, r3
00c8e11c cmpwi        cr1, r3, 2
00c8e120 cmpwi        cr6, r3, 0
00c8e124 cmpwi        r3, 1
00c8e128 bgt          0xc8e134
00c8e12c ble          cr6, 0xc8e150
00c8e130 b            0xc8e13c
00c8e134 ble          cr1, 0xc8e144
00c8e138 b            0xc8e150
00c8e13c li           r29, 0
00c8e140 b            0xc8e150
00c8e144 li           r29, 1
00c8e148 b            0xc8e150
00c8e14c li           r29, 0
00c8e150 ori          r3, r29, 0
00c8e154 addi         r1, r1, 0xb0
00c8e158 addic        r12, r1, -8
00c8e15c bl           0xd98b6c
00c8e160 b            0xd98bd8
