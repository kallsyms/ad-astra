// Find PowerPC lis/addi-style address materializations for target addresses.
//
// Run with:
// analyzeHeadless /path/to/project project_name -readOnly -noanalysis \
//   -process EBOOT.elf -scriptPath tools -postScript GhidraFindAddressLoads.java \
//   0x011d196c 0x0121a0fc

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.address.AddressSpace;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.Instruction;
import ghidra.program.model.listing.InstructionIterator;

import java.util.ArrayList;
import java.util.List;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

public class GhidraFindAddressLoads extends GhidraScript {
    private static final Pattern LIS = Pattern.compile("^lis\\s+(r\\d+),0x([0-9a-fA-F]+)$");
    private static final Pattern ADD = Pattern.compile("^(addi|addic|subi|subic|ori)\\s+(r\\d+),(r\\d+),(-?0x[0-9a-fA-F]+|-?\\d+)$");

    @Override
    public void run() throws Exception {
        String[] args = getScriptArgs();
        if (args.length == 0) {
            println("usage: GhidraFindAddressLoads.java 0xADDRESS [0xADDRESS...]");
            return;
        }

        AddressSpace space = currentProgram.getAddressFactory().getDefaultAddressSpace();
        List<Target> targets = new ArrayList<>();
        for (String arg : args) {
            Address address = parseAddress(space, arg);
            targets.add(new Target(address, address.getOffset() & 0xffffffffL));
        }

        InstructionIterator iter = currentProgram.getListing().getInstructions(true);
        while (iter.hasNext()) {
            Instruction inst = iter.next();
            Matcher lis = LIS.matcher(inst.toString());
            if (!lis.matches()) {
                continue;
            }

            String reg = lis.group(1);
            long high = Long.parseLong(lis.group(2), 16) & 0xffffL;
            checkLisOnly(inst, reg, high, targets);
            checkFollowing(inst, reg, high, targets);
        }
    }

    private void checkLisOnly(Instruction inst, String reg, long high, List<Target> targets) {
        long value = (high << 16) & 0xffffffffL;
        for (Target target : targets) {
            if (value == target.value) {
                println("load " + target.address + " " + inst.getAddress() + " " + inst + " func=" + functionName(inst.getAddress()));
            }
        }
    }

    private void checkFollowing(Instruction lisInst, String reg, long high, List<Target> targets) {
        Instruction inst = lisInst;
        for (int i = 0; i < 8; i++) {
            inst = getInstructionAfter(inst);
            if (inst == null) {
                return;
            }

            Matcher add = ADD.matcher(inst.toString());
            if (!add.matches()) {
                continue;
            }
            String op = add.group(1);
            String src = add.group(3);
            // GCC commonly materializes a pointer as `lis rA, high` followed
            // by `addi rB, rA, low`. The destination does not have to be the
            // same register as the lis destination.
            if (!src.equals(reg)) {
                continue;
            }

            long imm = parseNumber(add.group(4));
            long value;
            if (op.equals("subi") || op.equals("subic")) {
                value = ((high << 16) - imm) & 0xffffffffL;
            } else if (op.equals("ori")) {
                value = ((high << 16) | (imm & 0xffffL)) & 0xffffffffL;
            } else {
                value = ((high << 16) + signExtend16(imm)) & 0xffffffffL;
            }

            for (Target target : targets) {
                if (value == target.value) {
                    println(
                        "load " + target.address +
                        " " + lisInst.getAddress() + " " + lisInst +
                        " ; " + inst.getAddress() + " " + inst +
                        " func=" + functionName(lisInst.getAddress())
                    );
                }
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

    private long parseNumber(String text) {
        String value = text.trim().toLowerCase();
        boolean negative = value.startsWith("-");
        if (negative) {
            value = value.substring(1);
        }
        long parsed;
        if (value.startsWith("0x")) {
            parsed = Long.parseLong(value.substring(2), 16);
        } else {
            parsed = Long.parseLong(value);
        }
        return negative ? -parsed : parsed;
    }

    private long signExtend16(long value) {
        value &= 0xffffL;
        if ((value & 0x8000L) != 0) {
            return value - 0x10000L;
        }
        return value;
    }

    private String functionName(Address addr) {
        Function func = getFunctionContaining(addr);
        if (func == null) {
            return "<none>";
        }
        return func.getName() + " @ " + func.getEntryPoint();
    }

    private static class Target {
        final Address address;
        final long value;

        Target(Address address, long value) {
            this.address = address;
            this.value = value;
        }
    }
}
