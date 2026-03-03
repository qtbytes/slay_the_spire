package main

type Role struct {
	id   uint8
	name string
}

func (r Role) String() string {
	return r.name
}

func (r *Role) New(id uint8) {
	r.id = id
	switch id {
	case 1:
		r.name = "A"
	case 2:
		r.name = "B"
	case 3:
		r.name = "C"
	default:
		r.name = "D"
	}
}
