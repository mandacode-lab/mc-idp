package user

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
)

func (u *User) SetAttribute(attributeID attr.AttributeID, value AttributeValue) {
	now := time.Now()
	attr := NewUserAttribute(attributeID, value, now, now)
	u.attributes[attributeID] = *attr
	u.updatedAt = now
}

func (u *User) RemoveAttribute(attributeID attr.AttributeID) {
	delete(u.attributes, attributeID)
	u.updatedAt = time.Now()
}

func (u *User) GetAttribute(attributeID attr.AttributeID) *UserAttribute {
	if attr, exists := u.attributes[attributeID]; exists {
		return &attr
	}
	return nil
}

func (u *User) GetAttributes() map[attr.AttributeID]UserAttribute {
	return u.attributes
}
