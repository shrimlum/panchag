package computecache

import (
	"bytes"
	"encoding/gob"
	"fmt"
)

// MaxGobBytes is the maximum accepted gob payload size on decode.
const MaxGobBytes = 1 << 20 // 1 MiB

// GobCodec encodes values with encoding/gob.
type GobCodec struct{}

func (GobCodec) Marshal(v any) ([]byte, error) {
	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (GobCodec) Unmarshal(data []byte, v any) error {
	if len(data) > MaxGobBytes {
		return fmt.Errorf("computecache: gob payload %d exceeds max %d", len(data), MaxGobBytes)
	}
	return gob.NewDecoder(bytes.NewReader(data)).Decode(v)
}
