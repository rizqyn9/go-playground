package shared

type Example interface {
	GetName() string
}

type example struct {
	name string
}

func NewExample(name string) Example {
	return &example{
		name: name,
	}
}

// GetName implements [Example].
func (e *example) GetName() string {
	return e.name
}
