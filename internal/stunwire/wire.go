// Package stunwire contains the wire layouts and cryptographic primitives common
// to the legacy and v2 Destiny STUN listeners. Session policy stays with each listener.
package stunwire

import (
	"bytes"
	"crypto/aes"
	"crypto/elliptic"
	"encoding/binary"
	"fmt"
	"math/big"
	"math/bits"
	"net"

	"github.com/cxmcc/tiger"
)

const (
	demonwareNATDiscoveryResponse = 0x15
	demonwareNATDiscoveryVersion  = 0x02
	demonwareIPDiscoveryPacket    = 0x1e
	demonwareIPDiscoveryVersion   = 0x02
	demonwareSockAddrWireLen      = 6
)

func TigerDigest(data []byte) []byte {
	h := tiger.New()
	_, _ = h.Write(data)
	return h.Sum(nil)
}

func Murmur3x64DigestWithTail(data []byte, blockOrder binary.ByteOrder, tailOrder binary.ByteOrder, outputOrder binary.ByteOrder) []byte {
	h1, h2 := murmur3x64_128(data, 0, blockOrder, tailOrder)
	out := make([]byte, 16)
	outputOrder.PutUint64(out[:8], h1)
	outputOrder.PutUint64(out[8:], h2)
	return out
}

func murmur3x64_128(data []byte, seed uint32, blockOrder binary.ByteOrder, tailOrder binary.ByteOrder) (uint64, uint64) {
	const (
		c1 uint64 = 0x87c37b91114253d5
		c2 uint64 = 0x4cf5ad432745937f
	)

	h1 := uint64(seed)
	h2 := uint64(seed)
	nblocks := len(data) / 16
	for i := 0; i < nblocks; i++ {
		block := data[i*16:]
		k1 := blockOrder.Uint64(block[:8])
		k2 := blockOrder.Uint64(block[8:16])

		k1 *= c1
		k1 = bits.RotateLeft64(k1, 31)
		k1 *= c2
		h1 ^= k1

		h1 = bits.RotateLeft64(h1, 27)
		h1 += h2
		h1 = h1*5 + 0x52dce729

		k2 *= c2
		k2 = bits.RotateLeft64(k2, 33)
		k2 *= c1
		h2 ^= k2

		h2 = bits.RotateLeft64(h2, 31)
		h2 += h1
		h2 = h2*5 + 0x38495ab5
	}

	tail := data[nblocks*16:]
	var k1, k2 uint64
	for i, b := range tail {
		if i < 8 {
			if tailOrder == binary.BigEndian {
				k1 |= uint64(b) << uint(56-(i*8))
			} else {
				k1 |= uint64(b) << uint(i*8)
			}
			continue
		}
		j := i - 8
		if tailOrder == binary.BigEndian {
			k2 |= uint64(b) << uint(56-(j*8))
		} else {
			k2 |= uint64(b) << uint(j*8)
		}
	}
	if len(tail) > 8 {
		k2 *= c2
		k2 = bits.RotateLeft64(k2, 33)
		k2 *= c1
		h2 ^= k2
	}
	if len(tail) > 0 {
		k1 *= c1
		k1 = bits.RotateLeft64(k1, 31)
		k1 *= c2
		h1 ^= k1
	}

	length := uint64(len(data))
	h1 ^= length
	h2 ^= length
	h1 += h2
	h2 += h1
	h1 = murmur3fmix64(h1)
	h2 = murmur3fmix64(h2)
	h1 += h2
	h2 += h1
	return h1, h2
}

func murmur3fmix64(k uint64) uint64 {
	k ^= k >> 33
	k *= 0xff51afd7ed558ccd
	k ^= k >> 33
	k *= 0xc4ceb9fe1a85ec53
	k ^= k >> 33
	return k
}

func HmacMurmur3x64(key, input []byte, blockOrder binary.ByteOrder, tailOrder binary.ByteOrder, outputOrder binary.ByteOrder) []byte {
	if len(key) > 64 {
		key = Murmur3x64DigestWithTail(key, blockOrder, tailOrder, outputOrder)
	}
	ipad := make([]byte, 64)
	opad := make([]byte, 64)
	copy(ipad, key)
	copy(opad, key)
	for i := range ipad {
		ipad[i] ^= 0x36
		opad[i] ^= 0x5c
	}
	innerInput := make([]byte, 0, len(ipad)+len(input))
	innerInput = append(innerInput, ipad...)
	innerInput = append(innerInput, input...)
	inner := Murmur3x64DigestWithTail(innerInput, blockOrder, tailOrder, outputOrder)
	outerInput := make([]byte, 0, len(opad)+len(inner))
	outerInput = append(outerInput, opad...)
	outerInput = append(outerInput, inner...)
	return Murmur3x64DigestWithTail(outerInput, blockOrder, tailOrder, outputOrder)
}

// BDDTLSAuthenticationInput includes the header (including the routing tag),
// plaintext length, and ciphertext; only the eight-byte MAC field is omitted.
// Callers must validate the packet framing before calling it.
func BDDTLSAuthenticationInput(packet []byte) []byte {
	if len(packet) < 16 {
		return nil
	}
	withoutHMAC := make([]byte, 0, len(packet)-8)
	withoutHMAC = append(withoutHMAC, packet[:8]...)
	withoutHMAC = append(withoutHMAC, packet[16:]...)
	return withoutHMAC
}

// bddtlsIV follows native b5a7a0: Tiger(sequenceLE || on-wire tag), first 16 bytes.
func bddtlsIV(tag []byte, sequence uint32) []byte {
	var seed [6]byte
	binary.LittleEndian.PutUint32(seed[:4], sequence)
	copy(seed[4:], tag)
	return TigerDigest(seed[:])[:aes.BlockSize]
}

func EncodeBDDTLSP224PublicKey(x, y *big.Int) []byte {
	encodedX := encodePositiveInteger(x, 28)
	encodedY := encodePositiveInteger(y, 28)
	body := []byte{
		0x03, 0x02, 0x07, 0x00,
		0x02, 0x01, 0x1c,
		0x02, byte(len(encodedX)),
	}
	body = append(body, encodedX...)
	body = append(body, 0x02, byte(len(encodedY)))
	body = append(body, encodedY...)
	out := []byte{0x30, byte(len(body))}
	out = append(out, body...)
	for len(out) < 100 {
		out = append(out, 0)
	}
	return out[:100]
}

func encodePositiveInteger(v *big.Int, width int) []byte {
	b := LeftPadBytes(v.Bytes(), width)
	if len(b) > 0 && b[0]&0x80 != 0 {
		return append([]byte{0}, b...)
	}
	return b
}

func DecodeBDDTLSP224PublicKey(data []byte) (*big.Int, *big.Int, error) {
	// The DER envelope, not trailing zero bytes, determines the key length.
	// A valid coordinate may itself end in zero.
	der := data
	if len(der) < 13 || der[0] != 0x30 || int(der[1])+2 > len(der) {
		return nil, nil, fmt.Errorf("invalid P-224 public key envelope")
	}
	der = der[:int(der[1])+2]
	pos := 2
	expectedPrefix := []byte{0x03, 0x02, 0x07, 0x00, 0x02, 0x01, 0x1c}
	if len(der) < pos+len(expectedPrefix) || !bytes.Equal(der[pos:pos+len(expectedPrefix)], expectedPrefix) {
		return nil, nil, fmt.Errorf("invalid P-224 public key prefix")
	}
	pos += len(expectedPrefix)
	x, next, err := decodeBDDTLSInteger(der, pos)
	if err != nil {
		return nil, nil, fmt.Errorf("decode P-224 x: %w", err)
	}
	y, next, err := decodeBDDTLSInteger(der, next)
	if err != nil {
		return nil, nil, fmt.Errorf("decode P-224 y: %w", err)
	}
	if next != len(der) {
		return nil, nil, fmt.Errorf("trailing P-224 key data: %d bytes", len(der)-next)
	}
	//lint:ignore SA1019 Demonware requires P-224 ECDH, which crypto/ecdh does not support.
	if !elliptic.P224().IsOnCurve(x, y) {
		return nil, nil, fmt.Errorf("P-224 public key is not on curve")
	}
	return x, y, nil
}

func decodeBDDTLSInteger(data []byte, pos int) (*big.Int, int, error) {
	if pos+2 > len(data) || data[pos] != 0x02 {
		return nil, pos, fmt.Errorf("missing INTEGER tag at %d", pos)
	}
	ln := int(data[pos+1])
	pos += 2
	if ln == 0 || pos+ln > len(data) {
		return nil, pos, fmt.Errorf("invalid INTEGER length %d", ln)
	}
	value := data[pos : pos+ln]
	if len(value) > 1 && value[0] == 0 {
		value = value[1:]
	}
	return new(big.Int).SetBytes(value), pos + ln, nil
}

func LeftPadBytes(data []byte, width int) []byte {
	if len(data) >= width {
		return append([]byte(nil), data[len(data)-width:]...)
	}
	out := make([]byte, width)
	copy(out[width-len(data):], data)
	return out
}

func BuildDemonwareNATDiscoveryResponse(mapped, server *net.UDPAddr) []byte {
	response := make([]byte, 0, 3+(demonwareSockAddrWireLen*2))
	response = append(response, demonwareNATDiscoveryResponse, demonwareNATDiscoveryVersion, 0x00)
	response = AppendDemonwareSockAddr(response, mapped)
	response = AppendDemonwareSockAddr(response, server)
	return response
}

func BuildDemonwareIPDiscoveryResponse(mapped *net.UDPAddr) []byte {
	response := make([]byte, 0, 3+demonwareSockAddrWireLen)
	response = append(response, demonwareIPDiscoveryPacket, demonwareIPDiscoveryVersion, 0x00)
	response = AppendDemonwareSockAddr(response, mapped)
	return response
}

func AppendDemonwareSockAddr(dst []byte, addr *net.UDPAddr) []byte {
	ip4 := addr.IP.To4()
	if ip4 == nil {
		ip4 = net.IPv4(127, 0, 0, 1).To4()
	}

	dst = append(dst, ip4...)
	port := addr.Port
	dst = append(dst, byte(port), byte(port>>8))
	return dst
}
