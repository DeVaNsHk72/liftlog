package main

import (
	"log"
	"net/http"

	"github.com/devanshk72/liftlog/internal/api"
	"github.com/devanshk72/liftlog/internal/workout"
)

func sampleHistory() []workout.Workout {
	return []workout.Workout{
		{
			ID:   1,
			Date: "2026-12-01",
			Exercises: []workout.Exercise{
				{Name: "Bench Press", Sets: []workout.Set{{Reps: 8, Weight: 70}, {Reps: 8, Weight: 72.5}, {Reps: 6, Weight: 75}}},
				{Name: "Squat", Sets: []workout.Set{{Reps: 5, Weight: 100}, {Reps: 5, Weight: 100}, {Reps: 5, Weight: 105}}},
			},
		},
		{
			ID:   2,
			Date: "2026-12-03",
			Exercises: []workout.Exercise{
				{Name: "Bench Press", Sets: []workout.Set{{Reps: 8, Weight: 72.5}, {Reps: 8, Weight: 75}, {Reps: 6, Weight: 77.5}}},
				{Name: "Deadlift", Sets: []workout.Set{{Reps: 5, Weight: 130}, {Reps: 5, Weight: 135}, {Reps: 3, Weight: 140}}},
			},
		},
		{
			ID:   3,
			Date: "2026-12-05",
			Exercises: []workout.Exercise{
				{Name: "Bench Press", Sets: []workout.Set{{Reps: 8, Weight: 75}, {Reps: 6, Weight: 80}}},
				{Name: "Squat", Sets: []workout.Set{{Reps: 5, Weight: 105}, {Reps: 5, Weight: 110}}},
				{Name: "Deadlift", Sets: []workout.Set{{Reps: 5, Weight: 135}, {Reps: 5, Weight: 140}}},
			},
		},
	}
}

func main() {
	srv := api.NewServer(sampleHistory())
	log.Println("listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", srv.Routes()))
}
