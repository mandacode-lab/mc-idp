package group

type GroupID string

func NewGroupID(id string) GroupID {
	return GroupID(id)
}

func (g GroupID) String() string {
	return string(g)
}

type GroupName string

func NewGroupName(name string) GroupName {
	return GroupName(name)
}

func (g GroupName) String() string {
	return string(g)
}
