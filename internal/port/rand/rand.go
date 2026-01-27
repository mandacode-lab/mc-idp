package rand

// Generator is a port for generating random identifiers and codes.
type Generator interface {
	// GenerateUUID creates and returns a new UUID v4 as a string.
	// Returns an error if the UUID generation fails.
	GenerateUUID() (string, error)

	// GenerateULID creates and returns a new ULID as a string.
	// ULID is lexicographically sortable and timestamp-based.
	// Returns an error if the ULID generation fails.
	GenerateULID() (string, error)

	// GenerateRandomString creates a random alphanumeric string of the specified length.
	// Useful for session tokens, OAuth codes, verification codes, etc.
	// Returns an error if the string generation fails.
	GenerateRandomString(length int) (string, error)
}
