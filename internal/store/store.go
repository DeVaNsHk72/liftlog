package store

import (
	"database/sql"
	_ "embed"
	"errors"
	"fmt"

	"github.com/devanshk72/liftlog/internal/workout"
	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	err = db.Ping()
	if err != nil {
		db.Close()

		return nil, fmt.Errorf("ping db: %w", err)
	}

	_, err = db.Exec(schema)
	if err != nil {
		db.Close()

		return nil, fmt.Errorf("apply schema: %w", err)
	}

	return db, nil
}

func InsertWorkout(db *sql.DB, wk workout.Workout) (int, error) {
	res, err := db.Exec(`INSERT INTO workouts (date) VALUES (?)`, wk.Date)
	if err != nil {
		return 0, fmt.Errorf("insert workout: %w", err)
	}
	workoutID, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("workout id: %w", err)
	}

	for i, e := range wk.Exercises {
		res, err := db.Exec(
			`INSERT INTO exercises (workout_id, position, name) VALUES (?, ?, ?)`,
			workoutID, i, e.Name,
		)
		if err != nil {
			return 0, fmt.Errorf("insert exercise %d: %w", i, err)
		}
		exerciseID, err := res.LastInsertId()
		if err != nil {
			return 0, fmt.Errorf("exercise %d id: %w", i, err)
		}

		for j, s := range e.Sets {
			_, err = db.Exec(
				`INSERT INTO sets (exercise_id, position, reps, weight_kg) VALUES (?, ?, ?, ?)`,
				exerciseID, j, s.Reps, s.Weight,
			)
			if err != nil {
				return 0, fmt.Errorf("insert set %d of exercise %d: %w", j, i, err)
			}
		}
	}

	return int(workoutID), nil
}

func GetWorkout(db *sql.DB, id int) (workout.Workout, error) {
	var wk workout.Workout

	err := db.QueryRow(`SELECT id, date FROM workouts WHERE id = ?`, id).Scan(&wk.ID, &wk.Date)
	if errors.Is(err, sql.ErrNoRows) {
		return workout.Workout{}, fmt.Errorf("workout %d: %w", id, workout.ErrNotFound)
	}
	if err != nil {
		return workout.Workout{}, fmt.Errorf("get workout %d: %w", id, err)
	}

	rows, err := db.Query(`SELECT id, name FROM exercises WHERE workout_id = ? ORDER BY position`, id)
	if err != nil {
		return workout.Workout{}, fmt.Errorf("get exercises: %w", err)
	}
	var exerciseIDs []int64
	for rows.Next() {
		var exID int64
		var e workout.Exercise
		if err := rows.Scan(&exID, &e.Name); err != nil {
			rows.Close()
			return workout.Workout{}, fmt.Errorf("scan exercise: %w", err)
		}
		exerciseIDs = append(exerciseIDs, exID)
		wk.Exercises = append(wk.Exercises, e)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return workout.Workout{}, fmt.Errorf("read exercises: %w", err)
	}
	rows.Close()

	for i, exID := range exerciseIDs {
		setRows, err := db.Query(`SELECT reps, weight_kg FROM sets WHERE exercise_id = ? ORDER BY position`, exID)
		if err != nil {
			return workout.Workout{}, fmt.Errorf("get sets: %w", err)
		}
		for setRows.Next() {
			var s workout.Set
			if err := setRows.Scan(&s.Reps, &s.Weight); err != nil {
				setRows.Close()
				return workout.Workout{}, fmt.Errorf("scan set: %w", err)
			}
			wk.Exercises[i].Sets = append(wk.Exercises[i].Sets, s)
		}
		if err := setRows.Err(); err != nil {
			setRows.Close()
			return workout.Workout{}, fmt.Errorf("read sets: %w", err)
		}
		setRows.Close()
	}

	return wk, nil
}
