package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"running-tracker/internal/model"
	"running-tracker/internal/repository"

	"github.com/go-chi/chi/v5"
)

func CreateRun(w http.ResponseWriter, r *http.Request) {
	var run model.Run
	err := json.NewDecoder(r.Body).Decode(&run)
	if err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	created := repository.Create(run)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(created)
}

func GetRuns(w http.ResponseWriter, r *http.Request) {
	var runs = repository.GetAll()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(runs)
}

func GetRunByID(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")
	id, _ := strconv.Atoi(idParam)

	run, found := repository.GetByID(id)
	if !found {
		http.Error(w, "run not found", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(run)
}

func UpdateRun(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")
	id, _ := strconv.Atoi(idParam)
	var run model.Run

	err := json.NewDecoder(r.Body).Decode(&run)
	if err != nil {
		http.Error(w, "run invalid", http.StatusBadRequest)
		return
	}

	update, found := repository.Update(id, run)

	if !found {
		http.Error(w, "run not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(update)
}

func DeleteRun(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")
	id, _ := strconv.Atoi(idParam)

	ok := repository.Delete(id)
	if !ok {
		http.Error(w, "run not found", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
