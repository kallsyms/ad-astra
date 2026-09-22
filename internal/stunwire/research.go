package stunwire

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strings"
)

// IVVariants enumerates historical candidate interpretations for diagnostics.
// Live session policy decides whether any candidate is acceptable.
type IVVariant struct {
	Kind IVKind
	IV   []byte
}

func IVVariants(block cipher.Block, tag []byte, seq uint32) []IVVariant {
	return []IVVariant{
		{Kind: IVMurmurBEBlocksLETailBEOutSeqLETagLE, IV: DemonwareBDDTLSIV(block, tag, seq, IVMurmurBEBlocksLETailBEOutSeqLETagLE)},
		{Kind: IVMurmurBEBlocksLETailLEOutSeqLETagLE, IV: DemonwareBDDTLSIV(block, tag, seq, IVMurmurBEBlocksLETailLEOutSeqLETagLE)},
		{Kind: IVMurmurBEBlocksBEOutSeqLETagLE, IV: DemonwareBDDTLSIV(block, tag, seq, IVMurmurBEBlocksBEOutSeqLETagLE)},
		{Kind: IVMurmurBEBlocksLEOutSeqLETagLE, IV: DemonwareBDDTLSIV(block, tag, seq, IVMurmurBEBlocksLEOutSeqLETagLE)},
		{Kind: IVMurmurLEBlocksBEOutSeqLETagLE, IV: DemonwareBDDTLSIV(block, tag, seq, IVMurmurLEBlocksBEOutSeqLETagLE)},
		{Kind: IVMurmurLEBlocksLEOutSeqLETagLE, IV: DemonwareBDDTLSIV(block, tag, seq, IVMurmurLEBlocksLEOutSeqLETagLE)},
		{Kind: IVMurmurBEBlocksLETailBEOutSeqLETagBE, IV: DemonwareBDDTLSIV(block, tag, seq, IVMurmurBEBlocksLETailBEOutSeqLETagBE)},
		{Kind: IVMurmurBEBlocksLETailLEOutSeqLETagBE, IV: DemonwareBDDTLSIV(block, tag, seq, IVMurmurBEBlocksLETailLEOutSeqLETagBE)},
		{Kind: IVTigerSeqLETagLE, IV: DemonwareBDDTLSIV(block, tag, seq, IVTigerSeqLETagLE)},
		{Kind: IVTiger2SeqLETagLE, IV: DemonwareBDDTLSIV(block, tag, seq, IVTiger2SeqLETagLE)},
		{Kind: IVTigerLaneBESeqLETagLE, IV: DemonwareBDDTLSIV(block, tag, seq, IVTigerLaneBESeqLETagLE)},
		{Kind: IVTiger2LaneBESeqLETagLE, IV: DemonwareBDDTLSIV(block, tag, seq, IVTiger2LaneBESeqLETagLE)},
		{Kind: IVSHA1SeqLETagLE, IV: DemonwareBDDTLSIV(block, tag, seq, IVSHA1SeqLETagLE)},
		{Kind: IVSHA256SeqLETagLE, IV: DemonwareBDDTLSIV(block, tag, seq, IVSHA256SeqLETagLE)},
		{Kind: IVMD5SeqLETagLE, IV: DemonwareBDDTLSIV(block, tag, seq, IVMD5SeqLETagLE)},
		{Kind: IVTigerSeqLETagBE, IV: DemonwareBDDTLSIV(block, tag, seq, IVTigerSeqLETagBE)},
		{Kind: IVTiger2SeqLETagBE, IV: DemonwareBDDTLSIV(block, tag, seq, IVTiger2SeqLETagBE)},
		{Kind: IVTigerLaneBESeqLETagBE, IV: DemonwareBDDTLSIV(block, tag, seq, IVTigerLaneBESeqLETagBE)},
		{Kind: IVTiger2LaneBESeqLETagBE, IV: DemonwareBDDTLSIV(block, tag, seq, IVTiger2LaneBESeqLETagBE)},
		{Kind: IVSHA1SeqLETagBE, IV: DemonwareBDDTLSIV(block, tag, seq, IVSHA1SeqLETagBE)},
		{Kind: IVSHA256SeqLETagBE, IV: DemonwareBDDTLSIV(block, tag, seq, IVSHA256SeqLETagBE)},
		{Kind: IVMD5SeqLETagBE, IV: DemonwareBDDTLSIV(block, tag, seq, IVMD5SeqLETagBE)},
		{Kind: IVSeqLETagLE, IV: DemonwareBDDTLSIV(block, tag, seq, IVSeqLETagLE)},
		{Kind: IVSeqLEMinus1TagLE, IV: DemonwareBDDTLSIV(block, tag, seq, IVSeqLEMinus1TagLE)},
		{Kind: IVSeqLEPlus1TagLE, IV: DemonwareBDDTLSIV(block, tag, seq, IVSeqLEPlus1TagLE)},
		{Kind: IVSeqBETagBE, IV: DemonwareBDDTLSIV(block, tag, seq, IVSeqBETagBE)},
		{Kind: IVSeqBETagLE, IV: DemonwareBDDTLSIV(block, tag, seq, IVSeqBETagLE)},
		{Kind: IVSeqLETagBE, IV: DemonwareBDDTLSIV(block, tag, seq, IVSeqLETagBE)},
		{Kind: IVRawSeqLETagLE, IV: DemonwareBDDTLSIV(block, tag, seq, IVRawSeqLETagLE)},
		{Kind: IVLegacyFNV, IV: DemonwareBDDTLSIV(block, tag, seq, IVLegacyFNV)},
	}
}

func DemonwareBDDTLSPacketScore(packet []byte) int {
	return DemonwareBDDTLSCompactPacketScore(packet) + DemonwareBDDTLSLegacyChunkScore(packet)
}

func DemonwareBDDTLSCompactPacketScore(packet []byte) int {
	if len(packet) < 6 {
		return 0
	}

	score := 0
	// Retail bdConnection payloads seen after the Tower launch are not the
	// simple 0x0001 ACK chunks we initially guessed; valid client payloads
	// repeatedly start with compact 0xc* control bytes such as c4/c8/c9/cc.
	if packet[0]&0xf0 == 0xc0 {
		score += 100
		switch packet[0] {
		case 0xc4, 0xc8, 0xc9, 0xcc:
			score += 50
		}
		if len(packet) >= 3 {
			beLen := int(binary.BigEndian.Uint16(packet[1:3]))
			if beLen > 0 && beLen <= len(packet) {
				score += 20
			}
			if beLen+4 == len(packet) {
				score += 30
			}
		}
	}
	return score
}

func DemonwareBDDTLSLegacyChunkScore(packet []byte) int {
	if len(packet) < 6 {
		return 0
	}

	score := 0
	encryptedLen := int(binary.LittleEndian.Uint16(packet[:2]))
	if encryptedLen <= len(packet) {
		score += 20
		if len(packet) == 6 {
			score += 20
		}
		if len(packet) > 6 && packet[6] < 0x0f {
			score += 20
		}
	}
	return score
}

func IVDiagnostic(kind IVKind, plaintext []byte) string {
	headLen := min(len(plaintext), aes.BlockSize)
	encryptedLen := -1
	chunkType := -1
	if len(plaintext) >= 2 {
		encryptedLen = int(binary.LittleEndian.Uint16(plaintext[:2]))
	}
	if len(plaintext) > 6 {
		chunkType = int(plaintext[6])
	}
	return fmt.Sprintf("%s:head=%s encrypted_len=%d chunk=%d score=%d",
		kind.String(),
		hex.EncodeToString(plaintext[:headLen]),
		encryptedLen,
		chunkType,
		DemonwareBDDTLSPacketScore(plaintext),
	)
}

func (k IVKind) String() string {
	switch k {
	case IVMurmurBEBlocksBEOutSeqLETagLE:
		return "murmur-beblocks-beout-seq-le/tag-le"
	case IVMurmurBEBlocksLEOutSeqLETagLE:
		return "murmur-beblocks-leout-seq-le/tag-le"
	case IVMurmurBEBlocksLETailBEOutSeqLETagLE:
		return "murmur-beblocks-letail-beout-seq-le/tag-le"
	case IVMurmurBEBlocksLETailLEOutSeqLETagLE:
		return "murmur-beblocks-letail-leout-seq-le/tag-le"
	case IVMurmurLEBlocksBEOutSeqLETagLE:
		return "murmur-leblocks-beout-seq-le/tag-le"
	case IVMurmurLEBlocksLEOutSeqLETagLE:
		return "murmur-leblocks-leout-seq-le/tag-le"
	case IVMurmurBEBlocksLETailBEOutSeqLETagBE:
		return "murmur-beblocks-letail-beout-seq-le/tag-be"
	case IVMurmurBEBlocksLETailLEOutSeqLETagBE:
		return "murmur-beblocks-letail-leout-seq-le/tag-be"
	case IVTigerSeqLETagLE:
		return "tiger-seq-le/tag-le"
	case IVTiger2SeqLETagLE:
		return "tiger2-seq-le/tag-le"
	case IVTigerLaneBESeqLETagLE:
		return "tiger-lanebe-seq-le/tag-le"
	case IVTiger2LaneBESeqLETagLE:
		return "tiger2-lanebe-seq-le/tag-le"
	case IVSHA1SeqLETagLE:
		return "sha1-seq-le/tag-le"
	case IVSHA256SeqLETagLE:
		return "sha256-seq-le/tag-le"
	case IVMD5SeqLETagLE:
		return "md5-seq-le/tag-le"
	case IVTigerSeqLETagBE:
		return "tiger-seq-le/tag-be"
	case IVTiger2SeqLETagBE:
		return "tiger2-seq-le/tag-be"
	case IVTigerLaneBESeqLETagBE:
		return "tiger-lanebe-seq-le/tag-be"
	case IVTiger2LaneBESeqLETagBE:
		return "tiger2-lanebe-seq-le/tag-be"
	case IVSHA1SeqLETagBE:
		return "sha1-seq-le/tag-be"
	case IVSHA256SeqLETagBE:
		return "sha256-seq-le/tag-be"
	case IVMD5SeqLETagBE:
		return "md5-seq-le/tag-be"
	case IVSeqBETagBE:
		return "seq-be/tag-be"
	case IVSeqBETagLE:
		return "seq-be/tag-le"
	case IVSeqLETagBE:
		return "seq-le/tag-be"
	case IVSeqLETagLE:
		return "seq-le/tag-le"
	case IVSeqLEMinus1TagLE:
		return "seq-le-minus1/tag-le"
	case IVSeqLEPlus1TagLE:
		return "seq-le-plus1/tag-le"
	case IVRawSeqLETagLE:
		return "raw-seq-le/tag-le"
	default:
		return "legacy-fnv"
	}
}

// CandidatePacketScore retains the historic diagnostic preference for compact
// control packets under the observed Tiger IV or matching candidate name.
func CandidatePacketScore(name string, ivKind IVKind, packet []byte) int {
	compactScore := DemonwareBDDTLSCompactPacketScore(packet)
	legacyScore := DemonwareBDDTLSLegacyChunkScore(packet)
	if compactScore > 0 && (ivKind == IVTigerSeqLETagBE || strings.Contains(name, "/tiger/tiger/")) {
		return compactScore + legacyScore
	}
	return legacyScore
}
