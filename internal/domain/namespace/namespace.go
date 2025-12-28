package namespace

import "time"

type Namespace struct {
	id        NamespaceID
	name      NamespaceName
	createdAt time.Time
	updatedAt time.Time
}

func NewNamespace(
	id NamespaceID,
	name NamespaceName,
	createdAt time.Time,
	updatedAt time.Time,
) *Namespace {
	return &Namespace{
		id:        id,
		name:      name,
		createdAt: createdAt,
		updatedAt: updatedAt,
	}
}

// Getter methods
func (n *Namespace) ID() NamespaceID      { return n.id }
func (n *Namespace) Name() NamespaceName  { return n.name }
func (n *Namespace) CreatedAt() time.Time { return n.createdAt }
func (n *Namespace) UpdatedAt() time.Time { return n.updatedAt }
