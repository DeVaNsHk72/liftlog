package main

import (
	"errors"
	"fmt"
	"maps"
	"slices"
)

// ---------- Types ----------

type Set struct {
	Reps   int
	Weight float64
}

type Exercise struct {
	Name string
	Sets []Set
}

type Workout struct {
	Date      string
	Exercises []Exercise
}

// ---------- Interfaces ----------

// Volumer is anything that can report its training volume.
// Set, Exercise and Workout all satisfy it without saying so:
// having a Volume() float64 method is enough.
type Volumer interface {
	Volume() float64
}

// Compile-time checks: the build fails if a type stops satisfying Volumer.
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

// Describe accepts any Volumer, then uses a type switch to find out
// which concrete type is inside the interface.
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

// ---------- Errors ----------

// ErrNotFound is a sentinel error: one shared value callers compare against
// with errors.Is. database/sql does the same thing with sql.ErrNoRows.
var ErrNotFound = errors.New("not found")

// ValidationError is a custom error type: it carries data (which field,
// what value) that a caller can pull out with errors.As.
type ValidationError struct {
	Field string
	Value any // any = interface{} = a value of any type
	Rule  string
}

// Error() string is the only method the built-in error interface needs.
func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s %s, got %v", e.Field, e.Rule, e.Value)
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

// AddSet has a pointer receiver because it changes the Exercise.
// It wraps NewSet's error with %w: adds context, keeps the original inside.
func (e *Exercise) AddSet(reps int, weight float64) error {
	s, err := NewSet(reps, weight)
	if err != nil {
		return fmt.Errorf("add set to %s: %w", e.Name, err)
	}
	e.Sets = append(e.Sets, s)
	return nil
}

// FindExercise returns the most recent logged session of an exercise.
func FindExercise(history []Workout, name string) (Exercise, error) {
	for i := len(history) - 1; i >= 0; i-- { // newest first
		for _, e := range history[i].Exercises {
			if e.Name == name {
				return e, nil
			}
		}
	}
	return Exercise{}, fmt.Errorf("exercise %q: %w", name, ErrNotFound)
}

// ---------- Stats (from L4) ----------

func BestSets(history []Workout) map[string]Set {
	best := map[string]Set{}
	for _, w := range history {
		for _, e := range w.Exercises {
			for _, s := range e.Sets {
				current, ok := best[e.Name]
				heavier := s.Weight > current.Weight
				sameWeightMoreReps := s.Weight == current.Weight && s.Reps > current.Reps
				if !ok || heavier || sameWeightMoreReps {
					best[e.Name] = s
				}
			}
		}
	}
	return best
}

func sampleHistory() []Workout {
	return []Workout{
		{
			Date: "2026-12-01",
			Exercises: []Exercise{
				{Name: "Bench Press", Sets: []Set{{8, 70}, {8, 72.5}, {6, 75}}},
				{Name: "Squat", Sets: []Set{{5, 100}, {5, 100}, {5, 105}}},
			},
		},
		{
			Date: "2026-12-03",
			Exercises: []Exercise{
				{Name: "Bench Press", Sets: []Set{{8, 72.5}, {8, 75}, {6, 77.5}}},
				{Name: "Deadlift", Sets: []Set{{5, 130}, {5, 135}, {3, 140}}},
			},
		},
		{
			Date: "2026-12-05",
			Exercises: []Exercise{
				{Name: "Bench Press", Sets: []Set{{8, 75}, {6, 80}}},
				{Name: "Squat", Sets: []Set{{5, 105}, {5, 110}}},
				{Name: "Deadlift", Sets: []Set{{5, 135}, {5, 140}}},
			},
		},
	}
}

// handle shows how a caller inspects an error chain.
func handle(err error) {
	var ve *ValidationError
	switch {
	case err == nil:
		fmt.Println("  ok")
	case errors.Is(err, ErrNotFound):
		fmt.Println("  404-style:", err)
	case errors.As(err, &ve):
		fmt.Printf("  400-style: field=%s value=%v  (full: %v)\n", ve.Field, ve.Value, err)
	default:
		fmt.Println("  500-style:", err)
	}
}

func main() {
	history := sampleHistory()

	fmt.Println("Interfaces: one slice, three different types")
	items := []Volumer{
		Set{Reps: 5, Weight: 100},
		history[0].Exercises[0],
		history[2],
	}
	for _, v := range items {
		fmt.Println(" ", Describe(v))
	}

	// Type assertion: pull a concrete type back out of an interface.
	if s, ok := items[0].(Set); ok {
		fmt.Println("  items[0] is a Set with", s.Reps, "reps")
	}

	fmt.Println("\nPersonal bests")
	best := BestSets(history)
	for _, name := range slices.Sorted(maps.Keys(best)) {
		fmt.Printf("  %-12s %v\n", name, best[name])
	}

	fmt.Println("\nErrors: wrap with %w, inspect with errors.Is / errors.As")
	bench := Exercise{Name: "Bench Press"}
	handle(bench.AddSet(8, 80)) // valid
	handle(bench.AddSet(0, 80)) // ValidationError, wrapped
	handle(bench.AddSet(8, -5)) // ValidationError, wrapped
	fmt.Println("  bench now has", len(bench.Sets), "set(s):", bench.Sets)

	_, err := FindExercise(history, "Squat")
	handle(err) // found
	_, err = FindExercise(history, "Overhead Press")
	handle(err)                        // ErrNotFound, wrapped
	handle(errors.New("disk on fire")) // anything else
}
