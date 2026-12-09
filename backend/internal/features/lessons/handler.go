package lessons

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
	apimw "github.com/mahmudovbahrom555-lab/study_in/backend/internal/middleware"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/pkg/response"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// RegisterRoutes — под авторизацией.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/groups/{groupID}/lesson-notice", h.notice)
}

type noticeRequest struct {
	Kind string `json:"kind"` // late | absent
}

// POST /groups/{groupID}/lesson-notice — «опаздываю» / «не приду» сегодня.
func (h *Handler) notice(w http.ResponseWriter, r *http.Request) {
	groupID, err := uuid.Parse(chi.URLParam(r, "groupID"))
	if err != nil {
		response.Error(w, domain.ErrValidation)
		return
	}
	var req noticeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, domain.ErrValidation)
		return
	}
	if apimw.RoleFromCtx(r.Context()) != domain.RoleStudent {
		response.Error(w, domain.ErrForbidden)
		return
	}
	if err := h.svc.Notice(r.Context(), groupID, apimw.UserIDFromCtx(r.Context()), req.Kind); err != nil {
		response.Error(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
