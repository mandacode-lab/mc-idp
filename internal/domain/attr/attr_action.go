package attr

import "time"

func (a *Attribute) UpdateName(newName AttributeName) {
	a.name = newName
	a.updatedAt = time.Now()
}

func (a *Attribute) UpdateDataType(newDataType AttributeDataType) {
	a.dataType = newDataType
	a.updatedAt = time.Now()
}

func (a *Attribute) UpdateSystem(newSystem bool) {
	a.system = newSystem
	a.updatedAt = time.Now()
}
