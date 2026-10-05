// Run in the PS3 1.24 Ghidra project with -readOnly -noanalysis.
// This creates missing instruction listings in memory; it never edits bytes.
import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Instruction;

public class ReadCollectibleEvidence extends GhidraScript {
    @Override
    public void run() throws Exception {
        String expected = "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8";
        if (!expected.equals(currentProgram.getExecutableSHA256())) {
            throw new IllegalStateException("Unexpected EBOOT: " + currentProgram.getExecutableSHA256());
        }
        println("sha256=" + expected);
        long[][] ranges = {
            {0x00cb8df0, 0x00cb8fdc}, // Target and discovery flag; hide collected entity.
            {0x00c5be6c, 0x00c5bebc}, // Character source-slot history truth.
            {0x00cb8fe0, 0x00cb90cc}, // Interaction eligibility and incident producer.
            {0x005b0a48, 0x005b0b34}, // Actor, target, object position, map ordinal.
        };
        for (long[] range : ranges) {
            for (long pc = range[0]; pc <= range[1]; pc += 4) {
                Address address = toAddr(pc);
                if (getInstructionAt(address) == null) {
                    disassemble(address);
                }
                Instruction instruction = getInstructionAt(address);
                if (instruction == null) {
                    throw new IllegalStateException("No instruction at " + address);
                }
                println(address + "  " + instruction);
            }
        }
    }
}
