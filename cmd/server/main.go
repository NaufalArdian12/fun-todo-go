package main

import (
	"fmt"
	"net/http"
	"time"

	"fun-todo-go/internal/repo"
	"fun-todo-go/internal/service"
	"fun-todo-go/internal/web"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	mem := repo.NewMemoryTodo()
	svc := service.NewTodoService(mem)
	h := web.NewHandler(svc)

	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, middleware.Logger, middleware.Recoverer, middleware.Timeout(60*time.Second))

	r.Handle("/public/*", http.StripPrefix("/public/", http.FileServer(http.Dir("internal/web/public"))))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })

	r.Get("/_ping", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("pong")) })


	r.Mount("/", h.Routes())

	fmt.Println("listening on :8080")
	http.ListenAndServe(":8080", r)
}
