package assignments

import (
	"context"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

// Repository — хранилище заданий и сдач.
type Repository interface {
	// Assignments
	CreateAssignment(ctx context.Context, a *domain.Assignment) error
	GetAssignmentByID(ctx context.Context, id uuid.UUID) (*domain.Assignment, error)
	ListGroupAssignments(ctx context.Context, groupID uuid.UUID) ([]*domain.Assignment, error)
	UpdateAssignment(ctx context.Context, a *domain.Assignment) error
	SoftDeleteAssignment(ctx context.Context, id uuid.UUID) error

	// Assignment attachments
	AddAssignmentAttachment(ctx context.Context, a *domain.AssignmentAttachment) error
	ListAssignmentAttachments(ctx context.Context, assignmentID uuid.UUID) ([]*domain.AssignmentAttachment, error)

	// Submissions
	// SaveSubmission атомарно создаёт/обновляет сдачу и заменяет её файлы:
	// прежние файлы возвращаются в pending (их удалит очистка), новые — attached.
	// При пересдаче ID существующей записи сохраняется.
	SaveSubmission(ctx context.Context, s *domain.Submission, fileIDs []uuid.UUID) error
	GetSubmission(ctx context.Context, assignmentID, studentID uuid.UUID) (*domain.Submission, error)
	GetSubmissionByID(ctx context.Context, id uuid.UUID) (*domain.Submission, error)
	ListSubmissions(ctx context.Context, assignmentID uuid.UUID) ([]*domain.SubmissionWithStudent, error)
	// ListStudentSubmissions — сдачи ученика по списку заданий одним запросом, по ID задания.
	ListStudentSubmissions(ctx context.Context, studentID uuid.UUID, assignmentIDs []uuid.UUID) (map[uuid.UUID]*domain.Submission, error)
	// SubmissionStats — счётчики сдач по списку заданий одним запросом, по ID задания.
	SubmissionStats(ctx context.Context, assignmentIDs []uuid.UUID) (map[uuid.UUID]domain.SubmissionStats, error)
	GradeSubmission(ctx context.Context, id uuid.UUID, grade int16, note string) error
	// ListSubmissionFiles — файлы сдач по порядку, сгруппированные по ID сдачи.
	ListSubmissionFiles(ctx context.Context, submissionIDs []uuid.UUID) (map[uuid.UUID][]*domain.File, error)
}

// FileGetter — чтение метаданных загруженных файлов (модуль files) для проверки
// перед прикреплением к сдаче.
type FileGetter interface {
	GetByIDs(ctx context.Context, ids []uuid.UUID) ([]*domain.File, error)
}

// GroupChecker — минимальный интерфейс для проверки владения группой.
type GroupChecker interface {
	GetGroupByID(ctx context.Context, id uuid.UUID) (*domain.Group, error)
	GetMember(ctx context.Context, groupID, userID uuid.UUID) (*domain.GroupMember, error)
	ListMembers(ctx context.Context, groupID uuid.UUID) ([]*domain.GroupMemberDetail, error)
}

// Signer генерирует подписанные URL для MinIO.
type Signer interface {
	PresignedGetURL(ctx context.Context, objectKey, filename string) (string, error)
}
