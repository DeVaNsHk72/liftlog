package api

import (
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strconv"

	"github.com/devanshk72/liftlog/internal/workout"
)

type Server struct {
	history []workout.Workout
}

func NewServer(h []workout.Workout) *Server {
	return &Server{history: h}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("GET /workouts", s.listWorkouts)
	mux.HandleFunc("GET /workouts/{id}", s.getWorkout)
	mux.HandleFunc("GET /stats/best", s.bestSets)
	return mux
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "ok")
}

func (s *Server) listWorkouts(w http.ResponseWriter, r *http.Request) {
	for _, wk := range s.history {
		fmt.Fprintf(w, "%d  %s  %.1f kg\n", wk.ID, wk.Date, wk.Volume())
	}
}

func (s *Server) getWorkout(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "id must be a number", http.StatusBadRequest)
		return
	}

	wk, err := workout.FindWorkout(s.history, id)
	if err != nil {
		if errors.Is(err, workout.ErrNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	fmt.Fprintf(w, "Workout %d on %s  (volume %.1f kg)\n", wk.ID, wk.Date, wk.Volume())
	for _, e := range wk.Exercises {
		fmt.Fprintf(w, "\n%s\n", e.Name)
		for _, set := range e.Sets {
			fmt.Fprintf(w, "  %v\n", set)
		}
	}
}

func (s *Server) bestSets(w http.ResponseWriter, r *http.Request) {
	best := workout.BestSets(s.history)
	for _, name := range slices.Sorted(maps.Keys(best)) {
		fmt.Fprintf(w, "%-12s %v\n", name, best[name])
	}
}
