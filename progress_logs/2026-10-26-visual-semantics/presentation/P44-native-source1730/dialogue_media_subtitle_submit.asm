0019b470 mflr         r0
0019b474 bl           0xd98a0c
0019b478 stdu         r1, -0xe0(r1)
0019b47c std          r0, 0xf0(r1)
0019b480 ori          r31, r4, 0
0019b484 lis          r4, 0x189
0019b488 srawi        r5, r31, 0xd
0019b48c ori          r30, r3, 0
0019b490 srwi         r6, r5, 0x12
0019b494 lwz          r4, 0x6d50(r4)
0019b498 ori          r6, r6, 0x3ff
0019b49c and          r5, r6, r5
0019b4a0 slwi         r5, r5, 6
0019b4a4 lwz          r4, 0(r4)
0019b4a8 li           r7, 1
0019b4ac addc         r4, r4, r5
0019b4b0 clrlwi       r5, r31, 0x13
0019b4b4 clrldi       r4, r4, 0x20
0019b4b8 lwz          r3, 0x30(r4)
0019b4bc mullw        r3, r5, r3
0019b4c0 lwz          r5, 0x10(r4)
0019b4c4 lwz          r4, 0x34(r4)
0019b4c8 addc         r5, r5, r3
0019b4cc addic        r3, r1, 0x7c
0019b4d0 clrldi       r6, r5, 0x20
0019b4d4 lwz          r6, 8(r6)
0019b4d8 and          r4, r6, r4
0019b4dc subfc        r28, r4, r5
0019b4e0 clrldi       r28, r28, 0x20
0019b4e4 addic        r4, r28, 4
0019b4e8 stb          r7, 0x38(r28)
0019b4ec bl           0xbee188
0019b4f0 li           r29, 0
0019b4f4 lwz          r6, 0x7c(r1)
0019b4f8 ori          r5, r29, 0
0019b4fc cmpwi        r6, -1
0019b500 beq          0x19b558
0019b504 lis          r4, 0x189
0019b508 srawi        r3, r6, 0xd
0019b50c clrlwi       r6, r6, 0x13
0019b510 srwi         r7, r3, 0x12
0019b514 lwz          r4, 0x6d50(r4)
0019b518 ori          r7, r7, 0x3ff
0019b51c and          r3, r7, r3
0019b520 slwi         r3, r3, 6
0019b524 lwz          r4, 0(r4)
0019b528 addc         r3, r4, r3
0019b52c clrldi       r3, r3, 0x20
0019b530 lwz          r4, 0x30(r3)
0019b534 mullw        r4, r6, r4
0019b538 lwz          r6, 0x10(r3)
0019b53c lwz          r3, 0x34(r3)
0019b540 addc         r4, r6, r4
0019b544 clrldi       r6, r4, 0x20
0019b548 lwz          r6, 8(r6)
0019b54c and          r3, r6, r3
0019b550 subfc        r29, r3, r4
0019b554 clrldi       r29, r29, 0x20
0019b558 lis          r3, 0x1a2
0019b55c lis          r27, -0x7ee4
0019b560 ori          r27, r27, 0x9dc5
0019b564 lwz          r4, -0x8f0(r3)
0019b568 cmpwi        r4, 0
0019b56c beq          0x19b620
0019b570 lwz          r3, 0x14(r28)
0019b574 cmpwi        r3, -1
0019b578 beq          0x19b620
0019b57c li           r3, 3
0019b580 stw          r5, 0x80(r1)
0019b584 ori          r26, r27, 0
0019b588 mtctr        r3
0019b58c addic        r5, r1, 0x84
0019b590 stw          r27, 0(r5)
0019b594 addic        r5, r5, 4
0019b598 bdnz         0x19b590
0019b59c lis          r3, -1
0019b5a0 cmpwi        r29, 0
0019b5a4 ori          r3, r3, 0xffff
0019b5a8 clrldi       r6, r3, 0x20
0019b5ac beq          0x19b5dc
0019b5b0 ori          r4, r29, 0
0019b5b4 addic        r3, r1, 0x74
0019b5b8 lwz          r25, 0x1c(r29)
0019b5bc bl           0x19da04
0019b5c0 addic        r4, r1, 0x80
0019b5c4 lwz          r26, 0x74(r1)
0019b5c8 ori          r3, r29, 0
0019b5cc bl           0x19dad0
0019b5d0 lis          r4, 0x1a2
0019b5d4 ori          r6, r25, 0
0019b5d8 lwz          r4, -0x8f0(r4)
0019b5dc lwz          r5, 0x14(r28)
0019b5e0 addic        r3, r1, 0x78
0019b5e4 stw          r26, 0x70(r1)
0019b5e8 addic        r7, r1, 0x70
0019b5ec lwz          r10, 0(r4)
0019b5f0 addic        r8, r1, 0x80
0019b5f4 lwz          r9, 0(r10)
0019b5f8 lwz          r9, 0(r9)
0019b5fc mtctr        r9
0019b600 bdnzctrl     
0019b604 lwz          r3, 0x78(r1)
0019b608 stw          r3, 0x34(r28)
0019b60c cmpwi        r3, -1
0019b610 beq          0x19b620
0019b614 ori          r3, r30, 0
0019b618 ori          r4, r28, 0
0019b61c bl           0x19b190
0019b620 lis          r3, 0x1a2
0019b624 lwz          r3, -0x8ec(r3)
0019b628 cmpwi        r3, 0
0019b62c beq          0x19b690
0019b630 lwz          r3, 0x18(r28)
0019b634 cmpwi        r3, -1
0019b638 beq          0x19b690
0019b63c lwz          r3, 0x1c(r28)
0019b640 subfc        r3, r27, r3
0019b644 cmpwi        r3, 0
0019b648 beq          0x19b690
0019b64c lwz          r3, 0x28(r28)
0019b650 lwz          r4, 0x24(r28)
0019b654 subfc        r3, r4, r3
0019b658 extsw        r3, r3
0019b65c std          r3, 0x18(r1)
0019b660 lfd          f1, 0x18(r1)
0019b664 fcfid        f1, f1
0019b668 frsp         f1, f1
0019b66c bl           0x12fcac
0019b670 lis          r3, 0x1a2
0019b674 addic        r4, r28, 0x18
0019b678 lwz          r3, -0x8ec(r3)
0019b67c lwz          r5, 0(r3)
0019b680 lwz          r5, 0(r5)
0019b684 lwz          r5, 0(r5)
0019b688 mtctr        r5
0019b68c bdnzctrl     
0019b690 cmpwi        r29, 0
0019b694 beq          0x19b6a4
0019b698 ori          r3, r29, 0
0019b69c ori          r4, r31, 0
0019b6a0 bl           0x19dce4
0019b6a4 addi         r1, r1, 0xe0
0019b6a8 b            0xd98a5c
