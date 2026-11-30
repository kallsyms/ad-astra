package investment

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
)

func gunzipBytes(compressed []byte) ([]byte, error) {
	reader, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return nil, fmt.Errorf("open embedded gzip stream: %w", err)
	}
	defer reader.Close()
	raw, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("read embedded gzip stream: %w", err)
	}
	return raw, nil
}

func mustGunzipBytes(compressed []byte) []byte {
	raw, err := gunzipBytes(compressed)
	if err != nil {
		panic(err)
	}
	return raw
}

func decodeEmbeddedGzipJSON[T any](compressed []byte) T {
	var out T
	raw, err := gunzipBytes(compressed)
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		panic(err)
	}
	return out
}
