package computecache

// Codec marshals cache blobs (typically via encoding/gob).
type Codec interface {
	Marshal(v any) ([]byte, error)
	Unmarshal(data []byte, v any) error
}
