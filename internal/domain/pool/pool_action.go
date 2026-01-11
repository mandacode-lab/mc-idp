package pool

import "time"

func (p *Pool) UpdateName(newName PoolName) {
	p.name = newName
	p.updatedAt = time.Now()
}

func (p *Pool) UpdateDescription(newDescription PoolDescription) {
	p.description = newDescription
	p.updatedAt = time.Now()
}
