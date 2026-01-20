package pool

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
)

func (p *Pool) UpdateName(newName PoolName) {
	p.name = newName
	p.updatedAt = time.Now()
}

func (p *Pool) UpdateDescription(newDescription PoolDescription) {
	p.description = newDescription
	p.updatedAt = time.Now()
}

func (p *Pool) UpdateAudiences(newAudiences []domain.Audience) {
	p.audiences = newAudiences
	p.updatedAt = time.Now()
}

func (p *Pool) UpdateIssuer(newIssuer Issuer) {
	p.issuer = newIssuer
	p.updatedAt = time.Now()
}

func (p *Pool) AddAttribute(attributeID attr.AttributeID, required bool, mutable bool) {
	poolAttr := NewPoolAttribute(attributeID, required, mutable)
	p.attributes[attributeID] = *poolAttr
	p.updatedAt = time.Now()
}

func (p *Pool) RemoveAttribute(attributeID attr.AttributeID) {
	delete(p.attributes, attributeID)
	p.updatedAt = time.Now()
}

func (p *Pool) UpdateAttribute(attributeID attr.AttributeID, required *bool, mutable *bool) {
	if attr, exists := p.attributes[attributeID]; exists {
		if required != nil {
			attr.required = *required
		}
		if mutable != nil {
			attr.mutable = *mutable
		}
		p.attributes[attributeID] = attr
		p.updatedAt = time.Now()
	}
}

func (p *Pool) GetAttribute(attributeID attr.AttributeID) *PoolAttribute {
	if attr, exists := p.attributes[attributeID]; exists {
		return &attr
	}
	return nil
}
