package main

import (
	"log"
	"net/http"

	"running-tracker/internal/handler"

	"github.com/go-chi/chi/v5"
)

func main() {
	r := chi.NewRouter()

	// route health
	r.Get("/health", handler.HeathHandler)

	r.Route("/runs", func(r chi.Router) {
		r.Post("/", handler.CreateRun)
		r.Get("/", handler.GetRuns)
		r.Get("/{id}", handler.GetRunByID)
		r.Put("/{id}", handler.UpdateRun)
		r.Delete("/{id}", handler.DeleteRun)
	})

	log.Println("Server running on :8080")
	err := http.ListenAndServe(":8080", r)
	if err != nil {
		log.Fatal(err)
	}
}
