package encoder

import (
	"encoding/hex"

	encoderport "github.com/mandacode-lab/mc-idp/internal/port/encoder"
)

// HexEncoder provides hex encoding/decoding functionality
type HexEncoder struct{}

// NewHexEncoder creates a new hex encoder
func NewHexEncoder() encoderport.Encoder {
	return &HexEncoder{}
}

// EncodeToString encodes the given data to hex string
func (e *HexEncoder) EncodeToString(data []byte) string {
	return hex.EncodeToString(data)
}

// DecodeString decodes the given hex string to bytes
func (e *HexEncoder) DecodeString(s string) ([]byte, error) {
	return hex.DecodeString(s)
}
