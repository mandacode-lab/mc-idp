package encoder

import (
	"encoding/base64"

	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

// Base64Encoder provides base64 encoding functionality
type Base64Encoder struct {
	encoding *base64.Encoding
}

// NewBase64Encoder creates a new base64 encoder with standard encoding
func NewBase64Encoder() out.Encoder {
	return &Base64Encoder{
		encoding: base64.StdEncoding,
	}
}

// NewBase64URLEncoder creates a new base64 encoder with URL-safe encoding
func NewBase64URLEncoder() out.Encoder {
	return &Base64Encoder{
		encoding: base64.URLEncoding,
	}
}

// NewBase64RawEncoder creates a new base64 encoder with raw standard encoding (no padding)
func NewBase64RawEncoder() out.Encoder {
	return &Base64Encoder{
		encoding: base64.RawStdEncoding,
	}
}

// NewBase64RawURLEncoder creates a new base64 encoder with raw URL-safe encoding (no padding)
func NewBase64RawURLEncoder() out.Encoder {
	return &Base64Encoder{
		encoding: base64.RawURLEncoding,
	}
}

// Encode encodes the input data to base64
func (e *Base64Encoder) Encode(data []byte) []byte {
	if data == nil {
		return nil
	}

	encoded := e.encoding.EncodeToString(data)
	return []byte(encoded)
}
