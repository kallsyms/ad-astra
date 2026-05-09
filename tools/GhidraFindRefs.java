// Find Ghidra references and raw BE32 address occurrences for PS3 EBOOT work.
//
// Run with:
// analyzeHeadless /path/to/project project_name -readOnly -noanalysis \
//   -process EBOOT.elf -scriptPath tools -postScript GhidraFindRefs.java \
//   0x011fbf24 0x011fbeb0

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.address.AddressSpace;
import ghidra.program.model.listing.Function;
import ghidra.program.model.mem.Memory;
import ghidra.program.model.symbol.Reference;
import ghidra.program.model.symbol.ReferenceIterator;
import ghidra.program.model.symbol.ReferenceManager;

public class GhidraFindRefs extends GhidraScript {
    @Override
    public void run() throws Exception {
        String[] args = getScriptArgs();
        if (args.length == 0) {
            println("usage: GhidraFindRefs.java 0xADDRESS [0xADDRESS...]");
            return;
        }

        AddressSpace space = currentProgram.getAddressFactory().getDefaultAddressSpace();
        for (String arg : args) {
            Address target = parseAddress(space, arg);
            println("target " + target);
            printReferences(target);
            printBE32Hits(target);
        }
    }

    private Address parseAddress(AddressSpace space, String text) throws Exception {
        String value = text.trim().toLowerCase();
        if (value.startsWith("0x")) {
            value = value.substring(2);
        }
        return space.getAddress(value);
    }

    private byte[] be32(Address addr) {
        long value = addr.getOffset() & 0xffffffffL;
        return new byte[] {
            (byte) ((value >> 24) & 0xff),
            (byte) ((value >> 16) & 0xff),
            (byte) ((value >> 8) & 0xff),
            (byte) (value & 0xff),
        };
    }

    private String functionName(Address addr) {
        Function func = getFunctionContaining(addr);
        if (func == null) {
            return "<none>";
        }
        return func.getName() + " @ " + func.getEntryPoint();
    }

    private void printReferences(Address target) {
        ReferenceManager refs = currentProgram.getReferenceManager();
        ReferenceIterator iter = refs.getReferencesTo(target);
        int count = 0;
        println("refs_to " + target);
        while (iter.hasNext() && count < 200) {
            Reference ref = iter.next();
            Address from = ref.getFromAddress();
            println(
                "  " + from +
                " type=" + ref.getReferenceType() +
                " op=" + ref.getOperandIndex() +
                " func=" + functionName(from)
            );
            count++;
        }
        println("refs_to_count_shown " + count);
    }

    private void printBE32Hits(Address target) throws Exception {
        byte[] pattern = be32(target);
        Memory memory = currentProgram.getMemory();
        Address hit = memory.findBytes(currentProgram.getMinAddress(), pattern, null, true, monitor);
        int count = 0;
        println(String.format(
            "be32_hits %s pattern=%02x%02x%02x%02x",
            target,
            pattern[0] & 0xff,
            pattern[1] & 0xff,
            pattern[2] & 0xff,
            pattern[3] & 0xff
        ));
        while (hit != null && count < 200) {
            println("  " + hit + " func=" + functionName(hit));
            count++;
            hit = memory.findBytes(hit.add(1), pattern, null, true, monitor);
        }
        println("be32_hits_count_shown " + count);
    }
}
