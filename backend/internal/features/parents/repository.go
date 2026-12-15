package parents

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

type Repository interface {
	Link(ctx context.Context, link *domain.ParentLink) error
	Unlink(ctx context.Context, parentID, studentID uuid.UUID) error
	ListChildren(ctx context.Context, parentID uuid.UUID) ([]*domain.ChildLink, error)
	ListParents(ctx context.Context, studentID uuid.UUID) ([]*domain.ParentLink, error)
	GetLink(ctx context.Context, parentID, studentID uuid.UUID) (*domain.ParentLink, error)

	// Коды привязки, которые выдаёт ученик.
	CreateLinkCode(ctx context.Context, c *domain.ParentLinkCode) error
	// GetActiveLinkCode возвращает nil, если кода нет или он истёк.
	GetActiveLinkCode(ctx context.Context, code string) (*domain.ParentLinkCode, error)

	// Итог недели: все пары «родитель — ребёнок» с именем ребёнка и отметка
	// «отправлено за эту неделю» (false — уже было).
	ListAllChildren(ctx context.Context) ([]*domain.ChildLink, error)
	ClaimDigest(ctx context.Context, parentID, studentID uuid.UUID, weekStart time.Time) (bool, error)

	// TeacherContacts — имя и телефон репетиторов (родитель связывается с ними
	// по поводу ребёнка). Нет в ответе — пользователь удалён.
	TeacherContacts(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]TeacherContact, error)
}

// TeacherContact — как связаться с репетитором ребёнка. Phone nil — вошёл
// через Google и телефона не дал.
type TeacherContact struct {
	ID    uuid.UUID `db:"id" json:"-"`
	Name  string    `db:"name" json:"name"`
	Phone *string   `db:"phone" json:"phone"`
}

// GradeReader and AttendanceReader allow parents to read child data without
// importing the grades/attendance packages directly.

type GradeReader interface {
	ListByGroupStudent(ctx context.Context, groupID, studentID uuid.UUID) ([]*domain.Grade, error)
}

type AttendanceReader interface {
	ListByGroupStudent(ctx context.Context, groupID, studentID uuid.UUID) ([]*domain.Attendance, error)
}

// GroupMembership lets parents find which groups their child belongs to.
type GroupMemberLister interface {
	ListGroupsByStudent(ctx context.Context, studentID uuid.UUID) ([]*domain.Group, error)
	// Для сводки на карточке ребёнка: расписание и абонемент.
	ListSchedule(ctx context.Context, groupID uuid.UUID) ([]domain.ScheduleSlot, error)
	ListMembers(ctx context.Context, groupID uuid.UUID) ([]*domain.GroupMemberDetail, error)
}

// HomeworkReader — задания группы со сдачей конкретного ребёнка.
type HomeworkReader interface {
	ListForStudent(ctx context.Context, groupID, studentID uuid.UUID) ([]*domain.ChildAssignment, error)
}
