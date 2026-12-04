package order

import "net/http"

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{
		svc: svc,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /orders", h.list)
	mux.HandleFunc("POST /orders", h.create)
	mux.HandleFunc("GET /orders/{id}", h.get)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request)   {}
func (h *Handler) get(w http.ResponseWriter, r *http.Request)    {}
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {}
