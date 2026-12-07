package main

import (
	"fmt"
	"maps"
	"slices"
)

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
		return Set{}, fmt.Errorf("reps must be > 0, got %d", reps)
	}
	if weight < 0 {
		return Set{}, fmt.Errorf("weight must be >= 0, got %.1f", weight)
	}
	return Set{Reps: reps, Weight: weight}, nil
}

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

func Frequency(history []Workout) map[string]int {
	counts := map[string]int{}
	for _, w := range history {
		for _, e := range w.Exercises {
			counts[e.Name]++
		}
	}
	return counts
}

func main() {
	history := []Workout{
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

	for _, w := range history {
		fmt.Printf("%s  volume %.1f kg\n", w.Date, w.Volume())
	}

	best := BestSets(history)
	fmt.Println("\nPersonal bests")
	for _, name := range slices.Sorted(maps.Keys(best)) {
		fmt.Printf("  %-12s %v\n", name, best[name])
	}

	freq := Frequency(history)
	fmt.Println("\nFrequency")
	for _, name := range slices.Sorted(maps.Keys(freq)) {
		fmt.Printf("  %-12s %d\n", name, freq[name])
	}

	a := []int{1, 2, 3}
	b := a[:2]
	b[0] = 99
	fmt.Println("\nShared backing array:", a)

	if _, err := NewSet(0, 50); err != nil {
		fmt.Println("error:", err)
	}
}
