003a4778 mflr         r0
003a477c bl           0xd98a08
003a4780 stdu         r1, -0xd0(r1)
003a4784 std          r0, 0xe0(r1)
003a4788 ori          r27, r3, 0
003a478c lis          r3, 0x189
003a4790 ori          r26, r4, 0
003a4794 li           r30, 0
003a4798 lwz          r5, 0x4470(r27)
003a479c lwz          r3, 0x6d50(r3)
003a47a0 srawi        r6, r5, 0xd
003a47a4 clrlwi       r5, r5, 0x13
003a47a8 srwi         r7, r6, 0x12
003a47ac ori          r7, r7, 0x3ff
003a47b0 lwz          r3, 0(r3)
003a47b4 and          r6, r7, r6
003a47b8 slwi         r6, r6, 6
003a47bc lis          r7, 0x1ab
003a47c0 addc         r3, r3, r6
003a47c4 ori          r24, r30, 0
003a47c8 clrldi       r3, r3, 0x20
003a47cc ori          r25, r24, 0
003a47d0 ori          r29, r25, 0
003a47d4 lwz          r4, 0x30(r3)
003a47d8 ori          r28, r29, 0
003a47dc mullw        r4, r5, r4
003a47e0 lwz          r5, 0x10(r3)
003a47e4 lwz          r6, 0x34(r3)
003a47e8 addc         r4, r5, r4
003a47ec addic        r3, r1, 0x78
003a47f0 clrldi       r5, r4, 0x20
003a47f4 lwz          r5, 8(r5)
003a47f8 and          r5, r5, r6
003a47fc lwz          r6, -0x6b24(r7)
003a4800 subfc        r31, r5, r4
003a4804 stw          r6, 0x78(r1)
003a4808 clrldi       r31, r31, 0x20
003a480c bl           0x213e58
003a4810 cmpwi        r3, 0
003a4814 beq          0x3a4838
003a4818 lis          r4, 0x18f
003a481c lwz          r4, 0xb8c(r4)
003a4820 lwz          r5, 4(r3)
003a4824 lwz          r4, 0(r4)
003a4828 subfc        r4, r4, r5
003a482c cmpwi        r4, 0
003a4830 bne          0x3a4838
003a4834 lwz          r30, 8(r3)
003a4838 lis          r4, 0x1ab
003a483c addic        r3, r1, 0x74
003a4840 lwz          r4, -0x6b20(r4)
003a4844 stw          r4, 0x74(r1)
003a4848 bl           0x213e58
003a484c cmpwi        r3, 0
003a4850 beq          0x3a4874
003a4854 lis          r4, 0x18f
003a4858 lwz          r4, 0xb70(r4)
003a485c lwz          r5, 4(r3)
003a4860 lwz          r4, 0(r4)
003a4864 subfc        r4, r4, r5
003a4868 cmpwi        r4, 0
003a486c bne          0x3a4874
003a4870 lbz          r29, 8(r3)
003a4874 lis          r4, 0x1ab
003a4878 addic        r3, r1, 0x70
003a487c lwz          r4, -0x6b88(r4)
003a4880 stw          r4, 0x70(r1)
003a4884 bl           0x213e58
003a4888 cmpwi        r3, 0
003a488c beq          0x3a48b0
003a4890 lis          r4, 0x18f
003a4894 lwz          r4, 0xb70(r4)
003a4898 lwz          r5, 4(r3)
003a489c lwz          r4, 0(r4)
003a48a0 subfc        r4, r4, r5
003a48a4 cmpwi        r4, 0
003a48a8 bne          0x3a48b0
003a48ac lbz          r28, 8(r3)
003a48b0 bl           0x395040
003a48b4 lis          r5, -0x7ee4
003a48b8 lwz          r27, 0x445c(r27)
003a48bc lwz          r6, 0xc(r3)
003a48c0 ori          r5, r5, 0x9dc5
003a48c4 subfc        r4, r5, r6
003a48c8 cmpwi        r4, 0
003a48cc beq          0x3a48d8
003a48d0 lwz          r7, 4(r3)
003a48d4 b            0x3a48e0
003a48d8 lwz          r6, 0xc(r31)
003a48dc lwz          r7, 4(r31)
003a48e0 stw          r7, 0x3fb8(r26)
003a48e4 stw          r6, 0x3fbc(r26)
003a48e8 lwz          r7, 8(r3)
003a48ec subfc        r4, r5, r7
003a48f0 cmpwi        r4, 0
003a48f4 beq          0x3a4900
003a48f8 lwz          r6, 4(r3)
003a48fc b            0x3a4908
003a4900 lwz          r7, 8(r31)
003a4904 lwz          r6, 4(r31)
003a4908 extsw        r3, r30
003a490c lis          r30, 0x1c1
003a4910 std          r3, 0x18(r1)
003a4914 stw          r6, 0x3fb0(r26)
003a4918 li           r3, -1
003a491c stw          r7, 0x3fb4(r26)
003a4920 lwz          r30, 0x7830(r30)
003a4924 lfd          f1, 0x18(r1)
003a4928 ori          r7, r24, 0
003a492c stb          r28, 0x40c4(r26)
003a4930 ori          r8, r3, 0
003a4934 fcfid        f1, f1
003a4938 ori          r6, r7, 0
003a493c frsp         f1, f1
003a4940 stfs         f1, 0x3fc0(r26)
003a4944 lwz          r9, 0x28(r31)
003a4948 cmpwi        r9, 0
003a494c ble          0x3a4984
003a4950 lwz          r4, 0x2c(r31)
003a4954 addc         r4, r31, r4
003a4958 addc         r4, r4, r7
003a495c clrldi       r4, r4, 0x20
003a4960 lwz          r4, 0x3c(r4)
003a4964 cmpw         r4, r30
003a4968 bne          0x3a4974
003a496c ori          r3, r6, 0
003a4970 b            0x3a4984
003a4974 addic        r6, r6, 1
003a4978 addic        r7, r7, 0x14
003a497c cmpw         r6, r9
003a4980 blt          0x3a4950
003a4984 addic        r3, r3, 1
003a4988 stb          r29, 0x40c6(r26)
003a498c ori          r6, r24, 0
003a4990 cntlzw       r3, r3
003a4994 ori          r29, r6, 0
003a4998 rlwinm       r3, r3, 0x1b, 0x1f, 0x1f
003a499c xori         r3, r3, 1
003a49a0 stb          r3, 0x40c5(r26)
003a49a4 lwz          r7, 0x18(r31)
003a49a8 cmpwi        r7, 0
003a49ac ble          0x3a4b10
003a49b0 lwz          r3, 0x1c(r31)
003a49b4 addc         r3, r31, r3
003a49b8 addc         r4, r3, r29
003a49bc clrldi       r4, r4, 0x20
003a49c0 lwz          r4, 0x2c(r4)
003a49c4 cmpw         r4, r27
003a49c8 bne          0x3a49d4
003a49cc ori          r8, r6, 0
003a49d0 b            0x3a49e4
003a49d4 addic        r6, r6, 1
003a49d8 addic        r29, r29, 0x20
003a49dc cmpw         r6, r7
003a49e0 blt          0x3a49b0
003a49e4 cmpwi        r8, -1
003a49e8 beq          0x3a4b10
003a49ec sldi         r4, r8, 5
003a49f0 addc         r3, r3, r4
003a49f4 clrldi       r30, r3, 0x20
003a49f8 addic        r8, r3, 0x1c
003a49fc ori          r3, r25, 0
003a4a00 clrldi       r8, r8, 0x20
003a4a04 lwz          r4, 0x48(r30)
003a4a08 ori          r11, r8, 0
003a4a0c stw          r4, 0x4108(r26)
003a4a10 lwz          r4, 0x3c(r30)
003a4a14 stw          r4, 0x40fc(r26)
003a4a18 lwz          r4, 0x30(r30)
003a4a1c cmpw         r3, r4
003a4a20 bge          0x3a4b10
003a4a24 lbz          r6, 0x18(r11)
003a4a28 lwz          r4, 0x2c(r31)
003a4a2c extsb        r6, r6
003a4a30 lwz          r7, 0x3fdc(r26)
003a4a34 addc         r29, r31, r4
003a4a38 sldi         r4, r6, 4
003a4a3c sldi         r9, r6, 2
003a4a40 cmpwi        r7, 6
003a4a44 addc         r4, r4, r9
003a4a48 addc         r29, r29, r4
003a4a4c beq          0x3a4b04
003a4a50 sldi         r4, r7, 5
003a4a54 sldi         r9, r7, 2
003a4a58 addic        r7, r7, 1
003a4a5c subfc        r4, r9, r4
003a4a60 clrldi       r12, r29, 0x20
003a4a64 addc         r4, r26, r4
003a4a68 stw          r7, 0x3fdc(r26)
003a4a6c clrldi       r7, r4, 0x20
003a4a70 lwz          r9, 0x3c(r12)
003a4a74 lwz          r10, 4(r31)
003a4a78 stw          r10, 0x3fe0(r7)
003a4a7c stw          r9, 0x3fe4(r7)
003a4a80 lwz          r29, 0x40(r12)
003a4a84 subfc        r4, r5, r29
003a4a88 cmpwi        r4, 0
003a4a8c beq          0x3a4a98
003a4a90 ori          r9, r29, 0
003a4a94 lwz          r10, 4(r31)
003a4a98 stw          r10, 0x3fe8(r7)
003a4a9c stw          r9, 0x3fec(r7)
003a4aa0 lwz          r4, 0x44(r12)
003a4aa4 lwz          r9, 4(r31)
003a4aa8 stw          r4, 0x3ff4(r7)
003a4aac stw          r9, 0x3ff0(r7)
003a4ab0 lbz          r4, 0x48(r12)
003a4ab4 ori          r12, r8, 0
003a4ab8 stb          r4, 0x3ff8(r7)
003a4abc lwz          r9, 0x3c(r30)
003a4ac0 ori          r7, r24, 0
003a4ac4 lwz          r10, 0x3fdc(r26)
003a4ac8 cmpwi        r9, 0
003a4acc ble          0x3a4b04
003a4ad0 lbz          r4, 0x24(r12)
003a4ad4 extsb        r4, r4
003a4ad8 cmpw         r4, r6
003a4adc bne          0x3a4af4
003a4ae0 addc         r4, r26, r7
003a4ae4 addic        r6, r10, -1
003a4ae8 clrldi       r4, r4, 0x20
003a4aec stb          r6, 0x4100(r4)
003a4af0 b            0x3a4b04
003a4af4 addic        r7, r7, 1
003a4af8 addic        r12, r12, 1
003a4afc cmpw         r7, r9
003a4b00 blt          0x3a4ad0
003a4b04 addic        r11, r11, 1
003a4b08 addic        r3, r3, 1
003a4b0c b            0x3a4a18
003a4b10 ori          r3, r26, 0
003a4b14 lwz          r4, 0x40f0(r26)
003a4b18 cmpw         r25, r4
003a4b1c bge          0x3a4b90
003a4b20 lwz          r5, 0x40f4(r3)
003a4b24 addic        r4, r5, 1
003a4b28 cmpwi        r4, 0
003a4b2c beq          0x3a4b84
003a4b30 sldi         r4, r5, 4
003a4b34 sldi         r5, r5, 2
003a4b38 addc         r4, r4, r5
003a4b3c lwz          r5, 0x2c(r31)
003a4b40 lwz          r6, 0x4088(r26)
003a4b44 addc         r5, r31, r5
003a4b48 sldi         r7, r6, 5
003a4b4c addc         r4, r5, r4
003a4b50 sldi         r5, r6, 2
003a4b54 clrldi       r4, r4, 0x20
003a4b58 subfc        r5, r5, r7
003a4b5c addic        r6, r6, 1
003a4b60 addc         r5, r26, r5
003a4b64 clrldi       r5, r5, 0x20
003a4b68 stw          r6, 0x4088(r26)
003a4b6c lwz          r6, 0x3c(r4)
003a4b70 lwz          r7, 4(r31)
003a4b74 stw          r7, 0x408c(r5)
003a4b78 stw          r6, 0x4090(r5)
003a4b7c lbz          r4, 0x48(r4)
003a4b80 stb          r4, 0x40a4(r5)
003a4b84 addic        r3, r3, 4
003a4b88 addic        r25, r25, 1
003a4b8c b            0x3a4b14
003a4b90 addi         r1, r1, 0xd0
003a4b94 b            0xd98a58
