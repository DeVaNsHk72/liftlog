package workout

import "fmt"

type Set struct {
	Reps   int
	Weight float64
}

type Exercise struct {
	Name string
	Sets []Set
}

type Workout struct {
	ID        int
	Date      string
	Exercises []Exercise
}

type Volumer interface {
	Volume() float64
}

var (
	_ Volumer = Set{}
	_ Volumer = Exercise{}
	_ Volumer = Workout{}
)

func (s Set) Volume() float64 {
	return float64(s.Reps) * s.Weight
}

func (s Set) String() string {
	return fmt.Sprintf("%d x %.1fkg", s.Reps, s.Weight)
}

func (e Exercise) Volume() float64 {
	var total float64
	for _, s := range e.Sets {
		total += s.Volume()
	}
	return total
}

func (w Workout) Volume() float64 {
	var total float64
	for _, e := range w.Exercises {
		total += e.Volume()
	}
	return total
}

func NewSet(reps int, weight float64) (Set, error) {
	if reps <= 0 {
		return Set{}, &ValidationError{Field: "reps", Value: reps, Rule: "must be > 0"}
	}
	if weight < 0 {
		return Set{}, &ValidationError{Field: "weight", Value: weight, Rule: "must be >= 0"}
	}
	return Set{Reps: reps, Weight: weight}, nil
}

func (e *Exercise) AddSet(reps int, weight float64) error {
	s, err := NewSet(reps, weight)
	if err != nil {
		return fmt.Errorf("add set to %s: %w", e.Name, err)
	}
	e.Sets = append(e.Sets, s)
	return nil
}

func Describe(v Volumer) string {
	switch x := v.(type) {
	case Set:
		return fmt.Sprintf("set       %-22v volume %.1f", x, x.Volume())
	case Exercise:
		return fmt.Sprintf("exercise  %-22s volume %.1f", x.Name, x.Volume())
	case Workout:
		return fmt.Sprintf("workout   %-22s volume %.1f", x.Date, x.Volume())
	default:
		return fmt.Sprintf("unknown %T", x)
	}
}
