// Find selected-account send-shape candidates for exact inner message kinds.
//
// Run with:
// analyzeHeadless /path/to/project project_name -readOnly -noanalysis \
//   -process EBOOT.elf -scriptPath tools -postScript GhidraFindSelectedAccountSends.java \
//   0x0c 0x0d 0x16

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.Instruction;
import ghidra.program.model.listing.InstructionIterator;
import ghidra.program.model.scalar.Scalar;

public class GhidraFindSelectedAccountSends extends GhidraScript {
    @Override
    public void run() throws Exception {
        String[] args = getScriptArgs();
        if (args.length == 0) {
            println("usage: GhidraFindSelectedAccountSends.java 0xKIND [0xKIND...]");
            return;
        }

        int[] kinds = new int[args.length];
        for (int i = 0; i < args.length; i++) {
            kinds[i] = Integer.decode(args[i]);
        }

        InstructionIterator iter = currentProgram.getListing().getInstructions(true);
        while (iter.hasNext()) {
            Instruction inst = iter.next();
            if (!"li".equals(inst.getMnemonicString())) {
                continue;
            }
            Integer value = scalarOperand(inst);
            if (value == null) {
                continue;
            }
            for (int kind : kinds) {
                if (value == kind) {
                    printCandidate(kind, inst);
                }
            }
        }
    }

    private Integer scalarOperand(Instruction inst) {
        Object[] objs = inst.getOpObjects(1);
        if (objs == null) {
            return null;
        }
        for (Object obj : objs) {
            if (obj instanceof Scalar) {
                return (int) ((Scalar) obj).getUnsignedValue();
            }
        }
        return null;
    }

    private void printCandidate(int kind, Instruction inst) throws Exception {
        Address addr = inst.getAddress();
        Function func = getFunctionContaining(addr);
        Address start = addr.subtractNoWrap(0x100);
        Address end = addr.addNoWrap(0x180);
        boolean hasTransportLoad = false;
        boolean hasSendSlot = false;
        boolean hasBctrl = false;
        StringBuilder snippet = new StringBuilder();
        InstructionIterator around = currentProgram.getListing().getInstructions(start, true);
        while (around.hasNext()) {
            Instruction cur = around.next();
            if (cur.getAddress().compareTo(end) > 0) {
                break;
            }
            String text = cur.toString();
            if (text.contains("0xdf0(")) {
                hasTransportLoad = true;
            }
            if (text.contains("0x18(")) {
                hasSendSlot = true;
            }
            if ("bctrl".equals(cur.getMnemonicString())) {
                hasBctrl = true;
            }
            snippet.append("    ").append(cur.getAddress()).append("  ").append(text).append("\n");
        }
        if (!(hasTransportLoad && hasSendSlot && hasBctrl)) {
            return;
        }
        println(String.format(
            "selected_account_send_candidate kind=0x%02x at=%s func=%s",
            kind,
            addr,
            func == null ? "<none>" : func.getName() + " @ " + func.getEntryPoint()
        ));
        println(snippet.toString());
    }
}
