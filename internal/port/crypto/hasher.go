package crypto

// Hasher provides hash functionality
type Hasher interface {
	// Hash returns the hash of the data
	Hash(data []byte) ([]byte, error)

	// Compare compares the hashed value with the plain value
	Compare(hashed, value []byte) (bool, error)
}
