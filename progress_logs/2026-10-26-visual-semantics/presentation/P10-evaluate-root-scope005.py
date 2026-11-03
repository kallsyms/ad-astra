"""Bounded constant evaluation of one CUI property initializer; no target access."""
import hashlib, json, re, sys
from pathlib import Path
sys.path.insert(0, '/tmp/d1-visual-semantics-20261026/source/tools')
from elf_ppc_refs import parse_sections
from capstone import Cs, CS_ARCH_PPC, CS_MODE_64, CS_MODE_BIG_ENDIAN
base = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/P10-objective-count005')
data = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf').read_bytes()
assert hashlib.sha256(data).hexdigest() == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
sections = parse_sections(data)
def raw(address, size):
    section = next(s for s in sections if s.addr <= address and address+size <= s.addr+s.size)
    offset = section.offset+address-section.addr
    return data[offset:offset+size]
registers = {1: 0x10000000, 24: 0x75ec80, 25: 3, 26: 2, 27: 0, 22: 0x811c9dc5}
# These preserved callee-saved values and scratch slots are assigned by the
# same initializer before the selected straight-line block; exact source is
# retained in root-property-initializer-prefix006.json (75eda0..75f10c).
memory = {}
for offset, seed in ((0xf8, 0x1c60600), (0x108, 0x1c60620), (0x158, 0x1c60610)):
    for index, byte in enumerate(seed.to_bytes(8, 'big')):
        memory[0x10000000+offset+index] = byte
stores = []; reads = []
def value(token):
    if token.startswith('r'):
        return registers[int(token[1:])]
    return int(token, 0)
def address(token):
    match = re.fullmatch(r'(-?(?:0x[0-9a-f]+|\d+))\(r(\d+)\)', token)
    assert match, token
    return (registers[int(match[2])]+int(match[1], 0)) & 0xffffffff

def load(address, size):
    if all(address+i in memory for i in range(size)):
        return int.from_bytes(bytes(memory[address+i] for i in range(size)), 'big')
    if not (0x75ec80 <= address and address+size <= 0x75ed90):
        raise ValueError(f'uninitialized/out-of-literal-range read {address:08x}+{size}')
    blob = raw(address, size)
    reads.append({'address':f'{address:08x}','size':size,'hex':blob.hex()})
    return int.from_bytes(blob, 'big')

def store(pc, address, size, number):
    number &= (1 << (size*8))-1
    for i,b in enumerate(number.to_bytes(size, 'big')):
        memory[address+i] = b
    stores.append({'pc':f'{pc:08x}','address':address,'size':size,'value':number})

instructions = list(Cs(CS_ARCH_PPC, CS_MODE_64|CS_MODE_BIG_ENDIAN).disasm(raw(0x75f110, 0x75f920-0x75f110),0x75f110))
assert len(instructions)*4 == 0x75f920-0x75f110
for ins in instructions:
    op = ins.mnemonic; args = [x.strip() for x in ins.op_str.split(',')]
    if op in ('stw','std','stb'):
        store(ins.address, address(args[1]), {'stw':4,'std':8,'stb':1}[op], value(args[0])); continue
    target = int(args[0][1:])
    if op in ('li','lis'):
        result = value(args[1]) << (16 if op == 'lis' else 0)
    elif op in ('addi','addic'):
        result = value(args[1])+value(args[2])
    elif op in ('ori','xori'):
        result = (value(args[1]) | value(args[2])) if op == 'ori' else (value(args[1]) ^ value(args[2]))
    elif op == 'cntlzw':
        result = 32-(value(args[1]) & 0xffffffff).bit_length()
    elif op == 'rlwinm':
        source = value(args[1]) & 0xffffffff
        shift,begin,end = map(value,args[2:])
        rotated = ((source << shift)|(source >> ((32-shift)%32))) & 0xffffffff
        assert begin <= end
        mask = sum(1 << (31-bit) for bit in range(begin,end+1))
        result = rotated & mask
    elif op == 'clrldi':
        assert value(args[2]) == 32
        result = value(args[1]) & 0xffffffff
    elif op == 'ld':
        result = load(address(args[1]),8)
    else:
        raise ValueError(f'unsupported {ins.address:08x} {op} {ins.op_str}')
    registers[target] = result & 0xffffffffffffffff

assert raw(0x75f920,4).hex() == '4bff5665'
assert registers[3] == 0x1c60630 and registers[4] == 0x1c605f0
assert registers[5] == 0x189f8e8 and registers[7] == 53
rows=[]
for index in range(53):
 start=registers[5]+48*index
 blob=bytes(memory.get(start+i,0) for i in range(48))
 rows.append(dict(index=index,address=hex(start),raw_hex=blob.hex(),uid=blob[:8].hex(),words=[hex(int.from_bytes(blob[i:i+4],'big')) for i in range(8,48,4)],initialized_bytes=sum(start+i in memory for i in range(48))))
result=dict(range=['0075f110','0075f920'],code_sha256=hashlib.sha256(raw(0x75f110,0x810)).hexdigest(),registers={str(i):hex(registers[i]) for i in range(3,9)},literal_reads=reads,rows=rows,stores=stores,limits=['No native calls or runtime access. Start r24=0075ec80 assigned at0075ee1c/ee30; callee-saved seed/scratch values retained from this initializer; r1 is synthetic scratch.', 'Only already written scratch/global bytes or exact literal pool0075ec80..0075ed90 may be read.', 'Stopped before property-scope constructor00754f84; no native effects simulated.'])
out=base/'root-property-initializer-evaluation005.json';assert not out.exists();out.write_text(json.dumps(result,indent=2)+'\n')
print(json.dumps(dict(registers=result['registers'],row11=rows[11],rows_count=len(rows))))
