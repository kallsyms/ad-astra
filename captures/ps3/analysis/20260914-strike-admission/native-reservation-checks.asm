# reservation-native.asm: 0x00273ff4..0x00274054
0x00273ff4: 306103a8  addic r3, r1, 0x3a8
0x00273ff8: 309f0e08  addic r4, r31, 0xe08
0x00273ffc: 4bec9b85  bl 0x13db80
0x00274000: 80610080  lwz r3, 0x80(r1)
0x00274004: 30e10080  addic r7, r1, 0x80
0x00274008: 80a103a8  lwz r5, 0x3a8(r1)
0x0027400c: 78642ea4  sldi r4, r3, 5
0x00274010: 78661f24  sldi r6, r3, 3
0x00274014: 90a10078  stw r5, 0x78(r1)
0x00274018: 30630001  addic r3, r3, 1
0x0027401c: 7c843014  addc r4, r4, r6
0x00274020: 7c872014  addc r4, r7, r4
0x00274024: 90610080  stw r3, 0x80(r1)
0x00274028: 78840020  clrldi r4, r4, 0x20
0x0027402c: e87d0000  ld r3, 0(r29)
0x00274030: e8bd0008  ld r5, 8(r29)
0x00274034: e8dd0010  ld r6, 0x10(r29)
0x00274038: e8fd0018  ld r7, 0x18(r29)
0x0027403c: f8640008  std r3, 8(r4)
0x00274040: f8a40010  std r5, 0x10(r4)
0x00274044: f8c40018  std r6, 0x18(r4)
0x00274048: f8e40020  std r7, 0x20(r4)
0x0027404c: e87d0020  ld r3, 0x20(r29)
0x00274050: f8640028  std r3, 0x28(r4)

# reservation-native.asm: 0x002740dc..0x00274108
0x002740dc: 807f0df0  lwz r3, 0xdf0(r31)
0x002740e0: 811f6ba4  lwz r8, 0x6ba4(r31)
0x002740e4: 7ca707b4  extsw r7, r5
0x002740e8: 63640000  ori r4, r27, 0
0x002740ec: 38a0000c  li r5, 0xc
0x002740f0: 63860000  ori r6, r28, 0
0x002740f4: 81230000  lwz r9, 0(r3)
0x002740f8: 81290018  lwz r9, 0x18(r9)
0x002740fc: 81290000  lwz r9, 0(r9)
0x00274100: 7d2903a6  mtctr r9
0x00274104: 4e9e0421  bdnzctrl

# reservation-lookup.asm: 0x001dac78..0x001dad58
0x001dac78: 7c0802a6  mflr r0
0x001dac7c: 48bbdd99  bl 0xd98a14
0x001dac80: f821ff61  stdu r1, -0xa0(r1)
0x001dac84: f80100b0  std r0, 0xb0(r1)
0x001dac88: 607d0000  ori r29, r3, 0
0x001dac8c: 3b80ffff  li r28, -1
0x001dac90: 609e0000  ori r30, r4, 0
0x001dac94: 38c00000  li r6, 0
0x001dac98: 639f0000  ori r31, r28, 0
0x001dac9c: 80bd502c  lwz r5, 0x502c(r29)
0x001daca0: 7ca33430  srw r3, r5, r6
0x001daca4: 546307fe  clrlwi r3, r3, 0x1f
0x001daca8: 2c030000  cmpwi r3, 0
0x001dacac: 4182000c  beq 0x1dacb8
0x001dacb0: 60dc0000  ori r28, r6, 0
0x001dacb4: 48000014  b 0x1dacc8
0x001dacb8: 30c60001  addic r6, r6, 1
0x001dacbc: 7cc607b4  extsw r6, r6
0x001dacc0: 2c060013  cmpwi r6, 0x13
0x001dacc4: 4180ffdc  blt 0x1daca0
0x001dacc8: 63fb0000  ori r27, r31, 0
0x001daccc: 2c1cffff  cmpwi r28, -1
0x001dacd0: 4182007c  beq 0x1dad4c
0x001dacd4: 1c7c0250  mulli r3, r28, 0x250
0x001dacd8: 63c40000  ori r4, r30, 0
0x001dacdc: 7c7d1814  addc r3, r29, r3
0x001dace0: 38a00008  li r5, 8
0x001dace4: 30630008  addic r3, r3, 8
0x001dace8: 78630020  clrldi r3, r3, 0x20
0x001dacec: 487cc855  bl 0x9a7540
0x001dacf0: 2c030000  cmpwi r3, 0
0x001dacf4: 4082000c  bne 0x1dad00
0x001dacf8: 639b0000  ori r27, r28, 0
0x001dacfc: 48000050  b 0x1dad4c
0x001dad00: 30dc0001  addic r6, r28, 1
0x001dad04: 63e50000  ori r5, r31, 0
0x001dad08: 839d502c  lwz r28, 0x502c(r29)
0x001dad0c: 7cc607b4  extsw r6, r6
0x001dad10: 2c060013  cmpwi r6, 0x13
0x001dad14: 4080002c  bge 0x1dad40
0x001dad18: 7f833430  srw r3, r28, r6
0x001dad1c: 546307fe  clrlwi r3, r3, 0x1f
0x001dad20: 2c030000  cmpwi r3, 0
0x001dad24: 4182000c  beq 0x1dad30
0x001dad28: 60c50000  ori r5, r6, 0
0x001dad2c: 48000014  b 0x1dad40
0x001dad30: 30c60001  addic r6, r6, 1
0x001dad34: 7cc607b4  extsw r6, r6
0x001dad38: 2c060013  cmpwi r6, 0x13
0x001dad3c: 4180ffdc  blt 0x1dad18
0x001dad40: 60bc0000  ori r28, r5, 0
0x001dad44: 2c1cffff  cmpwi r28, -1
0x001dad48: 4082ff8c  bne 0x1dacd4
0x001dad4c: 63630000  ori r3, r27, 0
0x001dad50: 382100a0  addi r1, r1, 0xa0
0x001dad54: 48bbdd10  b 0xd98a64

# reservation-consumer.asm: 0x00337c30..0x00337c88
0x00337c30: 33e30008  addic r31, r3, 8
0x00337c34: 30810070  addic r4, r1, 0x70
0x00337c38: 63e30000  ori r3, r31, 0
0x00337c3c: 4bea303d  bl 0x1dac78
0x00337c40: 607d0000  ori r29, r3, 0
0x00337c44: 2c1dffff  cmpwi r29, -1
0x00337c48: 41820034  beq 0x337c7c
0x00337c4c: 63e30000  ori r3, r31, 0
0x00337c50: 63a40000  ori r4, r29, 0
0x00337c54: 4bea2f31  bl 0x1dab84
0x00337c58: 2c030000  cmpwi r3, 0
0x00337c5c: 41820020  beq 0x337c7c
0x00337c60: 63e30000  ori r3, r31, 0
0x00337c64: 63a40000  ori r4, r29, 0
0x00337c68: 4bea2f79  bl 0x1dabe0
0x00337c6c: 80630188  lwz r3, 0x188(r3)
0x00337c70: 2c03ffff  cmpwi r3, -1
0x00337c74: 40820008  bne 0x337c7c
0x00337c78: 3b800001  li r28, 1
0x00337c7c: 63830000  ori r3, r28, 0
0x00337c80: 382100a0  addi r1, r1, 0xa0
0x00337c84: 48a60de4  b 0xd98a68

# membership-masks.asm: 0x001dab84..0x001dab94
0x001dab84: 80635028  lwz r3, 0x5028(r3)
0x001dab88: 7c632430  srw r3, r3, r4
0x001dab8c: 546307fe  clrlwi r3, r3, 0x1f
0x001dab90: 4e800020  blr

# 13db80 copies the group generation from membership+4.
0x0013db80: 80840004  lwz r4, 4(r4)
0x0013db84: 90830000  stw r4, 0(r3)
0x0013db88: 4e800020  blr
