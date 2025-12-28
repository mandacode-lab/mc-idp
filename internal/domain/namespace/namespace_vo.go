package namespace

type NamespaceID string

func NewNamespaceID(id string) NamespaceID {
	return NamespaceID(id)
}

func (n NamespaceID) String() string {
	return string(n)
}

type NamespaceName string

func NewNamespaceName(name string) NamespaceName {
	return NamespaceName(name)
}

func (n NamespaceName) String() string {
	return string(n)
}
