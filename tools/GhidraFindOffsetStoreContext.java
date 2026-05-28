// Print context around stores to a structure offset, ignoring stack-frame stores.
//
// Run with:
// analyzeHeadless /path/to/project project_name -readOnly -noanalysis \
//   -process EBOOT.elf -scriptPath tools -postScript GhidraFindOffsetStoreContext.java 0x74 6

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.Instruction;
import ghidra.program.model.listing.InstructionIterator;

import java.util.ArrayList;
import java.util.List;

public class GhidraFindOffsetStoreContext extends GhidraScript {
    @Override
    public void run() throws Exception {
        String[] args = getScriptArgs();
        long offset = args.length > 0 ? Long.decode(args[0]) : 0x74;
        int context = args.length > 1 ? Integer.parseInt(args[1]) : 6;

        List<Instruction> instructions = new ArrayList<>();
        InstructionIterator iter = currentProgram.getListing().getInstructions(true);
        while (iter.hasNext()) {
            instructions.add(iter.next());
        }

        String offsetText = "0x" + Long.toHexString(offset) + "(";
        for (int i = 0; i < instructions.size(); i++) {
            Instruction inst = instructions.get(i);
            String text = inst.toString();
            if (!isStore(text) || !text.contains(offsetText) || text.contains(offsetText + "r1)")) {
                continue;
            }

            println("");
            println("store " + inst.getAddress() + " " + text + " func=" + functionName(inst.getAddress()));
            int start = Math.max(0, i - context);
            int end = Math.min(instructions.size() - 1, i + 2);
            for (int j = start; j <= end; j++) {
                Instruction ctx = instructions.get(j);
                println((j == i ? "  * " : "    ") + ctx.getAddress() + " " + ctx);
            }
        }
    }

    private boolean isStore(String text) {
        return text.startsWith("stw ")
            || text.startsWith("stwu ")
            || text.startsWith("std ")
            || text.startsWith("sth ")
            || text.startsWith("stb ");
    }

    private String functionName(Address addr) {
        Function func = getFunctionContaining(addr);
        if (func == null) {
            return "<none>";
        }
        return func.getName() + " @ " + func.getEntryPoint();
    }
}
