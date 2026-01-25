package mapping

import (
	"context"
	"time"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/poolprovider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type AttributeMapperComponent struct {
}

func NewAttributeMapperComponent() *AttributeMapperComponent {
	return &AttributeMapperComponent{}
}

type MapAttributesInput struct {
	PoolProvider     *poolprovider.PoolProvider
	AttributeDetails map[attr.AttributeID]*attr.Attribute
	ProviderClaims   map[string]any
}

func (c *AttributeMapperComponent) Map(
	ctx context.Context,
	input MapAttributesInput,
) (map[attr.AttributeInternalID]user.UserAttribute, error) {
	attrMap := make(map[attr.AttributeInternalID]user.UserAttribute)
	now := time.Now()

	// Build attribute map using pool provider mappings with type validation
	for _, mapping := range input.PoolProvider.Mappings() {
		providerValue, ok := input.ProviderClaims[string(mapping.ProviderAttrName())]
		if !ok {
			continue
		}

		// Get attribute definition from details
		attributeDef, exists := input.AttributeDetails[mapping.AttributeID()]
		if !exists || attributeDef == nil {
			return nil, merr.New(merr.ErrNotFound, "attribute not found", nil)
		}

		// Validate and convert provider value using domain service
		attrValueStr, err := attributeDef.ValidateAndConvertValue(providerValue)
		if err != nil {
			return nil, merr.New(merr.ErrBadRequest, "invalid attribute value", err)
		}

		// Use internal ID for user attribute
		attrMap[attributeDef.InternalID()] = user.NewUserAttribute(attributeDef.InternalID(), user.AttributeValue(attrValueStr), now, now)
	}

	return attrMap, nil
}
