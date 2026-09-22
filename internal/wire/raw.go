package wire

func ReadVarintAt(data []byte, offset int) (uint64, int, bool) {
	if offset < 0 || offset > len(data) {
		return 0, offset, false
	}
	value, n, err := readVarint(data[offset:])
	if err != nil {
		return 0, offset, false
	}
	return value, offset + n, true
}

func RawVarintFieldBounds(data []byte, offset int, tag byte) (int, int, bool) {
	if offset < 0 || offset > len(data) || tag&7 != TypeVarint {
		return 0, 0, false
	}
	for offset < len(data) {
		field, start, n, err := readField(data[offset:])
		if err != nil {
			return 0, 0, false
		}
		if field.Type == TypeVarint && field.Number == int(tag>>3) {
			return offset + start, offset + n, true
		}
		offset += n
	}
	return 0, 0, false
}

func RawVarintField(data []byte, offset int, tag byte) ([]byte, bool) {
	start, end, ok := RawVarintFieldBounds(data, offset, tag)
	if !ok {
		return nil, false
	}
	return append([]byte(nil), data[start:end]...), true
}

func ReplaceRawVarintField(data []byte, offset int, tag byte, raw []byte) ([]byte, bool) {
	start, end, ok := RawVarintFieldBounds(data, offset, tag)
	if !ok {
		return nil, false
	}
	out := make([]byte, 0, len(data)-(end-start)+len(raw))
	out = append(out, data[:start]...)
	out = append(out, raw...)
	return append(out, data[end:]...), true
}
