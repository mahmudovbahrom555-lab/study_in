package live

import (
	"context"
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

// RegisterRoutes — внутри группы маршрутов с входом. События игры приходят
// по /ws (realtime); команды — сюда.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/groups/{groupID}/quizzes/{quizID}/live", h.create)
	r.Get("/groups/{groupID}/live", h.active)
	r.Route("/live/{sessionID}", func(r chi.Router) {
		r.Get("/", h.state)
		r.Post("/join", h.join)
		r.Post("/next", h.command((*Service).Next))
		r.Post("/reveal", h.command((*Service).Reveal))
		r.Post("/end", h.command((*Service).End))
		r.Post("/save", h.command((*Service).Save))
		r.Post("/answer", h.answer)
	})
}

type createRequest struct {
	Seconds     int  `json:"seconds"`
	ShowRanking bool `json:"show_ranking"`
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	groupID, err1 := uuid.Parse(chi.URLParam(r, "groupID"))
	quizID, err2 := uuid.Parse(chi.URLParam(r, "quizID"))
	var req createRequest
	if err1 != nil || err2 != nil || json.NewDecoder(r.Body).Decode(&req) != nil {
		response.Error(w, domain.ErrValidation)
		return
	}
	s, err := h.svc.Create(r.Context(), apimw.UserIDFromCtx(r.Context()), groupID, quizID, req.Seconds, req.ShowRanking)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Created(w, s)
}

// active — идущая игра группы; нет — 204.
func (h *Handler) active(w http.ResponseWriter, r *http.Request) {
	groupID, err := uuid.Parse(chi.URLParam(r, "groupID"))
	if err != nil {
		response.Error(w, domain.ErrValidation)
		return
	}
	s, err := h.svc.Active(r.Context(), groupID, apimw.UserIDFromCtx(r.Context()))
	if err != nil {
		response.Error(w, err)
		return
	}
	if s == nil {
		response.NoContent(w)
		return
	}
	response.OK(w, s)
}

func sessionID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "sessionID"))
	if err != nil {
		response.Error(w, domain.ErrValidation)
		return uuid.Nil, false
	}
	return id, true
}

func (h *Handler) state(w http.ResponseWriter, r *http.Request) {
	id, ok := sessionID(w, r)
	if !ok {
		return
	}
	sn, err := h.svc.State(r.Context(), id, apimw.UserIDFromCtx(r.Context()))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, sn)
}

func (h *Handler) join(w http.ResponseWriter, r *http.Request) {
	id, ok := sessionID(w, r)
	if !ok {
		return
	}
	sn, err := h.svc.Join(r.Context(), id, apimw.UserIDFromCtx(r.Context()))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, sn)
}

// command — команда репетитора без тела: дальше, закрыть вопрос, конец, в журнал.
func (h *Handler) command(do func(*Service, context.Context, uuid.UUID, uuid.UUID) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := sessionID(w, r)
		if !ok {
			return
		}
		if err := do(h.svc, r.Context(), id, apimw.UserIDFromCtx(r.Context())); err != nil {
			response.Error(w, err)
			return
		}
		response.NoContent(w)
	}
}

type answerRequest struct {
	Answer string `json:"answer"` // id варианта; несколько — через запятую
}

func (h *Handler) answer(w http.ResponseWriter, r *http.Request) {
	id, ok := sessionID(w, r)
	if !ok {
		return
	}
	var req answerRequest
	if json.NewDecoder(r.Body).Decode(&req) != nil || req.Answer == "" {
		response.Error(w, domain.ErrValidation)
		return
	}
	if err := h.svc.Answer(r.Context(), id, apimw.UserIDFromCtx(r.Context()), req.Answer); err != nil {
		response.Error(w, err)
		return
	}
	response.NoContent(w)
}
