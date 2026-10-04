package bap

func copySchemaBits(w *SchemaBitWriter, body []byte, start, end int) { w.WriteRange(body, start, end) }
