// Example server: routing, middleware, path params, JSON validation.
// Run from repo root: go run ./cmd/example
package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/Kystof91/go-minweb"
)

func main() {
	r := web.NewRouter()

	// Базовый стек middleware
	r.Use(web.RequestIDMiddleware)
	r.Use(web.Logger)
	r.Use(web.Recoverer)
	r.Use(web.Timeout(0)) // 0 = без таймаута; в проде: web.Timeout(30*time.Second)

	r.Get("/", http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Write([]byte("welcome, request id: " + web.RequestID(req.Context())))
	}))

	// REST-подобные маршруты с path-параметром
	r.Route("/users", func(r *web.Router) {
		r.GetFunc("/", listUsers)
		r.GetFunc("/:id", getUser)
		r.PostFunc("/", createUser)
	})

	r.NotFound(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte("not found"))
	}))

	log.Println("listen :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}

func listUsers(w http.ResponseWriter, _ *http.Request) {
	json.NewEncoder(w).Encode(map[string]any{"users": []string{}})
}

func getUser(w http.ResponseWriter, r *http.Request) {
	id := web.Param(r, "id")
	json.NewEncoder(w).Encode(map[string]string{"id": id, "name": "User " + id})
}

type CreateUserInput struct {
	Name  string `json:"name" web:"required,maxlen=100"`
	Email string `json:"email" web:"required,maxlen=255"`
}

func createUser(w http.ResponseWriter, r *http.Request) {
	var in CreateUserInput
	if err := web.BindJSON(r, &in); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{"created": in.Name})
}
