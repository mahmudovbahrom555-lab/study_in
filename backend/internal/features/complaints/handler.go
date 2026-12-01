package complaints

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"

	apimw "github.com/mahmudovbahrom555-lab/study_in/backend/internal/middleware"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/pkg/response"
)

type Handler struct {
	svc      *Service
	validate *validator.Validate
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc, validate: validator.New()}
}

// RegisterRoutes: POST /complaints — пожаловаться (любая роль).
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/complaints", h.create)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req CreateRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&req); err != nil {
		response.Error(w, errBadTarget)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		response.Error(w, errBadTarget)
		return
	}
	if err := h.svc.Create(r.Context(), apimw.UserIDFromCtx(r.Context()), req); err != nil {
		response.Error(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
