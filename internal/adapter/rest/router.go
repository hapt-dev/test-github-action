package rest

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func NewRouter(orderHandler *OrderHandler) http.Handler {
	r := chi.NewRouter()

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	r.Post("/orders", orderHandler.Create)

	return r
}
