package dictionary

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
	r.Route("/me/dictionary", func(r chi.Router) {
		r.Use(studentsOnly)
		r.Get("/", h.list)
		r.Post("/", h.add)
		r.Post("/lookup", h.lookup)
		r.Get("/round", h.round)
		r.Post("/answers", h.answers)
		r.Patch("/{wordID}", h.edit)
		r.Delete("/{wordID}", h.delete)
	})
	r.Get("/groups/{groupID}/dictionary", h.report)
	r.Get("/groups/{groupID}/dictionary/{studentID}", h.studentWords)
}

// Словарь — свой у каждого ученика; репетитор видит его в отчёте группы.
func studentsOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if apimw.RoleFromCtx(r.Context()) != domain.RoleStudent {
			response.Error(w, domain.ErrForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type wordResponse struct {
	ID          uuid.UUID  `json:"id"`
	Word        string     `json:"word"`
	Translation string     `json:"translation"`
	Percent     int        `json:"percent"`
	Learned     bool       `json:"learned"`
	CreatedAt   time.Time  `json:"created_at"`
	AnsweredAt  *time.Time `json:"answered_at,omitempty"`
}

func wordOut(v WordView) wordResponse {
	return wordResponse{ID: v.ID, Word: v.Word, Translation: v.Translation, Percent: v.Percent,
		Learned: v.Learned, CreatedAt: v.CreatedAt, AnsweredAt: v.AnsweredAt}
}

func wordsOut(vs []WordView) []wordResponse {
	out := make([]wordResponse, len(vs))
	for i, v := range vs {
		out[i] = wordOut(v)
	}
	return out
}

// GET /me/dictionary
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	vs, err := h.svc.List(r.Context(), apimw.UserIDFromCtx(r.Context()))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, wordsOut(vs))
}

type addRequest struct {
	Word        string   `json:"word"`
	Translation string   `json:"translation"`
	Decoys      []string `json:"decoys"`
}

// POST /me/dictionary
func (h *Handler) add(w http.ResponseWriter, r *http.Request) {
	var req addRequest
	if json.NewDecoder(r.Body).Decode(&req) != nil {
		response.Error(w, domain.ErrValidation)
		return
	}
	v, err := h.svc.Add(r.Context(), apimw.UserIDFromCtx(r.Context()), req.Word, req.Translation, req.Decoys)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Created(w, wordOut(*v))
}

type lookupRequest struct {
	Word string `json:"word"`
	Lang string `json:"lang"`
}

// POST /me/dictionary/lookup — переводы и «похожие» от ИИ.
func (h *Handler) lookup(w http.ResponseWriter, r *http.Request) {
	var req lookupRequest
	if json.NewDecoder(r.Body).Decode(&req) != nil {
		response.Error(w, domain.ErrValidation)
		return
	}
	ctx := r.Context()
	out, err := h.svc.Lookup(ctx, apimw.UserIDFromCtx(ctx), apimw.RoleFromCtx(ctx), req.Word, req.Lang)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, out)
}

type roundWord struct {
	ID          uuid.UUID `json:"id"`
	Word        string    `json:"word"`
	Translation string    `json:"translation"`
}

type roundResponse struct {
	Words   []roundWord `json:"words"`
	Choices []string    `json:"choices"`
}

// GET /me/dictionary/round — слова для проверки парами; words пуст — мало слов.
func (h *Handler) round(w http.ResponseWriter, r *http.Request) {
	rd, err := h.svc.NextRound(r.Context(), apimw.UserIDFromCtx(r.Context()))
	if err != nil {
		response.Error(w, err)
		return
	}
	out := roundResponse{Words: []roundWord{}, Choices: []string{}}
	if rd != nil {
		for _, rw := range rd.Words {
			out.Words = append(out.Words, roundWord(rw))
		}
		out.Choices = rd.Choices
	}
	response.OK(w, out)
}

type answersRequest struct {
	Answers []Answer `json:"answers"`
}

// POST /me/dictionary/answers — итог проверки; в ответе — новые проценты.
func (h *Handler) answers(w http.ResponseWriter, r *http.Request) {
	var req answersRequest
	if json.NewDecoder(r.Body).Decode(&req) != nil {
		response.Error(w, domain.ErrValidation)
		return
	}
	vs, err := h.svc.Answers(r.Context(), apimw.UserIDFromCtx(r.Context()), req.Answers)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, wordsOut(vs))
}

type editRequest struct {
	Word        string `json:"word"`
	Translation string `json:"translation"`
}

// PATCH /me/dictionary/{wordID} — исправить слово или перевод.
func (h *Handler) edit(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "wordID"))
	var req editRequest
	if err != nil || json.NewDecoder(r.Body).Decode(&req) != nil {
		response.Error(w, domain.ErrValidation)
		return
	}
	v, err := h.svc.Edit(r.Context(), apimw.UserIDFromCtx(r.Context()), id, req.Word, req.Translation)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, wordOut(*v))
}

// DELETE /me/dictionary/{wordID}
func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "wordID"))
	if err != nil {
		response.Error(w, domain.ErrValidation)
		return
	}
	if err := h.svc.Delete(r.Context(), apimw.UserIDFromCtx(r.Context()), id); err != nil {
		response.Error(w, err)
		return
	}
	response.NoContent(w)
}

// GET /groups/{groupID}/dictionary — отчёт репетитору.
func (h *Handler) report(w http.ResponseWriter, r *http.Request) {
	groupID, err := uuid.Parse(chi.URLParam(r, "groupID"))
	if err != nil {
		response.Error(w, domain.ErrValidation)
		return
	}
	rep, err := h.svc.Report(r.Context(), groupID, apimw.UserIDFromCtx(r.Context()))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, rep)
}

// GET /groups/{groupID}/dictionary/{studentID} — слова ученика.
func (h *Handler) studentWords(w http.ResponseWriter, r *http.Request) {
	groupID, err1 := uuid.Parse(chi.URLParam(r, "groupID"))
	studentID, err2 := uuid.Parse(chi.URLParam(r, "studentID"))
	if err1 != nil || err2 != nil {
		response.Error(w, domain.ErrValidation)
		return
	}
	vs, err := h.svc.StudentWords(r.Context(), groupID, apimw.UserIDFromCtx(r.Context()), studentID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, wordsOut(vs))
}
