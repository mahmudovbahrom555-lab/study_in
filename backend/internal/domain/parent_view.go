package domain

import (
	"time"

	"github.com/google/uuid"
)

// ChildAssignment — задание группы и что с ним у ребёнка (видит родитель).
type ChildAssignment struct {
	ID          uuid.UUID  `db:"id"`
	Title       string     `db:"title"`
	Description *string    `db:"description"`
	DueDate     *time.Time `db:"due_date"`
	SubmittedAt *time.Time `db:"submitted_at"`
	Grade       *int16     `db:"grade"`
}

// Overdue — срок прошёл, а работы нет.
func (a *ChildAssignment) Overdue(now time.Time) bool {
	return a.SubmittedAt == nil && a.DueDate != nil && a.DueDate.Before(now)
}
