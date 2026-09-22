package signon

import "encoding/base64"

const retailBAPTokenKeyB64 = "sjF12vQLD4ATuK+GebWxKw=="
const retailBAPTokenMACKeyB64 = "VvISeueRYLH3sKk5sN2wQw=="

func decodeRetailB64(s string) []byte {
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return b
}
