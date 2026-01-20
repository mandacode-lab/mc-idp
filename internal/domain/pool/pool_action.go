package pool

import (
	"time"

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

func (p *Pool) AddAttribute(attributeID attr.AttributeID, required bool, mutable bool) {
	poolAttr := NewPoolAttribute(attributeID, required, mutable)
	p.attributes = append(p.attributes, *poolAttr)
	p.updatedAt = time.Now()
}

func (p *Pool) RemoveAttribute(attributeID attr.AttributeID) {
	for i, attr := range p.attributes {
		if attr.AttributeID() == attributeID {
			p.attributes = append(p.attributes[:i], p.attributes[i+1:]...)
			p.updatedAt = time.Now()
			return
		}
	}
}

func (p *Pool) UpdateAttribute(attributeID attr.AttributeID, required *bool, mutable *bool) {
	for i := range p.attributes {
		if p.attributes[i].AttributeID() == attributeID {
			if required != nil {
				p.attributes[i].required = *required
			}
			if mutable != nil {
				p.attributes[i].mutable = *mutable
			}
			p.updatedAt = time.Now()
			return
		}
	}
}

func (p *Pool) GetAttribute(attributeID attr.AttributeID) *PoolAttribute {
	for i := range p.attributes {
		if p.attributes[i].AttributeID() == attributeID {
			return &p.attributes[i]
		}
	}
	return nil
}
