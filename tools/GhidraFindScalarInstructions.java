// Find instructions that use one or more exact scalar operands.
//
// Run with:
// analyzeHeadless /path/to/project project_name -readOnly -noanalysis \
//   -process EBOOT.elf -scriptPath tools -postScript \
//   GhidraFindScalarInstructions.java --mnemonic-prefix=cmp 0x10 0x11

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.Instruction;
import ghidra.program.model.listing.InstructionIterator;
import ghidra.program.model.scalar.Scalar;

import java.util.HashSet;
import java.util.Set;

public class GhidraFindScalarInstructions extends GhidraScript {
    @Override
    public void run() throws Exception {
        String[] args = getScriptArgs();
        if (args.length == 0) {
            println("usage: GhidraFindScalarInstructions.java VALUE [VALUE...]");
            return;
        }

        Set<Long> targets = new HashSet<>();
        String mnemonicPrefix = null;
        for (String arg : args) {
            if (arg.startsWith("--mnemonic-prefix=")) {
                mnemonicPrefix = arg.substring("--mnemonic-prefix=".length());
            } else {
                targets.add(Long.decode(arg));
            }
        }

        InstructionIterator iter = currentProgram.getListing().getInstructions(true);
        while (iter.hasNext()) {
            Instruction inst = iter.next();
            if (mnemonicPrefix != null && !inst.getMnemonicString().startsWith(mnemonicPrefix)) {
                continue;
            }
            for (int operand = 0; operand < inst.getNumOperands(); operand++) {
                Object[] objects = inst.getOpObjects(operand);
                if (objects == null) {
                    continue;
                }
                for (Object object : objects) {
                    if (!(object instanceof Scalar)) {
                        continue;
                    }
                    Scalar scalar = (Scalar) object;
                    long signed = scalar.getSignedValue();
                    long unsigned = scalar.getUnsignedValue();
                    if (targets.contains(signed) || targets.contains(unsigned)) {
                        println(
                            "match value=" + scalar +
                            " operand=" + operand +
                            " at=" + inst.getAddress() +
                            " instruction=" + inst +
                            " func=" + functionName(inst.getAddress())
                        );
                    }
                }
            }
        }
    }

    private String functionName(Address address) {
        Function function = getFunctionContaining(address);
        if (function == null) {
            return "<none>";
        }
        return function.getName() + " @ " + function.getEntryPoint();
    }
}
