package flashcards

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
	apimw "github.com/mahmudovbahrom555-lab/study_in/backend/internal/middleware"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/pkg/response"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/groups/{groupID}/decks", func(r chi.Router) {
		r.Get("/", h.list)
		r.Post("/", h.create)
		r.Route("/{deckID}", func(r chi.Router) {
			r.Get("/cards", h.cards)
			r.Delete("/", h.delete)
			r.Get("/study", h.study)
			r.Post("/review", h.review)
		})
	})
}

type deckResponse struct {
	ID        uuid.UUID     `json:"id"`
	Title     string        `json:"title"`
	Cards     int           `json:"cards"`
	Skipped   int           `json:"skipped,omitempty"` // только при создании: строки, которые не поняли
	CreatedAt time.Time     `json:"created_at"`
	Student   *StudentStats `json:"student,omitempty"`
	Teacher   *TeacherStats `json:"teacher,omitempty"`
}

type cardResponse struct {
	ID    uuid.UUID `json:"id"`
	Front string    `json:"front"`
	Back  string    `json:"back"`
}

func ids(r *http.Request) (groupID, deckID uuid.UUID, ok bool) {
	g, err1 := uuid.Parse(chi.URLParam(r, "groupID"))
	d, err2 := uuid.Parse(chi.URLParam(r, "deckID"))
	if chi.URLParam(r, "deckID") == "" {
		err2 = nil
	}
	return g, d, err1 == nil && err2 == nil
}

func cardsOut(cs []*domain.Card) []cardResponse {
	out := make([]cardResponse, len(cs))
	for i, c := range cs {
		out[i] = cardResponse{ID: c.ID, Front: c.Front, Back: c.Back}
	}
	return out
}

// GET /groups/{groupID}/decks — колоды со статистикой ученика или репетитора.
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	groupID, _, ok := ids(r)
	if !ok {
		response.Error(w, domain.ErrValidation)
		return
	}
	views, err := h.svc.ListDecks(r.Context(), groupID, apimw.UserIDFromCtx(r.Context()))
	if err != nil {
		response.Error(w, err)
		return
	}
	out := make([]deckResponse, len(views))
	for i, v := range views {
		out[i] = deckResponse{ID: v.Deck.ID, Title: v.Deck.Title, Cards: v.Cards, CreatedAt: v.Deck.CreatedAt, Student: v.Student, Teacher: v.Teacher}
	}
	response.OK(w, out)
}

type createRequest struct {
	Title string `json:"title"`
	Text  string `json:"text"` // строки «слово = перевод»
}

// POST /groups/{groupID}/decks — колода из текста (репетитор группы).
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	groupID, _, ok := ids(r)
	var req createRequest
	if !ok || json.NewDecoder(http.MaxBytesReader(w, r.Body, 200<<10)).Decode(&req) != nil {
		response.Error(w, domain.ErrValidation)
		return
	}
	c, err := h.svc.CreateDeck(r.Context(), groupID, apimw.UserIDFromCtx(r.Context()), req.Title, req.Text)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Created(w, deckResponse{ID: c.Deck.ID, Title: c.Deck.Title, Cards: c.Cards, Skipped: c.Skipped, CreatedAt: c.Deck.CreatedAt})
}

// GET .../decks/{deckID}/cards — все карточки колоды.
func (h *Handler) cards(w http.ResponseWriter, r *http.Request) {
	groupID, deckID, ok := ids(r)
	if !ok {
		response.Error(w, domain.ErrValidation)
		return
	}
	cs, err := h.svc.Cards(r.Context(), groupID, deckID, apimw.UserIDFromCtx(r.Context()))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, cardsOut(cs))
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	groupID, deckID, ok := ids(r)
	if !ok {
		response.Error(w, domain.ErrValidation)
		return
	}
	if err := h.svc.DeleteDeck(r.Context(), groupID, deckID, apimw.UserIDFromCtx(r.Context())); err != nil {
		response.Error(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// GET .../decks/{deckID}/study — что ученику учить сейчас.
func (h *Handler) study(w http.ResponseWriter, r *http.Request) {
	groupID, deckID, ok := ids(r)
	if !ok {
		response.Error(w, domain.ErrValidation)
		return
	}
	cs, err := h.svc.Study(r.Context(), groupID, deckID, apimw.UserIDFromCtx(r.Context()))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, cardsOut(cs))
}

type reviewRequest struct {
	CardID uuid.UUID `json:"card_id"`
	Grade  Grade     `json:"grade"` // again | hard | good | easy
}

type reviewResponse struct {
	DueAt        time.Time `json:"due_at"`
	IntervalDays int       `json:"interval_days"`
}

// POST .../decks/{deckID}/review — самооценка ученика по карточке.
func (h *Handler) review(w http.ResponseWriter, r *http.Request) {
	groupID, deckID, ok := ids(r)
	var req reviewRequest
	if !ok || json.NewDecoder(r.Body).Decode(&req) != nil {
		response.Error(w, domain.ErrValidation)
		return
	}
	rv, err := h.svc.Review(r.Context(), groupID, deckID, apimw.UserIDFromCtx(r.Context()), req.CardID, req.Grade)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, reviewResponse{DueAt: rv.DueAt, IntervalDays: rv.IntervalDays})
}
