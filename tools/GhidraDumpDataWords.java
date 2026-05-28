// Dump BE32 data words and resolve simple PS3 OPD entries.
//
// Run with:
// analyzeHeadless /path/to/project project_name -readOnly -noanalysis \
//   -process EBOOT.elf -scriptPath tools -postScript GhidraDumpDataWords.java \
//   0x012b7f20 0x80 0x012b8420 0x80

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.address.AddressSpace;
import ghidra.program.model.listing.Function;
import ghidra.program.model.mem.Memory;

public class GhidraDumpDataWords extends GhidraScript {
    @Override
    public void run() throws Exception {
        String[] args = getScriptArgs();
        if (args.length == 0 || args.length % 2 != 0) {
            println("usage: GhidraDumpDataWords.java 0xADDRESS LENGTH [0xADDRESS LENGTH...]");
            return;
        }

        AddressSpace space = currentProgram.getAddressFactory().getDefaultAddressSpace();
        Memory memory = currentProgram.getMemory();
        for (int i = 0; i < args.length; i += 2) {
            Address start = parseAddress(space, args[i]);
            long length = Long.decode(args[i + 1]);
            println("dump_words " + start + " len=0x" + Long.toHexString(length));
            for (long off = 0; off < length; off += 4) {
                Address addr = start.addNoWrap(off);
                int word = memory.getInt(addr);
                long value = word & 0xffffffffL;
                StringBuilder line = new StringBuilder();
                line.append(String.format("  +0x%04x %s = 0x%08x", off, addr, value));

                Address pointed = toAddress(space, value);
                if (pointed != null && memory.contains(pointed)) {
                    line.append(" -> ").append(pointed);
                    Function func = getFunctionAt(pointed);
                    if (func != null) {
                        line.append(" func=").append(func.getName());
                    }

                    long[] opd = readTwoWords(memory, pointed);
                    if (opd != null) {
                        long opdTarget = opd[0];
                        long opdToc = opd[1];
                        Address targetAddr = toAddress(space, opdTarget);
                        if (targetAddr != null && memory.contains(targetAddr)) {
                            line.append(String.format(" opd_target=0x%08x", opdTarget));
                            Function targetFunc = getFunctionAt(targetAddr);
                            if (targetFunc != null) {
                                line.append(" target_func=").append(targetFunc.getName());
                            }
                            line.append(String.format(" toc=0x%08x", opdToc));
                        }
                    }
                }

                println(line.toString());
            }
        }
    }

    private Address parseAddress(AddressSpace space, String text) throws Exception {
        String value = text.trim().toLowerCase();
        if (value.startsWith("0x")) {
            value = value.substring(2);
        }
        return space.getAddress(value);
    }

    private Address toAddress(AddressSpace space, long value) {
        try {
            return space.getAddress(Long.toHexString(value));
        } catch (Exception e) {
            return null;
        }
    }

    private long[] readTwoWords(Memory memory, Address addr) {
        try {
            if (!memory.contains(addr) || !memory.contains(addr.addNoWrap(7))) {
                return null;
            }
            return new long[] {
                memory.getInt(addr) & 0xffffffffL,
                memory.getInt(addr.addNoWrap(4)) & 0xffffffffL,
            };
        } catch (Exception e) {
            return null;
        }
    }
}
