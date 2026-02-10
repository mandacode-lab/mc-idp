package encoder

// Encoder defines the interface for encoding/decoding operations
type Encoder interface {
	EncodeToString(data []byte) string
	DecodeString(s string) ([]byte, error)
}
