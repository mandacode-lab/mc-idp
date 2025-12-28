package group

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/namespace"
)

func (g *Group) UpdateName(newName GroupName) {
	g.name = newName
	g.updatedAt = time.Now()
}

func (g *Group) UpdatePolicies(newPolicies []string) {
	g.policies = newPolicies
	g.updatedAt = time.Now()
}

func (g *Group) UpdateNamespace(newNamespaceID namespace.NamespaceID) {
	g.namespace = newNamespaceID
	g.updatedAt = time.Now()
}
