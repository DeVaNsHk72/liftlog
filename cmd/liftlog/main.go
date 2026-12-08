package main

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/devanshk72/liftlog/internal/workout"
)

func sampleHistory() []workout.Workout {
	return []workout.Workout{
		{
			Date: "2026-12-01",
			Exercises: []workout.Exercise{
				{Name: "Bench Press", Sets: []workout.Set{{Reps: 8, Weight: 70}, {Reps: 8, Weight: 72.5}, {Reps: 6, Weight: 75}}},
				{Name: "Squat", Sets: []workout.Set{{Reps: 5, Weight: 100}, {Reps: 5, Weight: 100}, {Reps: 5, Weight: 105}}},
			},
		},
		{
			Date: "2026-12-03",
			Exercises: []workout.Exercise{
				{Name: "Bench Press", Sets: []workout.Set{{Reps: 8, Weight: 72.5}, {Reps: 8, Weight: 75}, {Reps: 6, Weight: 77.5}}},
				{Name: "Deadlift", Sets: []workout.Set{{Reps: 5, Weight: 130}, {Reps: 5, Weight: 135}, {Reps: 3, Weight: 140}}},
			},
		},
		{
			Date: "2026-12-05",
			Exercises: []workout.Exercise{
				{Name: "Bench Press", Sets: []workout.Set{{Reps: 8, Weight: 75}, {Reps: 6, Weight: 80}}},
				{Name: "Squat", Sets: []workout.Set{{Reps: 5, Weight: 105}, {Reps: 5, Weight: 110}}},
				{Name: "Deadlift", Sets: []workout.Set{{Reps: 5, Weight: 135}, {Reps: 5, Weight: 140}}},
			},
		},
	}
}

func handle(err error) {
	var ve *workout.ValidationError
	switch {
	case err == nil:
		fmt.Println("  ok")
	case errors.Is(err, workout.ErrNotFound):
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
	items := []workout.Volumer{
		workout.Set{Reps: 5, Weight: 100},
		history[0].Exercises[0],
		history[2],
	}
	for _, v := range items {
		fmt.Println(" ", workout.Describe(v))
	}

	if s, ok := items[0].(workout.Set); ok {
		fmt.Println("  items[0] is a Set with", s.Reps, "reps")
	}

	fmt.Println("\nPersonal bests")
	best := workout.BestSets(history)
	for _, name := range slices.Sorted(maps.Keys(best)) {
		fmt.Printf("  %-12s %v\n", name, best[name])
	}

	fmt.Println("\nErrors: wrap with %w, inspect with errors.Is / errors.As")
	bench := workout.Exercise{Name: "Bench Press"}
	handle(bench.AddSet(8, 80))
	handle(bench.AddSet(0, 80))
	handle(bench.AddSet(8, -5))
	fmt.Println("  bench now has", len(bench.Sets), "set(s):", bench.Sets)

	_, err := workout.FindExercise(history, "Squat")
	handle(err)
	_, err = workout.FindExercise(history, "Overhead Press")
	handle(err)
	handle(errors.New("disk on fire"))
}
