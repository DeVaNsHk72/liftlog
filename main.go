package main

import "fmt"

type Workout struct {
	Exercise string
	Sets     int
	Reps     int
	Weight   float64
}

func main() {
	ex1 := Workout{
		Exercise: "Bench Press",
		Sets:     4,
		Reps:     8,
		Weight:   72.5,
	}
	const kgToLb = 2.20462

	var volume float64 = float64(ex1.Sets) * float64(ex1.Reps) * ex1.Weight
	fmt.Printf("the value in KG is %.1f and value in lb is %.1f \n", volume, volume*kgToLb)

	var a int
	var b float64
	var c string
	var d bool

	fmt.Printf("%v %T | %v %T | %q %T | %v %T\n", a, a, b, b, c, c, d, d)
}
