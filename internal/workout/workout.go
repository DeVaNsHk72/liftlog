package workout

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type Set struct {
	Reps   int     `json:"reps"`
	Weight float64 `json:"weight_kg"`
}

type Exercise struct {
	Name string `json:"name"`
	Sets []Set  `json:"sets"`
}

type Workout struct {
	ID        int        `json:"id"`
	Date      string     `json:"date"`
	Exercises []Exercise `json:"exercises"`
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

func (s Set) Validate() error {
	if s.Reps <= 0 {
		return &ValidationError{Field: "reps", Value: s.Reps, Rule: "must be > 0"}
	}
	if s.Weight < 0 {
		return &ValidationError{Field: "weight_kg", Value: s.Weight, Rule: "must be >= 0"}
	}
	return nil
}

func NewSet(reps int, weight float64) (Set, error) {
	s := Set{Reps: reps, Weight: weight}
	if err := s.Validate(); err != nil {
		return Set{}, err
	}
	return s, nil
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

func (wk Workout) Validate() error {
	if _, err := time.Parse("2006-01-02", wk.Date); err != nil {
		return &ValidationError{Field: "date", Value: wk.Date, Rule: "must be YYYY-MM-DD"}
	}
	if len(wk.Exercises) == 0 {
		return &ValidationError{Field: "exercises", Value: 0, Rule: "must have at least 1 exercise"}
	}
	for i, e := range wk.Exercises {
		if strings.TrimSpace(e.Name) == "" {
			return &ValidationError{Field: fmt.Sprintf("exercises[%d].name", i), Value: e.Name, Rule: "must not be empty"}
		}
		if len(e.Sets) == 0 {
			return &ValidationError{Field: fmt.Sprintf("exercises[%d].sets", i), Value: 0, Rule: "must have at least 1 set"}
		}
		for j, set := range e.Sets {
			if err := set.Validate(); err != nil {
				var ve *ValidationError
				if errors.As(err, &ve) {
					ve.Field = fmt.Sprintf("exercises[%d].sets[%d].%s", i, j, ve.Field)
					return ve
				}
				return err
			}
		}
	}
	return nil
}
