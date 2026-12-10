package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"sync"

	"github.com/devanshk72/liftlog/internal/workout"
)

type Server struct {
	mu      sync.Mutex
	history []workout.Workout
	nextID  int
}

func NewServer(h []workout.Workout) *Server {
	return &Server{history: h, nextID: len(h) + 1}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("GET /workouts", s.listWorkouts)
	mux.HandleFunc("POST /workouts", s.createWorkout)
	mux.HandleFunc("GET /workouts/{id}", s.getWorkout)
	mux.HandleFunc("GET /stats/best", s.bestSets)
	return mux
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) listWorkouts(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	writeJSON(w, http.StatusOK, s.history)
}

func (s *Server) getWorkout(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "id must be a number")
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	wk, err := workout.FindWorkout(s.history, id)
	if err != nil {
		if errors.Is(err, workout.ErrNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, wk)
}

func (s *Server) bestSets(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	writeJSON(w, http.StatusOK, workout.BestSets(s.history))
}

func (s *Server) createWorkout(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var in workout.Workout
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	if err := in.Validate(); err != nil {
		var ve *workout.ValidationError
		if errors.As(err, &ve) {
			writeError(w, http.StatusBadRequest, ve.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	in.ID = s.nextID
	s.nextID++
	s.history = append(s.history, in)

	w.Header().Set("Location", fmt.Sprintf("/workouts/%d", in.ID))
	writeJSON(w, http.StatusCreated, in)
}
