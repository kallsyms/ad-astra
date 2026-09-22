package stunwire

import (
	"crypto/aes"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/binary"
)

// KeyCandidate is a research interpretation, not an authenticated session.
type KeyCandidate struct {
	Name      string
	CipherKey []byte
	HMACKey   []byte
	HMACKind  HMACKind
	IVKind    IVKind
}

func (c KeyCandidate) PacketHMAC(input []byte) []byte { return PacketMAC(c.HMACKey, input, c.HMACKind) }

type namedBytes struct {
	name  string
	value []byte
}

func demonwareBDDTLSSharedSecretVariants(secret []byte) []namedBytes {
	padded28 := LeftPadBytes(secret, 28)
	padded32 := LeftPadBytes(secret, 32)
	trimmed := append([]byte(nil), secret...)
	reversed28 := ReverseBytes(padded28)
	return []namedBytes{
		{name: "shared28", value: padded28},
		{name: "shared32", value: padded32},
		{name: "shared-trim", value: trimmed},
		{name: "shared28-rev", value: reversed28},
	}
}

func demonwareDigestVariants(data []byte) []namedBytes {
	sha256Digest := sha256.Sum256(data)
	sha1Digest := sha1.Sum(data)
	md5Digest := md5.Sum(data)
	tigerV1 := TigerDigest(data, false)
	tigerV2 := TigerDigest(data, true)
	murmurBE := Murmur3x64Digest(data, binary.BigEndian, binary.BigEndian)
	murmurLE := Murmur3x64Digest(data, binary.BigEndian, binary.LittleEndian)
	murmurBEBlocksLETailBEOut := Murmur3x64DigestWithTail(data, binary.BigEndian, binary.LittleEndian, binary.BigEndian)
	murmurBEBlocksLETailLEOut := Murmur3x64DigestWithTail(data, binary.BigEndian, binary.LittleEndian, binary.LittleEndian)
	murmurLEBlocksBEOut := Murmur3x64Digest(data, binary.LittleEndian, binary.BigEndian)
	murmurLEBlocksLEOut := Murmur3x64Digest(data, binary.LittleEndian, binary.LittleEndian)
	return []namedBytes{
		{name: "sha256", value: sha256Digest[:]},
		{name: "sha1", value: sha1Digest[:]},
		{name: "md5", value: md5Digest[:]},
		{name: "tiger", value: tigerV1},
		{name: "tiger2", value: tigerV2},
		{name: "murmur-be", value: murmurBE},
		{name: "murmur-be-leout", value: murmurLE},
		{name: "murmur-beblocks-letail-beout", value: murmurBEBlocksLETailBEOut},
		{name: "murmur-beblocks-letail-leout", value: murmurBEBlocksLETailLEOut},
		{name: "murmur-le-beout", value: murmurLEBlocksBEOut},
		{name: "murmur-le", value: murmurLEBlocksLEOut},
	}
}

func keyCandidates(name string, cipherKey, hmacKey []byte) []KeyCandidate {
	cipherCopy := append([]byte(nil), cipherKey...)
	hmacCopy := append([]byte(nil), hmacKey...)
	return []KeyCandidate{
		{Name: name + "/hmac-sha1", CipherKey: cipherCopy, HMACKey: hmacCopy, HMACKind: HMACSHA1},
		{Name: name + "/hmac-sha256", CipherKey: cipherCopy, HMACKey: hmacCopy, HMACKind: HMACSHA256},
		{Name: name + "/hmac-murmur-beblocks-beout", CipherKey: cipherCopy, HMACKey: hmacCopy, HMACKind: HMACMurmurBEBlocksBEOut},
		{Name: name + "/hmac-murmur-beblocks-leout", CipherKey: cipherCopy, HMACKey: hmacCopy, HMACKind: HMACMurmurBEBlocksLEOut},
		{Name: name + "/hmac-murmur-beblocks-letail-beout", CipherKey: cipherCopy, HMACKey: hmacCopy, HMACKind: HMACMurmurBEBlocksLETailBEOut},
		{Name: name + "/hmac-murmur-beblocks-letail-leout", CipherKey: cipherCopy, HMACKey: hmacCopy, HMACKind: HMACMurmurBEBlocksLETailLEOut},
		{Name: name + "/hmac-murmur-leblocks-beout", CipherKey: cipherCopy, HMACKey: hmacCopy, HMACKind: HMACMurmurLEBlocksBEOut},
		{Name: name + "/hmac-murmur-leblocks-leout", CipherKey: cipherCopy, HMACKey: hmacCopy, HMACKind: HMACMurmurLEBlocksLEOut},
	}
}

func demonwareSecuritySharedSuffixHash(securityKey, sharedSecret, suffix []byte, _ string) []byte {
	buf := make([]byte, 0, 16+len(sharedSecret)+len(suffix))
	buf = append(buf, securityKey...)
	buf = append(buf, sharedSecret...)
	buf = append(buf, suffix...)
	return buf
}

func demonwareSharedSecuritySuffixHash(securityKey, sharedSecret, suffix []byte, _ string) []byte {
	buf := make([]byte, 0, len(sharedSecret)+16+len(suffix))
	buf = append(buf, sharedSecret...)
	buf = append(buf, securityKey...)
	buf = append(buf, suffix...)
	return buf
}

func demonwareSecuritySuffixSharedHash(securityKey, sharedSecret, suffix []byte, _ string) []byte {
	buf := make([]byte, 0, 16+len(suffix)+len(sharedSecret))
	buf = append(buf, securityKey...)
	buf = append(buf, suffix...)
	buf = append(buf, sharedSecret...)
	return buf
}

func demonwareSharedSuffixSecurityHash(securityKey, sharedSecret, suffix []byte, _ string) []byte {
	buf := make([]byte, 0, len(sharedSecret)+len(suffix)+16)
	buf = append(buf, sharedSecret...)
	buf = append(buf, suffix...)
	buf = append(buf, securityKey...)
	return buf
}

// ResearchKeyCandidates enumerates the historical KDF search in stable order.
// The caller supplies its observed-hash policy and any preferred candidate.
func ResearchKeyCandidates(securityKey, sharedSecret []byte, observedHash func([]byte, []byte, []byte, string) []byte) []KeyCandidate {
	sharedSecrets := demonwareBDDTLSSharedSecretVariants(sharedSecret)
	base := make([]KeyCandidate, 0, 512)
	fallback := make([]KeyCandidate, 0, 512)
	for _, sharedSecret := range sharedSecrets {
		for _, suffixes := range []struct {
			name   string
			cipher []byte
			hmac   []byte
		}{
			{name: "nul-suffix", cipher: []byte("cypherKeySuffix\x00"), hmac: []byte("SuffixForHMACKey\x00")},
			{name: "raw-suffix", cipher: []byte("cypherKeySuffix"), hmac: []byte("SuffixForHMACKey")},
		} {
			for _, kdf := range []struct {
				name string
				fn   func([]byte, []byte, []byte, string) []byte
			}{
				{name: "observed-overwrite", fn: observedHash},
				{name: "security-shared-suffix", fn: demonwareSecuritySharedSuffixHash},
				{name: "shared-security-suffix", fn: demonwareSharedSecuritySuffixHash},
				{name: "security-suffix-shared", fn: demonwareSecuritySuffixSharedHash},
				{name: "shared-suffix-security", fn: demonwareSharedSuffixSecurityHash},
			} {
				cipherDigests := kdf.fn(securityKey, sharedSecret.value, suffixes.cipher, "cipher")
				hmacDigests := kdf.fn(securityKey, sharedSecret.value, suffixes.hmac, "hmac")
				for _, cipherDigest := range demonwareDigestVariants(cipherDigests) {
					if len(cipherDigest.value) < aes.BlockSize {
						continue
					}
					for _, hmacDigest := range demonwareDigestVariants(hmacDigests) {
						candidates := keyCandidates(
							sharedSecret.name+"/"+suffixes.name+"/"+kdf.name+"/"+cipherDigest.name+"/"+hmacDigest.name,
							cipherDigest.value[:aes.BlockSize],
							hmacDigest.value,
						)
						if cipherDigest.name == hmacDigest.name {
							base = append(base, candidates...)
						} else {
							fallback = append(fallback, candidates...)
						}
					}
				}
			}
		}
	}
	return append(base, fallback...)
}
