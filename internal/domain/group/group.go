package group

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/namespace"
)

type Group struct {
	id        GroupID
	name      GroupName
	policies  []string
	createdAt time.Time
	updatedAt time.Time

	// Edges
	namespace namespace.NamespaceID
}

func NewGroup(
	id GroupID,
	name GroupName,
	policies []string,
	createdAt time.Time,
	updatedAt time.Time,
	namespace namespace.NamespaceID,
) *Group {
	return &Group{
		id:        id,
		name:      name,
		policies:  policies,
		createdAt: createdAt,
		updatedAt: updatedAt,
		namespace: namespace,
	}
}

// Getter methods
func (g *Group) ID() GroupID                      { return g.id }
func (g *Group) Name() GroupName                  { return g.name }
func (g *Group) Policies() []string               { return g.policies }
func (g *Group) CreatedAt() time.Time             { return g.createdAt }
func (g *Group) UpdatedAt() time.Time             { return g.updatedAt }
func (g *Group) Namespace() namespace.NamespaceID { return g.namespace }
