#!/usr/bin/env python3
"""Independent RSX (NV40) fragment-program disassembler.

Decodes a raw .fp ucode dump (as emitted by RPCS3's d1_dump_fragment_div_candidate)
so its instruction stream can be compared op-by-op against RPCS3's generated GLSL,
to verify the decompiler translated the shader faithfully.

Bit layout + word swap taken from the local rpcs3 source:
  decode_instruction: per-32-bit word  ((raw<<8)&0xff00ff00) | ((raw>>8)&0x00ff00ff)
  OPDEST/SRC0/SRC1/SRC2 unions in RSXFragmentProgram.h (LSB-first C bitfields).
"""
import struct, sys

OPC = {
0x00:"NOP",0x01:"MOV",0x02:"MUL",0x03:"ADD",0x04:"MAD",0x05:"DP3",0x06:"DP4",0x07:"DST",
0x08:"MIN",0x09:"MAX",0x0A:"SLT",0x0B:"SGE",0x0C:"SLE",0x0D:"SGT",0x0E:"SNE",0x0F:"SEQ",
0x10:"FRC",0x11:"FLR",0x12:"KIL",0x13:"PK4",0x14:"UP4",0x15:"DDX",0x16:"DDY",0x17:"TEX",
0x18:"TXP",0x19:"TXD",0x1A:"RCP",0x1B:"RSQ",0x1C:"EX2",0x1D:"LG2",0x1E:"LIT",0x1F:"LRP",
0x20:"STR",0x21:"SFL",0x22:"COS",0x23:"SIN",0x24:"PK2",0x25:"UP2",0x26:"POW",0x27:"PKB",
0x28:"UPB",0x29:"PK16",0x2A:"UP16",0x2B:"BEM",0x2C:"PKG",0x2D:"UPG",0x2E:"DP2A",0x2F:"TXL",
0x31:"TXB",0x33:"TEXBEM",0x34:"TXPBEM",0x35:"BEMLUM",0x36:"REFL",0x37:"TIMESWTEX",0x38:"DP2",
0x39:"NRM",0x3A:"DIV",0x3B:"DIVSQ",0x3C:"LIF",0x3D:"FENCT",0x3E:"FENCB",
0x40:"BRK",0x41:"CAL",0x42:"IFE",0x43:"LOOP",0x44:"REP",0x45:"RET",
}
REG_TABLE = ["WPOS","COL0","COL1","FOGC","TEX0","TEX1","TEX2","TEX3","TEX4","TEX5","TEX6",
             "TEX7","TEX8","TEX9","SSA"]  # input attribute index -> name
SW = "xyzw"

def swap(w):
    return (((w << 8) & 0xff00ff00) | ((w >> 8) & 0x00ff00ff)) & 0xffffffff

def bits(v, off, n):
    return (v >> off) & ((1 << n) - 1)

def decode_src(h, operand):
    if operand not in (0, 1, 2):
        raise ValueError("source operand must be 0, 1, or 2")
    # SRC0 puts execution predicates at bits18..20 and abs at bit29.
    # SRC1/SRC2 put abs at bit18; only SRC2 has indexed-input fields.
    abs_bit = 29 if operand == 0 else 18
    return dict(reg_type=bits(h,0,2), idx=bits(h,2,6), fp16=bits(h,8,1),
                sx=bits(h,9,2), sy=bits(h,11,2), sz=bits(h,13,2), sw=bits(h,15,2),
                neg=bits(h,17,1), abs=bits(h,abs_bit,1),
                addr_reg=bits(h,19,11) if operand == 2 else 0,
                use_index=bits(h,30,1) if operand == 2 else 0)

def sw_str(s):
    z = SW[s['sx']]+SW[s['sy']]+SW[s['sz']]+SW[s['sw']]
    return "" if z == "xyzw" else "."+z

def src_str(s, dst):
    rt = s['reg_type']
    if rt == 0:  # temp
        base = ("H" if s['fp16'] else "R") + str(s['idx'])
    elif rt == 1:  # input attribute
        rid = (s['addr_reg']+4) if s['use_index'] else dst['src_attr']
        base = REG_TABLE[rid] if rid < len(REG_TABLE) else f"in{rid}"
    elif rt == 2:  # inline constant
        base = "CONST"
    else:
        base = "UNK"
    m = ("-" if s['neg'] else "") + ("|" if s['abs'] else "")
    return m + base + sw_str(s) + ("|" if s['abs'] else "")

def main(path):
    data = open(path,'rb').read()
    n = len(data)//16
    pc = 0
    line = 0
    while pc < n:
        raw = struct.unpack_from('<4I', data, pc*16)
        w = [swap(x) for x in raw]
        d, s0h, s1h, s2h = w
        dst = dict(end=bits(d,0,1), reg=bits(d,1,6), fp16=bits(d,7,1), set_cond=bits(d,8,1),
                   mx=bits(d,9,1), my=bits(d,10,1), mz=bits(d,11,1), mw=bits(d,12,1),
                   src_attr=bits(d,13,4), tex=bits(d,17,4), bx2=bits(d,21,1), prec=bits(d,22,2),
                   opcode=bits(d,24,6), no_dest=bits(d,30,1), sat=bits(d,31,1))
        opcode_hi = bits(s1h,31,1)
        op = dst['opcode']
        if opcode_hi and dst['no_dest'] and not dst['set_cond'] and dst['opcode'] <= (0x45-0x40):
            op = dst['opcode'] | 0x40
        s0,s1,s2 = decode_src(s0h,0),decode_src(s1h,1),decode_src(s2h,2)
        has_const = any(s['reg_type']==2 for s in (s0,s1,s2))

        if op == 0x00:  # NOP: may still consume a literal
            print(f"[{pc:3}]      NOP" + ("  (+literal)" if has_const else ""))
            pc += 2 if has_const else 1
            continue

        name = OPC.get(op, f"OP_{op:02x}")
        mask = "".join(c for c,b in zip("xyzw",(dst['mx'],dst['my'],dst['mz'],dst['mw'])) if b)
        mask = "" if mask=="xyzw" else "."+mask
        dreg = ("" if dst['no_dest'] else
                (("H" if dst['fp16'] else "R")+str(dst['reg'])+mask))
        # source operand count by opcode
        n_src = {0x01:1,0x1A:1,0x1B:1,0x1C:1,0x1D:1,0x10:1,0x11:1,0x22:1,0x23:1,0x39:1,
                 0x17:1,0x2F:1,0x31:1,0x18:1,0x12:1,0x1E:1,0x3C:1}.get(op, 2)
        if op == 0x04 or op==0x1F: n_src = 3  # MAD, LRP
        if op in (0x3A,0x3B): n_src = 2       # DIV, DIVSQ
        srcs = [s0,s1,s2][:n_src]
        sat = "_sat" if dst['sat'] else ""
        cc = "  (setcc)" if dst['set_cond'] else ""
        texs = f" tex{dst['tex']}" if op in (0x17,0x2F,0x31,0x18,0x19) else ""
        const_val = ""
        if has_const:
            lw = [swap(x) for x in struct.unpack_from('<4I', data, (pc+1)*16)]
            fv = struct.unpack('<4f', struct.pack('<4I', *lw))
            const_val = "  CONST=(%.4g,%.4g,%.4g,%.4g)" % fv
        line += 1
        print(f"[{pc:3}] {line:3} {name}{sat:4}{texs}  {dreg:10} <= " +
              ", ".join(src_str(s,dst) for s in srcs) + const_val + cc +
              ("   END" if dst['end'] else ""))
        pc += 2 if has_const else 1

if __name__ == "__main__":
    main(sys.argv[1])
