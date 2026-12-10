package parents

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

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

// RegisterRoutes mounts parent-specific endpoints.
//
// DELETE /parent/children/{studentID}              — unlink
// GET    /parent/children                          — list children
// GET    /parent/children/{studentID}/groups       — child's groups
// GET    /parent/children/{studentID}/groups/{groupID}/grades     — child's grades
// GET    /parent/children/{studentID}/groups/{groupID}/attendance — child's attendance
//
// POST   /parent/children/by-code                  — link a child by the code the child shared
// POST   /student/parent-link-code                 — student issues a code for their parent
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/student/parent-link-code", h.createLinkCode)

	r.Route("/parent/children", func(r chi.Router) {
		r.Get("/", h.listChildren)
		r.Post("/by-code", h.linkByCode)

		r.Route("/{studentID}", func(r chi.Router) {
			r.Delete("/", h.unlinkChild)
			r.Get("/groups", h.childGroups)
			r.Get("/groups/{groupID}/grades", h.childGrades)
			r.Get("/groups/{groupID}/attendance", h.childAttendance)
			r.Get("/groups/{groupID}/assignments", h.childAssignments)
			r.Get("/summary", h.childSummary)
		})
	})
}

func (h *Handler) createLinkCode(w http.ResponseWriter, r *http.Request) {
	if apimw.RoleFromCtx(r.Context()) != domain.RoleStudent {
		writeError(w, http.StatusForbidden, "FORBIDDEN", "only students can issue a parent link code")
		return
	}
	// Тело необязательно: {"invite": true} — код для ссылки-приглашения.
	var req CreateLinkCodeRequest
	if r.ContentLength > 0 {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid JSON")
			return
		}
	}
	c, err := h.svc.CreateLinkCode(r.Context(), apimw.UserIDFromCtx(r.Context()), req.Invite)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	response.Created(w, LinkCodeResponse{Code: c.Code, ExpiresAt: c.ExpiresAt})
}

func (h *Handler) linkByCode(w http.ResponseWriter, r *http.Request) {
	if apimw.RoleFromCtx(r.Context()) != domain.RoleParent {
		writeError(w, http.StatusForbidden, "FORBIDDEN", "only parents can link children")
		return
	}
	var req LinkByCodeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid JSON")
		return
	}
	if err := h.validate.Struct(req); err != nil {
		writeValidationError(w, err)
		return
	}
	link, err := h.svc.LinkByCode(r.Context(), apimw.UserIDFromCtx(r.Context()), req.Code)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	response.Created(w, ParentLinkResponse{
		ID:        link.ID,
		ParentID:  link.ParentID,
		StudentID: link.StudentID,
		CreatedAt: link.CreatedAt,
	})
}

func (h *Handler) unlinkChild(w http.ResponseWriter, r *http.Request) {
	studentID, ok := parseUUID(w, chi.URLParam(r, "studentID"))
	if !ok {
		return
	}
	callerID := apimw.UserIDFromCtx(r.Context())

	if err := h.svc.UnlinkChild(r.Context(), callerID, studentID); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listChildren(w http.ResponseWriter, r *http.Request) {
	callerID := apimw.UserIDFromCtx(r.Context())

	links, err := h.svc.ListChildren(r.Context(), callerID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	response.OK(w, mapAll(links, func(l *domain.ChildLink) ParentLinkResponse {
		return ParentLinkResponse{
			ID:          l.ID,
			ParentID:    l.ParentID,
			StudentID:   l.StudentID,
			StudentName: l.StudentName,
			CreatedAt:   l.CreatedAt,
		}
	}))
}

func (h *Handler) childGroups(w http.ResponseWriter, r *http.Request) {
	studentID, ok := parseUUID(w, chi.URLParam(r, "studentID"))
	if !ok {
		return
	}
	callerID := apimw.UserIDFromCtx(r.Context())

	groups, err := h.svc.ChildGroups(r.Context(), callerID, studentID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	response.OK(w, mapAll(groups, toChildGroup))
}

func (h *Handler) childGrades(w http.ResponseWriter, r *http.Request) {
	studentID, ok := parseUUID(w, chi.URLParam(r, "studentID"))
	if !ok {
		return
	}
	groupID, ok := parseUUID(w, chi.URLParam(r, "groupID"))
	if !ok {
		return
	}
	callerID := apimw.UserIDFromCtx(r.Context())

	grades, err := h.svc.ChildGrades(r.Context(), callerID, studentID, groupID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	response.OK(w, mapAll(grades, toChildGrade))
}

func (h *Handler) childAttendance(w http.ResponseWriter, r *http.Request) {
	studentID, ok := parseUUID(w, chi.URLParam(r, "studentID"))
	if !ok {
		return
	}
	groupID, ok := parseUUID(w, chi.URLParam(r, "groupID"))
	if !ok {
		return
	}
	callerID := apimw.UserIDFromCtx(r.Context())

	list, err := h.svc.ChildAttendance(r.Context(), callerID, studentID, groupID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	response.OK(w, mapAll(list, toChildAttendance))
}

// GET /parent/children/{studentID}/groups/{groupID}/assignments — задания и сдача ребёнка.
func (h *Handler) childAssignments(w http.ResponseWriter, r *http.Request) {
	studentID, ok := parseUUID(w, chi.URLParam(r, "studentID"))
	if !ok {
		return
	}
	groupID, ok := parseUUID(w, chi.URLParam(r, "groupID"))
	if !ok {
		return
	}
	list, err := h.svc.ChildAssignments(r.Context(), apimw.UserIDFromCtx(r.Context()), studentID, groupID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	now := time.Now()
	out := make([]ChildAssignmentResponse, len(list))
	for i, a := range list {
		out[i] = ChildAssignmentResponse{
			ID: a.ID, Title: a.Title, Description: a.Description, DueDate: a.DueDate,
			SubmittedAt: a.SubmittedAt, Grade: a.Grade, Overdue: a.Overdue(now),
		}
	}
	response.OK(w, out)
}

// GET /parent/children/{studentID}/summary — сводка по группам для карточки ребёнка.
func (h *Handler) childSummary(w http.ResponseWriter, r *http.Request) {
	studentID, ok := parseUUID(w, chi.URLParam(r, "studentID"))
	if !ok {
		return
	}
	out, err := h.svc.ChildSummary(r.Context(), apimw.UserIDFromCtx(r.Context()), studentID, time.Now())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	response.OK(w, out)
}

// ─── helpers ──────────────────────────────────────────────────────────────────

func parseUUID(w http.ResponseWriter, s string) (uuid.UUID, bool) {
	id, err := uuid.Parse(s)
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid UUID")
		return uuid.Nil, false
	}
	return id, true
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
		"error": map[string]any{
			"code": "VALIDATION_ERROR", "message": "validation failed", "details": details,
		},
	})
}

// writeServiceError — общий маппер доменных ошибок; причина 5xx уходит в лог.
func writeServiceError(w http.ResponseWriter, err error) {
	response.Error(w, err)
}
