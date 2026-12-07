package main

import (
	"errors"
	"fmt"
)

type Workout struct {
	Exercise string
	Sets     int
	Reps     int
	Weight   float64
}

func volume(sets int, reps int, weight float64) (float64, error) {
	if sets <= 0 {
		return 0, fmt.Errorf("sets must be > 0, got %d", sets)
	}
	if reps <= 0 {
		return 0, errors.New("invalid reps")
	}
	if weight < 0 {
		return 0, errors.New("invalid weight")
	}
	volume := float64(sets) * float64(reps) * weight
	return volume, nil
}

func repRange(reps int) string {
	switch {
	case reps >= 1 && reps <= 5:
		return "strength"
	case reps >= 6 && reps <= 12:
		return "hypertrophy"
	case reps > 12:
		return "endurance"
	}
	return "invalid"
}

func main() {
	ex1 := Workout{
		Exercise: "Bench Press",
		Sets:     4,
		Reps:     8,
		Weight:   72.5,
	}
	const kgToLb = 2.20462

	for i := 0; i < 4; i++ {
		fmt.Printf("Set %v : %v x %vkg\n", i+1, ex1.Reps, ex1.Weight)
	}

	var weightcheck float64 = 20
	for weightcheck < 72.5 {
		fmt.Printf("%.0f ", weightcheck)
		weightcheck += 20
	}
	fmt.Println()

	vol1, err1 := volume(ex1.Sets, ex1.Reps, ex1.Weight)
	vol2, err2 := volume(-5, ex1.Reps, ex1.Weight)

	if err1 == nil {
		fmt.Println(vol1)
	} else {
		fmt.Println(err1)
	}

	if err2 == nil {
		fmt.Println(vol2)
	} else {
		fmt.Println(err2)
	}

}
