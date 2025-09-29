package encoder

import (
	"encoding/base64"
	"testing"
)

func TestBase64Encoder_StandardEncoding(t *testing.T) {
	encoder := NewBase64Encoder()
	testData := []byte("Hello, World!")

	encoded := encoder.Encode(testData)
	if encoded == nil {
		t.Fatal("Encoded data should not be nil")
	}

	// Verify it's valid base64
	expected := base64.StdEncoding.EncodeToString(testData)
	if string(encoded) != expected {
		t.Errorf("Expected %s, got %s", expected, string(encoded))
	}

	// Test with empty data
	encoded = encoder.Encode([]byte{})
	if len(encoded) != 0 {
		t.Error("Empty data should produce empty encoded result")
	}

	// Test with nil data
	encoded = encoder.Encode(nil)
	if encoded != nil {
		t.Error("Nil data should produce nil result")
	}
}

func TestBase64Encoder_URLEncoding(t *testing.T) {
	encoder := NewBase64URLEncoder()
	testData := []byte("Hello, World! This is a test with special chars: +/=")

	encoded := encoder.Encode(testData)
	if encoded == nil {
		t.Fatal("Encoded data should not be nil")
	}

	// Verify it's valid URL-safe base64
	expected := base64.URLEncoding.EncodeToString(testData)
	if string(encoded) != expected {
		t.Errorf("Expected %s, got %s", expected, string(encoded))
	}
}

func TestBase64Encoder_RawEncoding(t *testing.T) {
	encoder := NewBase64RawEncoder()
	testData := []byte("Hello")

	encoded := encoder.Encode(testData)
	if encoded == nil {
		t.Fatal("Encoded data should not be nil")
	}

	// Verify it's valid raw base64 (no padding)
	expected := base64.RawStdEncoding.EncodeToString(testData)
	if string(encoded) != expected {
		t.Errorf("Expected %s, got %s", expected, string(encoded))
	}

	// Raw encoding should not contain padding characters
	if string(encoded)[len(encoded)-1] == '=' {
		t.Error("Raw encoding should not contain padding")
	}
}

func TestBase64Encoder_RawURLEncoding(t *testing.T) {
	encoder := NewBase64RawURLEncoder()
	testData := []byte("Hello, World! +/")

	encoded := encoder.Encode(testData)
	if encoded == nil {
		t.Fatal("Encoded data should not be nil")
	}

	// Verify it's valid raw URL-safe base64
	expected := base64.RawURLEncoding.EncodeToString(testData)
	if string(encoded) != expected {
		t.Errorf("Expected %s, got %s", expected, string(encoded))
	}

	// Should not contain + or / (URL-unsafe chars)
	encodedStr := string(encoded)
	for _, char := range encodedStr {
		if char == '+' || char == '/' {
			t.Error("URL encoding should not contain + or / characters")
		}
	}
}
