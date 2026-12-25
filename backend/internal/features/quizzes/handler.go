package quizzes

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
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

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/groups/{groupID}/quizzes", func(r chi.Router) {
		r.Get("/", h.listQuizzes)
		r.Post("/", h.createQuiz)

		r.Route("/{quizID}", func(r chi.Router) {
			r.Get("/", h.getQuiz)
			r.Post("/publish", h.publishQuiz)
			r.Post("/unpublish", h.unpublishQuiz)

			r.Post("/questions", h.addQuestion)
			r.Post("/import", h.importText)
			r.Put("/audio", h.setAudio)
			r.Get("/stats", h.stats)
			r.Route("/questions/{questionID}", func(r chi.Router) {
				r.Post("/options", h.addOption)
			})

			r.Post("/attempt", h.startAttempt)
			r.Post("/attempt/{attemptID}/submit", h.submitAttempt)
			r.Post("/attempt/{attemptID}/check", h.checkAnswer)
		})
	})
}

func (h *Handler) listQuizzes(w http.ResponseWriter, r *http.Request) {
	groupID, ok := parseUUID(w, chi.URLParam(r, "groupID"))
	if !ok {
		return
	}
	callerID := apimw.UserIDFromCtx(r.Context())
	role := apimw.RoleFromCtx(r.Context())

	qs, err := h.svc.ListGroupQuizzes(r.Context(), groupID, callerID, role)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	out := make([]QuizResponse, len(qs))
	for i, q := range qs {
		out[i] = quizToResponse(q)
		// Ученику — его попытки: в общем списке заданий видно «Попытка 1 из 3 · 67%».
		if role == domain.RoleStudent {
			if out[i].MyAttempts, err = h.svc.MyAttempts(r.Context(), q.ID, callerID); err != nil {
				writeServiceError(w, err)
				return
			}
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *Handler) createQuiz(w http.ResponseWriter, r *http.Request) {
	groupID, ok := parseUUID(w, chi.URLParam(r, "groupID"))
	if !ok {
		return
	}
	callerID := apimw.UserIDFromCtx(r.Context())
	role := apimw.RoleFromCtx(r.Context())

	if role != domain.RoleTeacher {
		writeError(w, http.StatusForbidden, "FORBIDDEN", "only teachers can create quizzes")
		return
	}

	var req CreateQuizRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid JSON")
		return
	}
	if err := h.validate.Struct(req); err != nil {
		writeValidationError(w, err)
		return
	}

	q, err := h.svc.CreateQuiz(r.Context(), callerID, groupID, req)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, quizToResponse(q))
}

func (h *Handler) getQuiz(w http.ResponseWriter, r *http.Request) {
	quizID, ok := parseUUID(w, chi.URLParam(r, "quizID"))
	if !ok {
		return
	}
	callerID := apimw.UserIDFromCtx(r.Context())
	role := apimw.RoleFromCtx(r.Context())

	q, questions, optMap, err := h.svc.GetQuiz(r.Context(), quizID, callerID, role)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	resp := quizToResponse(q)
	isTeacher := role == domain.RoleTeacher

	for _, qst := range questions {
		qstResp := QuestionResponse{
			ID:          qst.ID,
			Body:        qst.Body,
			Explanation: qst.Explanation,
			Position:    qst.Position,
			Points:      qst.Points,
			Kind:        kindOrSingle(qst.Kind),
		}
		if !isTeacher {
			if studentQuestion(&qstResp, optMap[qst.ID]) {
				resp.Questions = append(resp.Questions, qstResp)
				continue
			}
		}
		for _, o := range optMap[qst.ID] {
			or := OptionResponse{ID: o.ID, Body: o.Body, Position: o.Position}
			if isTeacher {
				or.IsCorrect = &o.IsCorrect
				or.Blank, or.Match = o.Blank, o.Match
			}
			qstResp.Options = append(qstResp.Options, or)
		}
		resp.Questions = append(resp.Questions, qstResp)
	}
	if q.Shuffle && !isTeacher {
		shuffleForStudent(resp.Questions)
	}
	if resp.AudioURL, err = h.svc.AudioURL(r.Context(), q); err != nil {
		writeServiceError(w, err)
		return
	}
	if role == domain.RoleStudent {
		// GetQuiz уже проверил, что ученик видит этот тест.
		if resp.MyAttempts, err = h.svc.MyAttempts(r.Context(), quizID, callerID); err != nil {
			writeServiceError(w, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) publishQuiz(w http.ResponseWriter, r *http.Request) {
	h.setPublished(w, r, true)
}

func (h *Handler) unpublishQuiz(w http.ResponseWriter, r *http.Request) {
	h.setPublished(w, r, false)
}

func (h *Handler) setPublished(w http.ResponseWriter, r *http.Request, published bool) {
	quizID, ok := parseUUID(w, chi.URLParam(r, "quizID"))
	if !ok {
		return
	}
	callerID := apimw.UserIDFromCtx(r.Context())

	q, err := h.svc.Publish(r.Context(), quizID, callerID, published)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, quizToResponse(q))
}

func (h *Handler) addQuestion(w http.ResponseWriter, r *http.Request) {
	quizID, ok := parseUUID(w, chi.URLParam(r, "quizID"))
	if !ok {
		return
	}
	callerID := apimw.UserIDFromCtx(r.Context())

	var req CreateQuestionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid JSON")
		return
	}
	if err := h.validate.Struct(req); err != nil {
		writeValidationError(w, err)
		return
	}

	qst, err := h.svc.AddQuestion(r.Context(), quizID, callerID, req)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, QuestionResponse{
		ID:       qst.ID,
		Body:     qst.Body,
		Position: qst.Position,
		Points:   qst.Points,
	})
}

func (h *Handler) addOption(w http.ResponseWriter, r *http.Request) {
	questionID, ok := parseUUID(w, chi.URLParam(r, "questionID"))
	if !ok {
		return
	}
	callerID := apimw.UserIDFromCtx(r.Context())

	var req CreateOptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid JSON")
		return
	}
	if err := h.validate.Struct(req); err != nil {
		writeValidationError(w, err)
		return
	}

	o, err := h.svc.AddOption(r.Context(), questionID, callerID, req)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	isCorrect := o.IsCorrect
	writeJSON(w, http.StatusCreated, OptionResponse{
		ID:        o.ID,
		Body:      o.Body,
		Position:  o.Position,
		IsCorrect: &isCorrect,
	})
}

func (h *Handler) startAttempt(w http.ResponseWriter, r *http.Request) {
	quizID, ok := parseUUID(w, chi.URLParam(r, "quizID"))
	if !ok {
		return
	}
	callerID := apimw.UserIDFromCtx(r.Context())

	a, err := h.svc.StartAttempt(r.Context(), quizID, callerID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	resp := attemptToResponse(a)
	if resp.SecondsLeft, err = h.svc.AttemptSecondsLeft(r.Context(), a); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, resp)
}

func (h *Handler) submitAttempt(w http.ResponseWriter, r *http.Request) {
	attemptID, ok := parseUUID(w, chi.URLParam(r, "attemptID"))
	if !ok {
		return
	}
	callerID := apimw.UserIDFromCtx(r.Context())

	var req SubmitAnswersRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid JSON")
		return
	}

	result, err := h.svc.SubmitAttempt(r.Context(), attemptID, callerID, req)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, SubmitAttemptFullResponse{
		Attempt:         attemptToResponse(result.Attempt),
		QuestionResults: result.QuestionResults,
	})
}

// --- helpers ---

func parseUUID(w http.ResponseWriter, s string) (uuid.UUID, bool) {
	id, err := uuid.Parse(s)
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid UUID")
		return uuid.Nil, false
	}
	return id, true
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]any{"code": code, "message": message},
	})
}

func writeValidationError(w http.ResponseWriter, err error) {
	var ve validator.ValidationErrors
	details := map[string]any{}
	if errors.As(err, &ve) {
		for _, fe := range ve {
			details[fe.Field()] = fe.Tag()
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]any{"code": "VALIDATION_ERROR", "message": "validation failed", "details": details},
	})
}

func writeServiceError(w http.ResponseWriter, err error) {
	// Ошибка с точным кодом (QUIZ_EMPTY, TIME_UP…) — как есть: иначе приложение
	// получало 500 или общую ошибку вместо причины (найдено 2026-12-25).
	var de *domain.Error
	if errors.As(err, &de) && de.Code != "" {
		response.Error(w, err)
		return
	}
	switch {
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, http.StatusNotFound, "NOT_FOUND", "not found")
	case errors.Is(err, domain.ErrForbidden):
		writeError(w, http.StatusForbidden, "FORBIDDEN", "forbidden")
	case errors.Is(err, domain.ErrConflict):
		writeError(w, http.StatusConflict, "CONFLICT", err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
	}
}

// POST /groups/{groupID}/quizzes/{quizID}/import — тест текстом (dry_run — только разбор).
func (h *Handler) importText(w http.ResponseWriter, r *http.Request) {
	quizID, ok := parseUUID(w, chi.URLParam(r, "quizID"))
	if !ok {
		return
	}
	var req ImportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid JSON")
		return
	}
	if err := h.validate.Struct(req); err != nil {
		writeValidationError(w, err)
		return
	}
	resp, err := h.svc.Import(r.Context(), quizID, apimw.UserIDFromCtx(r.Context()), req)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// GET /groups/{groupID}/quizzes/{quizID}/stats — сводка для репетитора.
func (h *Handler) stats(w http.ResponseWriter, r *http.Request) {
	quizID, ok := parseUUID(w, chi.URLParam(r, "quizID"))
	if !ok {
		return
	}
	resp, err := h.svc.Stats(r.Context(), quizID, apimw.UserIDFromCtx(r.Context()))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// shuffleForStudent — свой порядок вопросов и вариантов выбора у каждого
// ученика (против списывания у соседа). Номера перенумерованы: приложение
// показывает по ним. Порядок слов, пары и пропуски перемешаны и так или не
// показывают варианты.
func shuffleForStudent(qs []QuestionResponse) {
	rand.Shuffle(len(qs), func(i, j int) { qs[i], qs[j] = qs[j], qs[i] })
	for i := range qs {
		qs[i].Position = int16(i)
		k := qs[i].Kind
		if k != domain.QuestionSingle && k != domain.QuestionMultiple {
			continue
		}
		opts := qs[i].Options
		rand.Shuffle(len(opts), func(a, b int) { opts[a], opts[b] = opts[b], opts[a] })
		for j := range opts {
			opts[j].Position = int16(j)
		}
	}
}

// studentQuestion готовит вопрос нового вида для ученика так, чтобы из ответа
// сервера нельзя было вычитать правильный ответ. true — вопрос готов.
func studentQuestion(q *QuestionResponse, opts []*domain.Option) bool {
	switch q.Kind {
	case domain.QuestionText:
		return true // варианты — это ответы
	case domain.QuestionCloze:
		for _, o := range opts {
			if o.Blank != nil {
				q.Blanks = max(q.Blanks, int(*o.Blank))
			}
		}
		return true
	case domain.QuestionOrder:
		for i, j := range rand.Perm(len(opts)) {
			q.Options = append(q.Options, OptionResponse{ID: opts[j].ID, Body: opts[j].Body, Position: int16(i)})
		}
		return true
	case domain.QuestionMatch:
		for _, o := range opts {
			q.Options = append(q.Options, OptionResponse{ID: o.ID, Body: o.Body, Position: o.Position})
			if o.Match != nil {
				q.Matches = append(q.Matches, *o.Match)
			}
		}
		rand.Shuffle(len(q.Matches), func(i, j int) { q.Matches[i], q.Matches[j] = q.Matches[j], q.Matches[i] })
		return true
	}
	return false
}

// POST /groups/{groupID}/quizzes/{quizID}/attempt/{attemptID}/check —
// «Проверить» один вопрос (тест с ответом сразу).
func (h *Handler) checkAnswer(w http.ResponseWriter, r *http.Request) {
	attemptID, ok := parseUUID(w, chi.URLParam(r, "attemptID"))
	if !ok {
		return
	}
	var req CheckAnswerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid JSON")
		return
	}
	if err := h.validate.Struct(req); err != nil {
		writeValidationError(w, err)
		return
	}
	item, err := h.svc.CheckAnswer(r.Context(), attemptID, apimw.UserIDFromCtx(r.Context()), req)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

// PUT /groups/{groupID}/quizzes/{quizID}/audio — запись к черновику теста.
func (h *Handler) setAudio(w http.ResponseWriter, r *http.Request) {
	quizID, ok := parseUUID(w, chi.URLParam(r, "quizID"))
	if !ok {
		return
	}
	var req SetAudioRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid JSON")
		return
	}
	q, err := h.svc.SetAudio(r.Context(), quizID, apimw.UserIDFromCtx(r.Context()), req.FileID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	resp := quizToResponse(q)
	if resp.AudioURL, err = h.svc.AudioURL(r.Context(), q); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}
