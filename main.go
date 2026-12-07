package main

import "fmt"

type Set struct {
	Reps   int
	Weight float64
}

type Exercise struct {
	Name string
	Sets []Set
}

func (s Set) Volume() float64 {
	return float64(s.Reps) * s.Weight
}

func (e Exercise) Volume() float64 {
	var total float64
	for _, s := range e.Sets {
		total += s.Volume()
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

	return Set{
		Reps:   reps,
		Weight: weight,
	}, nil
}

func bumpCopy(s Set) {
	s.Weight += 5
}

func bump(s *Set) {
	s.Weight += 5
}

func (s Set) String() string {
	return fmt.Sprintf("%d x %.1fkg", s.Reps, s.Weight)
}

func main() {
	ex1 := Exercise{
		Name: "Bench Press",
	}

	set, err := NewSet(8, 72.5)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	ex1.Sets = append(ex1.Sets, set)

	set, err = NewSet(8, 75.0)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	ex1.Sets = append(ex1.Sets, set)

	set, err = NewSet(8, 77.5)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	ex1.Sets = append(ex1.Sets, set)

	fmt.Println(ex1.Name)
	for i, s := range ex1.Sets {
		fmt.Printf("  Set %d: %v\n", i+1, s)
	}
	fmt.Printf("  Total volume: %.1f kg\n\n", ex1.Volume())

	s1 := Set{
		Reps:   6,
		Weight: 17,
	}
	fmt.Println("Copy vs pointer")
	fmt.Printf("  before:         %v\n", s1)
	bumpCopy(s1)
	fmt.Printf("  after bumpCopy: %v  (unchanged)\n", s1)
	bump(&s1)
	fmt.Printf("  after bump:     %v  (changed)\n\n", s1)

	fmt.Println("Validation")

	if _, err := NewSet(-2, 77.5); err != nil {
		fmt.Println("  error:", err)
	}

	if _, err := NewSet(45, -10); err != nil {
		fmt.Println("  error:", err)
	}

}
