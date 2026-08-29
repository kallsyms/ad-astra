// Find nearby PS3 vtable entries whose virtuals return small integer constants.
//
// This is useful for enum-like class families (for example camera modes).  It
// recognizes `li r3, N; blr`, follows raw code references through PS3 OPD
// descriptors, then follows descriptor references into vtable/data entries.
//
// Run with:
// analyzeHeadless /path/to/project project_name -readOnly -noanalysis \
//   -process EBOOT.elf -scriptPath tools -postScript \
//   GhidraFindConstantVtableFamilies.java 0x800

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.Instruction;
import ghidra.program.model.listing.InstructionIterator;
import ghidra.program.model.mem.Memory;
import ghidra.program.model.mem.MemoryAccessException;
import ghidra.program.model.scalar.Scalar;
import ghidra.program.model.symbol.Reference;
import ghidra.program.model.symbol.ReferenceIterator;

import java.util.ArrayList;
import java.util.Comparator;
import java.util.HashSet;
import java.util.List;
import java.util.Set;

public class GhidraFindConstantVtableFamilies extends GhidraScript {
    private static class Hit {
        final Address entry;
        final Address descriptor;
        final Address code;
        final int value;

        Hit(Address entry, Address descriptor, Address code, int value) {
            this.entry = entry;
            this.descriptor = descriptor;
            this.code = code;
            this.value = value;
        }
    }

    @Override
    public void run() throws Exception {
        String[] args = getScriptArgs();
        long maximumGap = args.length == 0 ? 0x100 : Long.decode(args[0]);
        List<Hit> hits = collectHits();
        hits.sort(Comparator.comparingLong(hit -> hit.entry.getOffset()));

        int start = 0;
        for (int index = 1; index <= hits.size(); index++) {
            boolean endOfList = index == hits.size();
            boolean gap = !endOfList &&
                hits.get(index).entry.getOffset() - hits.get(index - 1).entry.getOffset() > maximumGap;
            if (endOfList || gap) {
                printInterestingCluster(hits.subList(start, index));
                start = index;
            }
        }
    }

    private List<Hit> collectHits() {
        List<Hit> hits = new ArrayList<>();
        Set<String> seen = new HashSet<>();
        InstructionIterator instructions = currentProgram.getListing().getInstructions(true);
        while (instructions.hasNext()) {
            Instruction first = instructions.next();
            if (!"li".equals(first.getMnemonicString())) {
                continue;
            }
            Integer value = smallReturnValue(first);
            if (value == null) {
                continue;
            }
            Instruction second = getInstructionAfter(first);
            if (second == null || !"blr".equals(second.getMnemonicString())) {
                continue;
            }

            ReferenceIterator descriptorRefs =
                currentProgram.getReferenceManager().getReferencesTo(first.getAddress());
            while (descriptorRefs.hasNext()) {
                Reference descriptorRef = descriptorRefs.next();
                if (!descriptorRef.getReferenceType().isData()) {
                    continue;
                }
                Address descriptor = descriptorRef.getFromAddress();
                ReferenceIterator entryRefs =
                    currentProgram.getReferenceManager().getReferencesTo(descriptor);
                while (entryRefs.hasNext()) {
                    Reference entryRef = entryRefs.next();
                    if (!entryRef.getReferenceType().isData()) {
                        continue;
                    }
                    Address entry = entryRef.getFromAddress();
                    if (!looksLikeVtableStart(entry)) {
                        continue;
                    }
                    String key = entry + ":" + value;
                    if (seen.add(key)) {
                        hits.add(new Hit(entry, descriptor, first.getAddress(), value));
                    }
                }
            }
        }
        return hits;
    }

    private boolean looksLikeVtableStart(Address entry) {
        try {
            Memory memory = currentProgram.getMemory();
            return memory.getInt(entry.subtractNoWrap(8)) == 0 &&
                   memory.getInt(entry.subtractNoWrap(4)) == 0;
        } catch (Exception exception) {
            return false;
        }
    }

    private Integer smallReturnValue(Instruction instruction) {
        Object[] destination = instruction.getOpObjects(0);
        if (destination == null || destination.length == 0 || !"r3".equals(destination[0].toString())) {
            return null;
        }
        Object[] source = instruction.getOpObjects(1);
        if (source == null) {
            return null;
        }
        for (Object object : source) {
            if (object instanceof Scalar) {
                long value = ((Scalar) object).getSignedValue();
                if (0 <= value && value <= 0x20) {
                    return (int) value;
                }
            }
        }
        return null;
    }

    private void printInterestingCluster(List<Hit> cluster) {
        if (cluster.size() < 3) {
            return;
        }
        Set<Integer> values = new HashSet<>();
        for (Hit hit : cluster) {
            values.add(hit.value);
        }
        if (!(values.contains(0) && values.contains(1) && values.contains(2) && values.contains(3))) {
            return;
        }

        println(
            "cluster " + cluster.get(0).entry + ".." + cluster.get(cluster.size() - 1).entry +
            " values=" + values
        );
        for (Hit hit : cluster) {
            println(
                "  entry=" + hit.entry +
                " value=" + hit.value +
                " descriptor=" + hit.descriptor +
                " code=" + hit.code +
                " func=" + functionName(hit.code)
            );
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
