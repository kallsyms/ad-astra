00455008 mflr         r0
0045500c bl           0xd98a18
00455010 stdu         r1, -0xb0(r1)
00455014 std          r0, 0xc0(r1)
00455018 ori          r31, r3, 0
0045501c bl           0x1f4ad0
00455020 ori          r29, r3, 0
00455024 ori          r3, r31, 0
00455028 bl           0x1f4918
0045502c ori          r30, r3, 0
00455030 lwz          r3, 0x30(r29)
00455034 addic        r31, r29, 0x24
00455038 cmpwi        r3, -1
0045503c bne          0x455064
00455040 lwz          r3, 0x34(r29)
00455044 cmpwi        r3, -1
00455048 beq          0x4550f8
0045504c lis          r3, -0x7ee4
00455050 lwz          r4, 0x38(r29)
00455054 ori          r3, r3, 0x9dc5
00455058 subfc        r3, r3, r4
0045505c cmpwi        r3, 0
00455060 beq          0x4550f8
00455064 li           r4, 0
00455068 addic        r3, r1, 0x7c
0045506c stb          r4, 0x8c(r1)
00455070 bl           0x136b68
00455074 lwz          r4, 0x7c(r1)
00455078 cmpwi        r4, -1
0045507c beq          0x455094
00455080 addic        r3, r1, 0x80
00455084 bl           0x72928c
00455088 lwz          r3, 0x80(r1)
0045508c stb          r3, 0x8c(r1)
00455090 b            0x4550e0
00455094 bl           0x1cb82c
00455098 cmpwi        r3, 0
0045509c beq          0x4550e0
004550a0 bl           0x1cb820
004550a4 lwz          r4, 0(r3)
004550a8 lwz          r4, 0x34(r4)
004550ac lwz          r4, 0(r4)
004550b0 mtctr        r4
004550b4 bdnzctrl     
004550b8 ori          r28, r3, 0
004550bc bl           0x2afa6c
004550c0 cmpwi        r3, 0
004550c4 beq          0x4550e0
004550c8 ori          r4, r3, 0
004550cc addic        r5, r1, 0x8c
004550d0 ori          r3, r28, 0
004550d4 lbz          r4, 9(r4)
004550d8 extsb        r4, r4
004550dc bl           0x71f7d0
004550e0 lbz          r3, 0x8c(r1)
004550e4 extsb        r3, r3
004550e8 addic        r3, r3, -1
004550ec cmpwi        r3, 0
004550f0 bne          0x4550f8
004550f4 addic        r31, r29, 0x30
004550f8 lwz          r3, 0(r31)
004550fc cmpwi        r3, -1
00455100 bne          0x455128
00455104 lwz          r3, 4(r31)
00455108 cmpwi        r3, -1
0045510c beq          0x455194
00455110 lis          r3, -0x7ee4
00455114 lwz          r4, 8(r31)
00455118 ori          r3, r3, 0x9dc5
0045511c subfc        r3, r3, r4
00455120 cmpwi        r3, 0
00455124 beq          0x455194
00455128 lfs          f1, 4(r30)
0045512c stfs         f1, 0x70(r1)
00455130 bl           0x19b118
00455134 cmpwi        r3, 0
00455138 beq          0x455194
0045513c addic        r9, r1, 0x78
00455140 lwz          r5, 0x20(r29)
00455144 addic        r7, r3, 0xfc
00455148 lis          r4, -1
0045514c ori          r3, r9, 0
00455150 stw          r5, 0x74(r1)
00455154 ori          r4, r4, 0xffff
00455158 ori          r6, r31, 0
0045515c clrldi       r4, r4, 0x20
00455160 addic        r5, r1, 0x74
00455164 addic        r8, r1, 0x70
00455168 bl           0x19cd24
0045516c lfs          f1, 0x70(r1)
00455170 bl           0x12fccc
00455174 stw          r3, 8(r30)
00455178 lwz          r4, 0x78(r1)
0045517c addic        r3, r1, 0x84
00455180 bl           0xbee110
00455184 lwz          r3, 0x84(r1)
00455188 stw          r3, 0x10(r30)
0045518c lwz          r3, 0x88(r1)
00455190 stw          r3, 0x14(r30)
00455194 addi         r1, r1, 0xb0
00455198 b            0xd98a68
