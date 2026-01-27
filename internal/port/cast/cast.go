package cast

// CastComponent provides type casting/conversion functionality
type Cast interface {
	ToString(any) (string, error)
	ToInt(any) (int64, error)
	ToBool(any) (bool, error)
}
