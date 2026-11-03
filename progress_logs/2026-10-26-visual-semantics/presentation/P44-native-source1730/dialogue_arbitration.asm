0019bc24 mflr         r0
0019bc28 bl           0xd98a0c
0019bc2c stdu         r1, -0xb0(r1)
0019bc30 std          r0, 0xc0(r1)
0019bc34 ori          r26, r3, 0
0019bc38 lis          r3, 0x189
0019bc3c ori          r28, r4, 0
0019bc40 ori          r27, r5, 0
0019bc44 lwz          r6, 0(r26)
0019bc48 lwz          r3, 0x6d50(r3)
0019bc4c srawi        r7, r6, 0xd
0019bc50 clrlwi       r6, r6, 0x13
0019bc54 srwi         r8, r7, 0x12
0019bc58 ori          r8, r8, 0x3ff
0019bc5c lwz          r3, 0(r3)
0019bc60 and          r7, r8, r7
0019bc64 slwi         r7, r7, 6
0019bc68 addc         r3, r3, r7
0019bc6c clrldi       r3, r3, 0x20
0019bc70 li           r7, 0
0019bc74 li           r30, -1
0019bc78 lwz          r4, 0x30(r3)
0019bc7c mullw        r4, r6, r4
0019bc80 lwz          r5, 0x10(r3)
0019bc84 ori          r31, r30, 0
0019bc88 lwz          r3, 0x34(r3)
0019bc8c addc         r4, r5, r4
0019bc90 lwz          r6, 0x10(r28)
0019bc94 ori          r29, r31, 0
0019bc98 clrldi       r5, r4, 0x20
0019bc9c slwi         r8, r6, 4
0019bca0 addc         r26, r26, r8
0019bca4 lwz          r5, 8(r5)
0019bca8 stw          r7, 0(r27)
0019bcac and          r3, r5, r3
0019bcb0 lwz          r6, 0x30(r28)
0019bcb4 subfc        r3, r3, r4
0019bcb8 cmpwi        r6, -1
0019bcbc clrldi       r3, r3, 0x20
0019bcc0 lfs          f1, 0x144(r3)
0019bcc4 beq          0x19bcec
0019bcc8 addc         r4, r6, r6
0019bccc lwz          r5, 0xf8(r3)
0019bcd0 addc         r4, r6, r4
0019bcd4 addc         r3, r3, r5
0019bcd8 sldi         r4, r4, 2
0019bcdc addc         r3, r3, r4
0019bce0 clrldi       r3, r3, 0x20
0019bce4 lwz          r30, 0x110(r3)
0019bce8 lwz          r29, 0x10c(r3)
0019bcec bl           0x12fccc
0019bcf0 clrldi       r10, r26, 0x20
0019bcf4 lwz          r7, 0x24(r28)
0019bcf8 lis          r26, 0x189
0019bcfc lwz          r9, 0(r27)
0019bd00 addc         r3, r7, r3
0019bd04 lwz          r6, 0x110(r10)
0019bd08 lwz          r26, 0x6d50(r26)
0019bd0c lwz          r8, 0x30(r28)
0019bd10 cmpwi        r6, -1
0019bd14 lwz          r10, 0x108(r10)
0019bd18 beq          0x19bdb4
0019bd1c cmpwi        r31, -1
0019bd20 bne          0x19bdb4
0019bd24 srawi        r4, r6, 0xd
0019bd28 lwz          r11, 0(r26)
0019bd2c srwi         r5, r4, 0x12
0019bd30 ori          r5, r5, 0x3ff
0019bd34 and          r4, r5, r4
0019bd38 clrlwi       r5, r6, 0x13
0019bd3c slwi         r4, r4, 6
0019bd40 addc         r4, r11, r4
0019bd44 clrldi       r4, r4, 0x20
0019bd48 ori          r12, r29, 0
0019bd4c lwz          r11, 0x30(r4)
0019bd50 mullw        r5, r5, r11
0019bd54 lwz          r11, 0x10(r4)
0019bd58 lwz          r4, 0x34(r4)
0019bd5c addc         r5, r11, r5
0019bd60 lwz          r25, 4(r28)
0019bd64 clrldi       r11, r5, 0x20
0019bd68 lwz          r11, 8(r11)
0019bd6c and          r4, r11, r4
0019bd70 subfc        r11, r4, r5
0019bd74 clrldi       r11, r11, 0x20
0019bd78 lwz          r4, 4(r11)
0019bd7c cmpw         r25, r4
0019bd80 bne          0x19bd98
0019bd84 lwz          r4, 8(r28)
0019bd88 lwz          r5, 8(r11)
0019bd8c cmpw         r4, r5
0019bd90 bne          0x19bd98
0019bd94 ori          r12, r30, 0
0019bd98 lwz          r4, 0x30(r11)
0019bd9c cmpw         r4, r12
0019bda0 ble          0x19bda8
0019bda4 ori          r31, r6, 0
0019bda8 lwz          r6, 0(r11)
0019bdac cmpwi        r6, -1
0019bdb0 bne          0x19bd1c
0019bdb4 cmpwi        r10, -1
0019bdb8 beq          0x19be68
0019bdbc cmpwi        r31, -1
0019bdc0 bne          0x19be68
0019bdc4 srawi        r4, r10, 0xd
0019bdc8 lwz          r6, 0(r26)
0019bdcc srwi         r5, r4, 0x12
0019bdd0 ori          r5, r5, 0x3ff
0019bdd4 and          r4, r5, r4
0019bdd8 clrlwi       r5, r10, 0x13
0019bddc slwi         r4, r4, 6
0019bde0 addc         r4, r6, r4
0019bde4 clrldi       r4, r4, 0x20
0019bde8 lwz          r6, 0x30(r4)
0019bdec mullw        r5, r5, r6
0019bdf0 lwz          r6, 0x10(r4)
0019bdf4 lwz          r4, 0x34(r4)
0019bdf8 addc         r5, r6, r5
0019bdfc clrldi       r6, r5, 0x20
0019be00 lwz          r6, 8(r6)
0019be04 and          r4, r6, r4
0019be08 subfc        r6, r4, r5
0019be0c clrldi       r6, r6, 0x20
0019be10 lwz          r4, 0x24(r6)
0019be14 cmpw         r4, r3
0019be18 bge          0x19be68
0019be1c lwz          r4, 4(r28)
0019be20 lwz          r5, 4(r6)
0019be24 ori          r11, r29, 0
0019be28 cmpw         r4, r5
0019be2c bne          0x19be44
0019be30 lwz          r4, 8(r28)
0019be34 lwz          r5, 8(r6)
0019be38 cmpw         r4, r5
0019be3c bne          0x19be44
0019be40 ori          r11, r30, 0
0019be44 lwz          r4, 0x30(r6)
0019be48 cmpw         cr1, r4, r11
0019be4c cmpw         r4, r8
0019be50 crnand       cr0eq, cr0gt, cr1gt
0019be54 beq          0x19be5c
0019be58 ori          r31, r10, 0
0019be5c lwz          r10, 0(r6)
0019be60 cmpwi        r10, -1
0019be64 bne          0x19bdbc
0019be68 cmpwi        r31, -1
0019be6c beq          0x19bec8
0019be70 srawi        r3, r31, 0xd
0019be74 lwz          r5, 0(r26)
0019be78 srwi         r4, r3, 0x12
0019be7c ori          r4, r4, 0x3ff
0019be80 and          r3, r4, r3
0019be84 clrlwi       r4, r31, 0x13
0019be88 slwi         r3, r3, 6
0019be8c addc         r3, r5, r3
0019be90 clrldi       r3, r3, 0x20
0019be94 lwz          r5, 0x30(r3)
0019be98 mullw        r4, r4, r5
0019be9c lwz          r5, 0x10(r3)
0019bea0 lwz          r3, 0x34(r3)
0019bea4 addc         r4, r5, r4
0019bea8 clrldi       r5, r4, 0x20
0019beac lwz          r5, 8(r5)
0019beb0 and          r3, r5, r3
0019beb4 subfc        r3, r3, r4
0019beb8 clrldi       r3, r3, 0x20
0019bebc lwz          r9, 0x28(r3)
0019bec0 subfc        r9, r7, r9
0019bec4 stw          r9, 0(r27)
0019bec8 srawi        r3, r9, 0x1f
0019becc subfc        r3, r9, r3
0019bed0 srwi         r3, r3, 0x1f
0019bed4 addi         r1, r1, 0xb0
0019bed8 b            0xd98a5c
0019bedc blr          
