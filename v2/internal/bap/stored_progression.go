package bap

func copySchemaBits(w *SchemaBitWriter, body []byte, start, end int) {
	for bit := start; bit < end; bit++ {
		w.WriteBit(body[bit/8]&(1<<uint(7-bit%8)) != 0)
	}
}
