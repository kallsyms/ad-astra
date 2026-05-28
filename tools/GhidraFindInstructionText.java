// Find instructions whose rendered text contains one or more substrings.
//
// Run with:
// analyzeHeadless /path/to/project project_name -readOnly -noanalysis \
//   -process EBOOT.elf -scriptPath tools -postScript GhidraFindInstructionText.java \
//   "0x234(" "0x238("

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.Instruction;
import ghidra.program.model.listing.InstructionIterator;

public class GhidraFindInstructionText extends GhidraScript {
    @Override
    public void run() throws Exception {
        String[] args = getScriptArgs();
        if (args.length == 0) {
            println("usage: GhidraFindInstructionText.java SUBSTRING [SUBSTRING...]");
            return;
        }

        InstructionIterator iter = currentProgram.getListing().getInstructions(true);
        while (iter.hasNext()) {
            Instruction inst = iter.next();
            String text = inst.toString();
            for (String arg : args) {
                if (text.contains(arg)) {
                    println("match " + quote(arg) + " " + inst.getAddress() + " " + text + " func=" + functionName(inst.getAddress()));
                }
            }
        }
    }

    private String functionName(Address addr) {
        Function func = getFunctionContaining(addr);
        if (func == null) {
            return "<none>";
        }
        return func.getName() + " @ " + func.getEntryPoint();
    }

    private String quote(String text) {
        return "\"" + text.replace("\\", "\\\\").replace("\"", "\\\"") + "\"";
    }
}
