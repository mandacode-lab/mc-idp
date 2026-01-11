package attr

import "time"

type Attribute struct {
	id        AttributeID
	name      AttributeName
	dataType  AttributeDataType
	system    bool
	createdAt time.Time
	updatedAt time.Time
}

func NewAttribute(
	id AttributeID,
	name AttributeName,
	dataType AttributeDataType,
	system bool,
	createdAt time.Time,
	updatedAt time.Time,
) *Attribute {
	return &Attribute{
		id:        id,
		name:      name,
		dataType:  dataType,
		system:    system,
		createdAt: createdAt,
		updatedAt: updatedAt,
	}
}

func (a *Attribute) ID() AttributeID             { return a.id }
func (a *Attribute) Name() AttributeName         { return a.name }
func (a *Attribute) DataType() AttributeDataType { return a.dataType }
func (a *Attribute) System() bool                { return a.system }
func (a *Attribute) CreatedAt() time.Time        { return a.createdAt }
func (a *Attribute) UpdatedAt() time.Time        { return a.updatedAt }
