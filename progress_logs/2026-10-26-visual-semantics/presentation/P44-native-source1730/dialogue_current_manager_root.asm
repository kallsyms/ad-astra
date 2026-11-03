0019b118 lis          r4, 0x1a2
0019b11c li           r3, 0
0019b120 lwz          r4, -0x97c(r4)
0019b124 cmpwi        r4, 0
0019b128 beq          0x19b18c
0019b12c lwz          r4, 0(r4)
0019b130 cmpwi        r4, -1
0019b134 beq          0x19b18c
0019b138 lis          r5, 0x189
0019b13c srawi        r3, r4, 0xd
0019b140 clrlwi       r4, r4, 0x13
0019b144 srwi         r6, r3, 0x12
0019b148 lwz          r5, 0x6d50(r5)
0019b14c ori          r6, r6, 0x3ff
0019b150 and          r3, r6, r3
0019b154 slwi         r3, r3, 6
0019b158 lwz          r5, 0(r5)
0019b15c addc         r3, r5, r3
0019b160 clrldi       r3, r3, 0x20
0019b164 lwz          r5, 0x30(r3)
0019b168 mullw        r4, r4, r5
0019b16c lwz          r5, 0x10(r3)
0019b170 lwz          r3, 0x34(r3)
0019b174 addc         r4, r5, r4
0019b178 clrldi       r5, r4, 0x20
0019b17c lwz          r5, 8(r5)
0019b180 and          r3, r5, r3
0019b184 subfc        r3, r3, r4
0019b188 clrldi       r3, r3, 0x20
0019b18c blr          
