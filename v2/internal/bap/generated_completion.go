package bap

// Native80801796 carries an application result separately from transport200
// and the signed self-family version. Its fields are4-bit biased1 and32-bit
// biased80000000. See the source-pinned0259 completion contract under
// captures/ps3/analysis/20261014-scattered-pack-loot-producer/followup/.
func writeGeneratedCompletionHeader(writer *SchemaBitWriter, token uint16, result uint8, sequence int32) {
	if result > 14 {
		panic("generated completion result exceeds native field")
	}
	writer.WriteUint(uint64(StatusOK), 16)
	writer.WriteUint(uint64(token), 16)
	writer.WriteUint(uint64(result)+1, 4)
	writer.WriteUint(uint64(uint32(sequence)^0x80000000), 32)
}

// Nonzero1 is the preservation policy for an unspecified operation failure.
// The native result field and success0 are source-qualified; the specific D1
// failure enum labels are not recovered. Failure never uses the sequence or
// padding bits to pretend to convey a result. The version is explicitly zero.
func buildGeneratedFailure(token uint16) []byte {
	var writer SchemaBitWriter
	writeGeneratedCompletionHeader(&writer, token, 1, 0)
	return writer.Bytes()
}
