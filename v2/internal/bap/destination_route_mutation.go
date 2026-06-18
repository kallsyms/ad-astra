package bap

import "fmt"

const (
	b5dfAccountRouteBlockPresenceBit  = 0x8a
	b5dfAccountField6StartBit         = 0x8b
	b5dfSelectedRouteBlockPresenceBit = 0x45
	b5dfSelectedField6StartBit        = 0x46
)

func applyB5DFAccountRouteBlockMutation(body []byte) ([]byte, error) {
	if len(body)*8 < b5dfAccountField6StartBit {
		return nil, fmt.Errorf("account body too short for field-5 splice: bit len %d", len(body)*8)
	}

	var bits SchemaBitWriter
	if err := writeMSBBitRange(&bits, body, 0, b5dfAccountRouteBlockPresenceBit); err != nil {
		return nil, err
	}
	bits.WriteBit(true)
	writeDestinationRouteProgressionStage20(&bits)
	if err := writeMSBBitRange(&bits, body, b5dfAccountField6StartBit, len(body)*8); err != nil {
		return nil, err
	}
	return bits.Bytes(), nil
}

func applyB5DFAccountRouteCounterMutation(body []byte, counter uint32) ([]byte, error) {
	if len(body)*8 < b5dfAccountField6StartBit {
		return nil, fmt.Errorf("account body too short for field-5 splice: bit len %d", len(body)*8)
	}

	var bits SchemaBitWriter
	if err := writeMSBBitRange(&bits, body, 0, b5dfAccountRouteBlockPresenceBit); err != nil {
		return nil, err
	}
	bits.WriteBit(true)
	writeDestinationRouteCounter(&bits, counter)
	if err := writeMSBBitRange(&bits, body, b5dfAccountField6StartBit, len(body)*8); err != nil {
		return nil, err
	}
	return bits.Bytes(), nil
}

func applyB5DFSelectedRouteBlockMutation(body []byte) ([]byte, error) {
	return applyB5DFSelectedField5Mutation(body, writeDestinationRouteProgressionStage20)
}

func applyB5DFSelectedRouteCounterMutation(body []byte, counter uint32) ([]byte, error) {
	return applyB5DFSelectedField5Mutation(body, func(bits *SchemaBitWriter) {
		writeDestinationRouteCounter(bits, counter)
	})
}

func applyB5DFSelectedField5Mutation(body []byte, writeField5 func(*SchemaBitWriter)) ([]byte, error) {
	if len(body)*8 < b5dfSelectedField6StartBit {
		return nil, fmt.Errorf("selected account body too short for field-5 splice: bit len %d", len(body)*8)
	}

	var bits SchemaBitWriter
	if err := writeMSBBitRange(&bits, body, 0, b5dfSelectedRouteBlockPresenceBit); err != nil {
		return nil, err
	}
	bits.WriteBit(true)
	writeField5(&bits)
	if err := writeMSBBitRange(&bits, body, b5dfSelectedField6StartBit, len(body)*8); err != nil {
		return nil, err
	}
	return bits.Bytes(), nil
}

func destinationRouteProgressionStage20BitLen() int {
	var bits SchemaBitWriter
	writeDestinationRouteProgressionStage20(&bits)
	return bits.BitLen()
}

func destinationRouteCounterBitLen() int {
	var bits SchemaBitWriter
	writeDestinationRouteCounter(&bits, 0)
	return bits.BitLen()
}
