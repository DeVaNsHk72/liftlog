package workout

import "fmt"

func FindExercise(history []Workout, name string) (Exercise, error) {
	for i := len(history) - 1; i >= 0; i-- {
		for _, e := range history[i].Exercises {
			if e.Name == name {
				return e, nil
			}
		}
	}
	return Exercise{}, fmt.Errorf("exercise %q: %w", name, ErrNotFound)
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

func FindWorkout(history []Workout, id int) (Workout, error) {
	for i := len(history) - 1; i >= 0; i-- {
		if history[i].ID == id {
			return history[i], nil
		}
	}

	return Workout{}, fmt.Errorf("workout %d: %w", id, ErrNotFound)
}
