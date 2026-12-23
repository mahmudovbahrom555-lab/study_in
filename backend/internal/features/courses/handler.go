package courses

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
	apimw "github.com/mahmudovbahrom555-lab/study_in/backend/internal/middleware"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/pkg/response"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/groups/{groupID}/courses", func(r chi.Router) {
		r.Get("/", h.list)
		r.Post("/", h.create)
		r.Route("/{courseID}", func(r chi.Router) {
			r.Get("/", h.get)
			r.Patch("/", h.update)
			r.Delete("/", h.delete)
			r.Post("/modules", h.addModule)
			r.Patch("/modules/{moduleID}", h.renameModule)
			r.Delete("/modules/{moduleID}", h.deleteModule)
			r.Post("/modules/{moduleID}/lessons", h.addLesson)
			r.Patch("/lessons/{lessonID}", h.updateLesson)
			r.Delete("/lessons/{lessonID}", h.deleteLesson)
			r.Post("/lessons/{lessonID}/progress", h.progress)
			r.Get("/lessons/{lessonID}/checkpoints", h.checkpointsText)
			r.Put("/lessons/{lessonID}/checkpoints", h.setCheckpoints)
			r.Post("/lessons/{lessonID}/checkpoints/{checkpointID}/answer", h.answer)
			r.Post("/lessons/{lessonID}/files", h.attachFile)
			r.Delete("/lessons/{lessonID}/files/{fileID}", h.detachFile)
			r.Post("/certificate", h.issueCertificate)
			r.Get("/progress", h.progressAll)
		})
	})
}

// params — id из пути по именам; false — какой-то не UUID.
func params(r *http.Request, names ...string) ([]uuid.UUID, bool) {
	out := make([]uuid.UUID, len(names))
	for i, n := range names {
		id, err := uuid.Parse(chi.URLParam(r, n))
		if err != nil {
			return nil, false
		}
		out[i] = id
	}
	return out, true
}

// decode — тело запроса JSON (до 64 КБ).
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	return json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(v) == nil
}

func user(r *http.Request) uuid.UUID { return apimw.UserIDFromCtx(r.Context()) }

// reply — ошибка или ответ: data == nil — 204.
func reply(w http.ResponseWriter, data any, err error) {
	switch {
	case err != nil:
		response.Error(w, err)
	case data == nil:
		response.NoContent(w)
	default:
		response.OK(w, data)
	}
}

// GET /groups/{groupID}/courses — курсы группы (ученику — опубликованные).
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	id, ok := params(r, "groupID")
	if !ok {
		response.Error(w, domain.ErrValidation)
		return
	}
	out, err := h.svc.ListCourses(r.Context(), id[0], user(r))
	reply(w, out, err)
}

type courseRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

// POST /groups/{groupID}/courses — новый курс-черновик (репетитор группы).
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	id, ok := params(r, "groupID")
	var req courseRequest
	if !ok || !decode(w, r, &req) {
		response.Error(w, domain.ErrValidation)
		return
	}
	c, err := h.svc.CreateCourse(r.Context(), id[0], user(r), req.Title, req.Description)
	if err != nil {
		response.Error(w, err)
		return
	}
	v, err := h.svc.view(r.Context(), c, true, user(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Created(w, v)
}

// GET .../courses/{courseID} — оглавление с прогрессом ученика.
func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, ok := params(r, "groupID", "courseID")
	if !ok {
		response.Error(w, domain.ErrValidation)
		return
	}
	v, err := h.svc.GetCourse(r.Context(), id[0], id[1], user(r))
	reply(w, v, err)
}

// PATCH .../courses/{courseID} — название, описание, опубликовать/скрыть.
func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, ok := params(r, "groupID", "courseID")
	var req CourseUpdate
	if !ok || !decode(w, r, &req) {
		response.Error(w, domain.ErrValidation)
		return
	}
	reply(w, nil, h.svc.UpdateCourse(r.Context(), id[0], id[1], user(r), req))
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := params(r, "groupID", "courseID")
	if !ok {
		response.Error(w, domain.ErrValidation)
		return
	}
	reply(w, nil, h.svc.DeleteCourse(r.Context(), id[0], id[1], user(r)))
}

type titleRequest struct {
	Title string `json:"title"`
}

// POST .../courses/{courseID}/modules — модуль в конец курса.
func (h *Handler) addModule(w http.ResponseWriter, r *http.Request) {
	id, ok := params(r, "groupID", "courseID")
	var req titleRequest
	if !ok || !decode(w, r, &req) {
		response.Error(w, domain.ErrValidation)
		return
	}
	m, err := h.svc.AddModule(r.Context(), id[0], id[1], user(r), req.Title)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Created(w, ModuleView{ID: m.ID, Title: m.Title, Lessons: []LessonView{}})
}

func (h *Handler) renameModule(w http.ResponseWriter, r *http.Request) {
	id, ok := params(r, "groupID", "courseID", "moduleID")
	var req titleRequest
	if !ok || !decode(w, r, &req) {
		response.Error(w, domain.ErrValidation)
		return
	}
	reply(w, nil, h.svc.RenameModule(r.Context(), id[0], id[1], id[2], user(r), req.Title))
}

func (h *Handler) deleteModule(w http.ResponseWriter, r *http.Request) {
	id, ok := params(r, "groupID", "courseID", "moduleID")
	if !ok {
		response.Error(w, domain.ErrValidation)
		return
	}
	reply(w, nil, h.svc.DeleteModule(r.Context(), id[0], id[1], id[2], user(r)))
}

type lessonRequest struct {
	Title string `json:"title"`
	Link  string `json:"youtube_url"`
}

// POST .../modules/{moduleID}/lessons — видео-урок в конец модуля.
func (h *Handler) addLesson(w http.ResponseWriter, r *http.Request) {
	id, ok := params(r, "groupID", "courseID", "moduleID")
	var req lessonRequest
	if !ok || !decode(w, r, &req) {
		response.Error(w, domain.ErrValidation)
		return
	}
	l, err := h.svc.AddLesson(r.Context(), id[0], id[1], id[2], user(r), req.Title, req.Link)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Created(w, LessonView{ID: l.ID, Title: l.Title, YouTubeID: l.YouTubeID, Checkpoints: []CheckpointView{}, Files: []FileView{}})
}

func (h *Handler) updateLesson(w http.ResponseWriter, r *http.Request) {
	id, ok := params(r, "groupID", "courseID", "lessonID")
	var req LessonUpdate
	if !ok || !decode(w, r, &req) {
		response.Error(w, domain.ErrValidation)
		return
	}
	reply(w, nil, h.svc.UpdateLesson(r.Context(), id[0], id[1], id[2], user(r), req))
}

func (h *Handler) deleteLesson(w http.ResponseWriter, r *http.Request) {
	id, ok := params(r, "groupID", "courseID", "lessonID")
	if !ok {
		response.Error(w, domain.ErrValidation)
		return
	}
	reply(w, nil, h.svc.DeleteLesson(r.Context(), id[0], id[1], id[2], user(r)))
}

// POST .../lessons/{lessonID}/progress — отчёт плеера раз в ~10 с и в конце.
func (h *Handler) progress(w http.ResponseWriter, r *http.Request) {
	id, ok := params(r, "groupID", "courseID", "lessonID")
	var req Progress
	if !ok || !decode(w, r, &req) {
		response.Error(w, domain.ErrValidation)
		return
	}
	v, err := h.svc.ReportProgress(r.Context(), id[0], id[1], id[2], user(r), req)
	reply(w, v, err)
}

// GET .../lessons/{lessonID}/checkpoints — вопросы урока текстом (для правки).
func (h *Handler) checkpointsText(w http.ResponseWriter, r *http.Request) {
	id, ok := params(r, "groupID", "courseID", "lessonID")
	if !ok {
		response.Error(w, domain.ErrValidation)
		return
	}
	text, err := h.svc.CheckpointsText(r.Context(), id[0], id[1], id[2], user(r))
	reply(w, map[string]string{"text": text}, err)
}

type checkpointsRequest struct {
	Text   string `json:"text"`
	DryRun bool   `json:"dry_run"`
}

// PUT .../lessons/{lessonID}/checkpoints — заменить вопросы урока текстом
// (dry_run — только разбор). Ответ — разобранные вопросы с проблемами.
func (h *Handler) setCheckpoints(w http.ResponseWriter, r *http.Request) {
	id, ok := params(r, "groupID", "courseID", "lessonID")
	var req checkpointsRequest
	if !ok || !decode(w, r, &req) {
		response.Error(w, domain.ErrValidation)
		return
	}
	parsed, err := h.svc.SetCheckpoints(r.Context(), id[0], id[1], id[2], user(r), req.Text, req.DryRun)
	if errors.Is(err, errCheckpoints) {
		response.ErrorWithDetails(w, err, map[string]any{"checkpoints": parsed})
		return
	}
	reply(w, map[string]any{"checkpoints": parsed}, err)
}

type answerRequest struct {
	OptionID uuid.UUID `json:"option_id"`
}

// POST .../checkpoints/{checkpointID}/answer — ответ ученика; верно — вопрос
// пройден, в ответе урок с прогрессом.
func (h *Handler) answer(w http.ResponseWriter, r *http.Request) {
	id, ok := params(r, "groupID", "courseID", "lessonID", "checkpointID")
	var req answerRequest
	if !ok || !decode(w, r, &req) {
		response.Error(w, domain.ErrValidation)
		return
	}
	correct, lesson, err := h.svc.AnswerCheckpoint(r.Context(), id[0], id[1], id[2], id[3], user(r), req.OptionID)
	reply(w, map[string]any{"correct": correct, "lesson": lesson}, err)
}

type fileRequest struct {
	FileID uuid.UUID `json:"file_id"`
}

// POST .../lessons/{lessonID}/files — прикрепить загруженный материал
// (POST /files, purpose=lesson_material).
func (h *Handler) attachFile(w http.ResponseWriter, r *http.Request) {
	id, ok := params(r, "groupID", "courseID", "lessonID")
	var req fileRequest
	if !ok || !decode(w, r, &req) {
		response.Error(w, domain.ErrValidation)
		return
	}
	reply(w, nil, h.svc.AttachFile(r.Context(), id[0], id[1], id[2], user(r), req.FileID))
}

func (h *Handler) detachFile(w http.ResponseWriter, r *http.Request) {
	id, ok := params(r, "groupID", "courseID", "lessonID", "fileID")
	if !ok {
		response.Error(w, domain.ErrValidation)
		return
	}
	reply(w, nil, h.svc.DetachFile(r.Context(), id[0], id[1], id[2], user(r), id[3]))
}

// POST .../courses/{courseID}/certificate — сертификат ученику, прошедшему
// курс (повторно — тот же). В ответе номер и ссылка на PDF.
func (h *Handler) issueCertificate(w http.ResponseWriter, r *http.Request) {
	id, ok := params(r, "groupID", "courseID")
	if !ok {
		response.Error(w, domain.ErrValidation)
		return
	}
	c, err := h.svc.IssueCertificate(r.Context(), id[0], id[1], user(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	page := verifyURL(r, c.Number)
	response.OK(w, map[string]any{"number": c.Number, "issued_at": c.IssuedAt, "url": page, "pdf_url": page + "/pdf"})
}

// GET .../courses/{courseID}/progress — ученики группы по курсу (репетитору).
func (h *Handler) progressAll(w http.ResponseWriter, r *http.Request) {
	id, ok := params(r, "groupID", "courseID")
	if !ok {
		response.Error(w, domain.ErrValidation)
		return
	}
	out, err := h.svc.Progress(r.Context(), id[0], id[1], user(r))
	reply(w, out, err)
}
