package web

import (
	"encoding/json"
	"net/http"
	"strconv"

	"fun-todo-go/internal/domain"
	"fun-todo-go/internal/ports"
	"fun-todo-go/internal/web/views"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	svc ports.TodoService
}

func NewHandler(s ports.TodoService) *Handler { return &Handler{svc: s} }

func (h *Handler) Routes() http.Handler {
	r := chi.NewRouter()

	// UI
	r.Get("/", h.PageIndex)
	r.Post("/ui/todos", h.CreateUI)
	r.Post("/ui/todos/{id}/status/{status}", h.UpdateStatusUI)
	r.Post("/ui/todos/{id}/delete", h.DeleteUI)

	// API JSON (tetap ada)
	r.Get("/api/todos", h.List)
	r.Post("/api/todos", h.Create)
	r.Patch("/api/todos/{id}/status", h.UpdateStatus)
	r.Delete("/api/todos/{id}", h.Delete)

	return r
}

func (h *Handler) PageIndex(w http.ResponseWriter, r *http.Request) {
	items, _ := h.svc.List(r.Context())
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	views.Index(items).Render(r.Context(), w)
}


func (h *Handler) CreateUI(w http.ResponseWriter, r *http.Request) {
	// form-urlencoded
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), 400); return
	}
	title := r.FormValue("title")
	prio, _ := strconv.Atoi(r.FormValue("priority"))
	_, err := h.svc.Create(r.Context(), domain.Todo{Title: title, Priority: prio})
	if err != nil {
		http.Error(w, err.Error(), 400); return
	}
	h.renderListPartial(w, r)
}

func (h *Handler) UpdateStatusUI(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	st := domain.Status(chi.URLParam(r, "status"))
	if _, err := h.svc.UpdateStatus(r.Context(), uint(id), st); err != nil {
		http.Error(w, err.Error(), 400); return
	}
	h.renderListPartial(w, r)
}

func (h *Handler) DeleteUI(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.Delete(r.Context(), uint(id)); err != nil {
		http.Error(w, err.Error(), 400); return
	}
	h.renderListPartial(w, r)
}

func (h *Handler) renderListPartial(w http.ResponseWriter, r *http.Request) {
	items, _ := h.svc.List(r.Context())
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	views.List(items).Render(r.Context(), w)
}


func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.List(r.Context())
	if err != nil { http.Error(w, err.Error(), 500); return }
	json.NewEncoder(w).Encode(items)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var in domain.Todo
	if r.Header.Get("Content-Type") == "application/json" {
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, err.Error(), 400); return
		}
	} else {
		_ = r.ParseForm()
		in.Title = r.FormValue("title")
		p, _ := strconv.Atoi(r.FormValue("priority"))
		in.Priority = p
	}
	out, err := h.svc.Create(r.Context(), in)
	if err != nil { http.Error(w, err.Error(), 400); return }
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

func (h *Handler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	var p struct{ Status domain.Status `json:"status"` }
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, err.Error(), 400); return
	}
	out, err := h.svc.UpdateStatus(r.Context(), uint(id), p.Status)
	if err != nil { http.Error(w, err.Error(), 400); return }
	json.NewEncoder(w).Encode(out)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.Delete(r.Context(), uint(id)); err != nil {
		http.Error(w, err.Error(), 400); return
	}
	w.WriteHeader(http.StatusNoContent)
}
