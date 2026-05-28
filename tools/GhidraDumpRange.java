// Dump instructions and containing function names for PS3 EBOOT reverse-engineering.
//
// Example:
// analyzeHeadless .d1/ghidra-headless destiny -readOnly -noanalysis -process EBOOT.elf \
//   -scriptPath tools -postScript GhidraDumpRange.java 0x006a8bf8 0x006a9050

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.Instruction;
import ghidra.program.model.listing.Listing;
import ghidra.program.model.symbol.Reference;

public class GhidraDumpRange extends GhidraScript {
    private Address parseAddr(String text) throws Exception {
        String value = text.trim().toLowerCase();
        if (value.startsWith("0x")) {
            value = value.substring(2);
        }
        return currentProgram.getAddressFactory().getDefaultAddressSpace().getAddress(value);
    }

    private String functionName(Address addr) {
        Function func = currentProgram.getFunctionManager().getFunctionContaining(addr);
        if (func == null) {
            return "<none>";
        }
        return func.getName() + " @ " + func.getEntryPoint();
    }

    private void dumpRange(Address start, Address end) {
        Listing listing = currentProgram.getListing();
        println("range " + start + ".." + end);
        println("start_func " + functionName(start));
        println("end_func " + functionName(end));

        Instruction instr = listing.getInstructionAt(start);
        if (instr == null) {
            instr = listing.getInstructionAfter(start);
        }

        int count = 0;
        while (instr != null && instr.getAddress().compareTo(end) < 0 && count < 1000) {
            Address addr = instr.getAddress();
            StringBuilder refs = new StringBuilder();
            int shownRefs = 0;
            for (Reference ref : currentProgram.getReferenceManager().getReferencesFrom(addr)) {
                if (shownRefs == 0) {
                    refs.append(" refs_from=[");
                } else {
                    refs.append(", ");
                }
                refs.append(ref.getReferenceType()).append(":").append(ref.getToAddress());
                shownRefs++;
                if (shownRefs >= 8) {
                    break;
                }
            }
            if (shownRefs > 0) {
                refs.append("]");
            }
            println("  " + addr + "  " + instr + "  func=" + functionName(addr) + refs);
            instr = instr.getNext();
            count++;
        }
        println("instruction_count_shown " + count);
    }

    @Override
    protected void run() throws Exception {
        String[] args = getScriptArgs();
        if (args.length < 2) {
            println("usage: GhidraDumpRange.java 0xSTART 0xEND [0xSTART 0xEND...]");
            return;
        }
        for (int i = 0; i + 1 < args.length; i += 2) {
            dumpRange(parseAddr(args[i]), parseAddr(args[i + 1]));
        }
    }
}
