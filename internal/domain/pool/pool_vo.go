package pool

type PoolID string

func (p PoolID) String() string {
	return string(p)
}

type PoolName string

func (p PoolName) String() string {
	return string(p)
}

type PoolDescription string

type Issuer string

func (i Issuer) String() string {
	return string(i)
}
