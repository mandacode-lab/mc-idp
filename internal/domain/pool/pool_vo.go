package pool

type PoolID string

func NewPoolID(id string) PoolID {
	return PoolID(id)
}

func (p PoolID) String() string {
	return string(p)
}

type PoolName string

func NewPoolName(name string) PoolName {
	return PoolName(name)
}

func (p PoolName) String() string {
	return string(p)
}

type PoolDescription string

func NewPoolDescription(description string) PoolDescription {
	return PoolDescription(description)
}

