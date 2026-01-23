package attr

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	entattr "github.com/mandacode-com/mandacode-idp/ent/attribute"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
)

// FindByID finds an attribute by ID.
func (r *Repository) FindByID(ctx context.Context, id attr.AttributeID) (*attr.Attribute, error) {
	e, err := r.client.Attribute.Query().
		Where(entattr.ID(id.String())).
		Only(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return toDomain(e), nil
}
