// Find aligned 32-bit words with exact values in initialized program memory.
//
// Run with:
// analyzeHeadless /path/to/project project_name -readOnly -noanalysis \
//   -process EBOOT.elf -scriptPath tools -postScript \
//   GhidraFindWordValues.java 0x0131a310 0x0131a750

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.mem.Memory;
import ghidra.program.model.mem.MemoryBlock;

import java.util.HashMap;
import java.util.Map;

public class GhidraFindWordValues extends GhidraScript {
    @Override
    public void run() throws Exception {
        String[] args = getScriptArgs();
        if (args.length == 0) {
            println("usage: GhidraFindWordValues.java VALUE [VALUE...]");
            return;
        }

        Map<Integer, String> targets = new HashMap<>();
        for (String arg : args) {
            targets.put((int) Long.decode(arg).longValue(), arg);
        }

        Memory memory = currentProgram.getMemory();
        for (MemoryBlock block : memory.getBlocks()) {
            if (!block.isInitialized()) {
                continue;
            }
            Address address = block.getStart();
            long aligned = (address.getOffset() + 3) & ~3L;
            address = address.getAddressSpace().getAddress(aligned);
            Address last = block.getEnd().subtractNoWrap(3);
            while (address.compareTo(last) <= 0) {
                int value = memory.getInt(address);
                String target = targets.get(value);
                if (target != null) {
                    println("match value=" + target + " at=" + address);
                }
                address = address.addNoWrap(4);
            }
        }
    }
}
