package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"

	"github.com/devanshk72/liftlog/internal/store"
	"github.com/devanshk72/liftlog/internal/workout"
)

func main() {
	db, err := store.Open("liftlog.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	wk := workout.Workout{
		Date: "2026-12-12",
		Exercises: []workout.Exercise{
			{Name: "Bench", Sets: []workout.Set{{Reps: 8, Weight: 70}, {Reps: 6, Weight: 75}}},
			{Name: "Row", Sets: []workout.Set{{Reps: 10, Weight: 60}}},
		},
	}

	id, err := store.InsertWorkout(db, wk)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("inserted workout id:", id)

	got, err := store.GetWorkout(db, id)
	if err != nil {
		log.Fatal(err)
	}
	out, _ := json.MarshalIndent(got, "", "  ")
	fmt.Println(string(out))

	_, err = store.GetWorkout(db, 999)
	fmt.Println("id 999 not found:", errors.Is(err, workout.ErrNotFound), "|", err)

	bad := workout.Workout{
		Date:      "2026-12-12",
		Exercises: []workout.Exercise{{Name: "Bad", Sets: []workout.Set{{Reps: 0, Weight: 50}}}},
	}
	_, err = store.InsertWorkout(db, bad)
	fmt.Println("reps 0 rejected by CHECK:", err)
}
