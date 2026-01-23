package pool

type PoolInternalID string

func (i PoolInternalID) String() string {
	return string(i)
}

type PoolID string

func (p PoolID) String() string {
	return string(p)
}

type PoolName string

func (p PoolName) String() string {
	return string(p)
}

type PoolDescription string

func (p PoolDescription) String() string {
	return string(p)
}

type Issuer string

func (i Issuer) String() string {
	return string(i)
}
