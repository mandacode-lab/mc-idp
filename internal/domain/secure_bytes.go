package domain

import (
	"errors"
	"sync/atomic"
)

var (
	ErrAlreadyRead = errors.New("secure bytes already read")
)

// SecureBytes provides one-time read access to sensitive byte data.
// After reading, the data is cleared from memory to prevent unauthorized access.
type SecureBytes struct {
	data []byte
	read atomic.Bool
}

// NewSecureBytes creates a new SecureBytes instance.
func NewSecureBytes(data []byte) *SecureBytes {
	copiedData := make([]byte, len(data))
	copy(copiedData, data)

	return &SecureBytes{
		data: copiedData,
	}
}

// Bytes returns the underlying bytes and clears them from memory.
// This method can only be called once. Subsequent calls return an error.
func (s *SecureBytes) Bytes() ([]byte, error) {
	if !s.read.CompareAndSwap(false, true) {
		return nil, ErrAlreadyRead
	}

	data := make([]byte, len(s.data))
	copy(data, s.data)

	// Clear the original data from memory
	for i := range s.data {
		s.data[i] = 0
	}
	s.data = nil

	return data, nil
}

// IsRead returns true if the bytes have already been read.
func (s *SecureBytes) IsRead() bool {
	return s.read.Load()
}

// Len returns the length of the bytes if not yet read, -1 if already read.
func (s *SecureBytes) Len() int {
	if s.read.Load() {
		return -1
	}
	return len(s.data)
}

// Compare securely compares the SecureBytes with another byte slice.
func (s *SecureBytes) Compare(other []byte) (bool, error) {
	// // Ensure other is always cleared, even if lengths don't match or an error occurs
	tmp := make([]byte, len(other))
	copy(tmp, other)
	defer func() {
		for i := range tmp {
			tmp[i] = 0
		}
	}()

	data, err := s.Bytes()
	if err != nil {
		return false, err
	}

	if len(data) != len(tmp) {
		return false, nil
	}

	var result byte
	for i := range data {
		result |= data[i] ^ tmp[i]
	}

	return result == 0, nil
}
