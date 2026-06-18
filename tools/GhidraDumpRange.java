// Dump instructions and containing function names for PS3 EBOOT reverse-engineering.
//
// Run with:
// analyzeHeadless /path/to/project project_name -readOnly -noanalysis \
//   -process EBOOT.elf -scriptPath tools -postScript GhidraDumpRange.java \
//   0x00389180 0x00389220

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.Instruction;
import ghidra.program.model.symbol.Reference;

public class GhidraDumpRange extends GhidraScript {
    @Override
    public void run() throws Exception {
        String[] args = getScriptArgs();
        if (args.length < 2 || (args.length % 2) != 0) {
            println("usage: GhidraDumpRange.java 0xSTART 0xEND [0xSTART 0xEND...]");
            return;
        }

        for (int i = 0; i < args.length; i += 2) {
            dumpRange(parseScriptAddress(args[i]), parseScriptAddress(args[i + 1]));
        }
    }

    private Address parseScriptAddress(String text) throws Exception {
        String value = text.trim().toLowerCase();
        if (value.startsWith("0x")) {
            value = value.substring(2);
        }
        return currentProgram.getAddressFactory().getDefaultAddressSpace().getAddress(value);
    }

    private void dumpRange(Address start, Address end) {
        println("range " + start + ".." + end);
        println("start_func " + functionName(start));
        println("end_func " + functionName(end));

        Instruction instr = currentProgram.getListing().getInstructionAt(start);
        if (instr == null) {
            instr = currentProgram.getListing().getInstructionAfter(start);
        }
        int count = 0;
        while (instr != null && instr.getAddress().compareTo(end) < 0 && count < 1000) {
            Address addr = instr.getAddress();
            println("  " + addr + "  " + pad(instr.getMnemonicString(), 10) + " "
                    + pad(operands(instr), 34) + " func=" + functionName(addr) + refsFrom(addr));
            instr = instr.getNext();
            count++;
        }
        println("instruction_count_shown " + count);
    }

    private String operands(Instruction instr) {
        int count = instr.getNumOperands();
        if (count == 0) {
            return "";
        }
        StringBuilder out = new StringBuilder();
        for (int i = 0; i < count; i++) {
            if (i != 0) {
                out.append(", ");
            }
            out.append(instr.getDefaultOperandRepresentation(i));
        }
        return out.toString();
    }

    private String refsFrom(Address addr) {
        Reference[] refs = getReferencesFrom(addr);
        if (refs == null || refs.length == 0) {
            return "";
        }
        StringBuilder out = new StringBuilder(" refs_from=[");
        int limit = Math.min(refs.length, 8);
        for (int i = 0; i < limit; i++) {
            if (i != 0) {
                out.append(", ");
            }
            out.append(refs[i].getReferenceType()).append(":").append(refs[i].getToAddress());
        }
        if (refs.length > limit) {
            out.append(", ...");
        }
        out.append("]");
        return out.toString();
    }

    private String functionName(Address addr) {
        Function func = getFunctionContaining(addr);
        if (func == null) {
            return "<none>";
        }
        return func.getName() + " @ " + func.getEntryPoint();
    }

    private String pad(String text, int width) {
        if (text.length() >= width) {
            return text;
        }
        StringBuilder out = new StringBuilder(text);
        while (out.length() < width) {
            out.append(' ');
        }
        return out.toString();
    }
}
