// Force-disassemble and dump instruction context in a disposable Ghidra project.
//
// Run without -readOnly:
// analyzeHeadless /path/to/project project_name -noanalysis -process EBOOT.elf \
//   -scriptPath tools -postScript GhidraForceDisasmDump.java 0x003121c8 0x180

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.address.AddressSpace;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.Instruction;
import ghidra.program.model.symbol.Reference;

public class GhidraForceDisasmDump extends GhidraScript {
    @Override
    public void run() throws Exception {
        String[] args = getScriptArgs();
        if (args.length == 0) {
            println("usage: GhidraForceDisasmDump.java 0xADDRESS [radius_hex_or_decimal] [0xADDRESS...]");
            return;
        }

        AddressSpace space = currentProgram.getAddressFactory().getDefaultAddressSpace();
        int index = 0;
        while (index < args.length) {
            Address center = parseAddress(space, args[index++]);
            long radius = 0x100;
            if (index < args.length && isRadius(args[index])) {
                radius = Long.decode(args[index++]);
            }

            Address start = center.subtractNoWrap(radius);
            Address end = center.addNoWrap(radius);
            println("force_dump " + start + " " + end + " center=" + center);
            for (Address cursor = start; cursor.compareTo(end) <= 0; cursor = cursor.addNoWrap(4)) {
                if (getInstructionAt(cursor) == null) {
                    try {
                        disassemble(cursor);
                    } catch (Exception ignored) {
                        // Keep walking; some bytes may be data or invalid decode points.
                    }
                }
            }

            Function function = getFunctionContaining(center);
            if (function == null) {
                println("function <none>");
            } else {
                println("function " + function.getName() + " @ " + function.getEntryPoint());
            }

            Instruction instruction = getInstructionAt(start);
            if (instruction == null) {
                instruction = getInstructionAfter(start);
            }
            while (instruction != null && instruction.getAddress().compareTo(end) <= 0) {
                Address address = instruction.getAddress();
                String marker = address.equals(center) ? "=>" : "  ";
                println(marker + " " + address + "  " + instruction);
                for (Reference ref : instruction.getReferencesFrom()) {
                    println("      ref " + ref.getReferenceType() + " -> " + ref.getToAddress());
                }
                instruction = getInstructionAfter(address);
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

    private boolean isRadius(String text) {
        String value = text.trim().toLowerCase();
        if (value.startsWith("0x")) {
            value = value.substring(2);
        }
        if (value.length() == 0 || value.length() > 4) {
            return false;
        }
        for (int i = 0; i < value.length(); i++) {
            char c = value.charAt(i);
            if (!((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f'))) {
                return false;
            }
        }
        return true;
    }
}
