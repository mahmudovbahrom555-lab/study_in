package parents

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

type Service struct {
	repo        Repository
	grades      GradeReader
	attendance  AttendanceReader
	groupMember GroupMemberLister
	homework    HomeworkReader // nil — экрана заданий у родителя нет
	notify      Notifier       // nil — итог недели не рассылается
}

func NewService(
	repo Repository,
	grades GradeReader,
	attendance AttendanceReader,
	groupMember GroupMemberLister,
) *Service {
	return &Service{
		repo:        repo,
		grades:      grades,
		attendance:  attendance,
		groupMember: groupMember,
	}
}

// LinkChild links a parent to a student. Called from LinkByCode — the student's code is the consent.
func (s *Service) LinkChild(ctx context.Context, parentID, studentID uuid.UUID) (*domain.ParentLink, error) {
	existing, err := s.repo.GetLink(ctx, parentID, studentID)
	if err != nil {
		return nil, fmt.Errorf("parents.LinkChild get: %w", err)
	}
	if existing != nil {
		return nil, domain.ErrConflict
	}

	link := &domain.ParentLink{
		ID:        uuid.New(),
		ParentID:  parentID,
		StudentID: studentID,
		CreatedAt: time.Now(),
	}
	if err := s.repo.Link(ctx, link); err != nil {
		return nil, fmt.Errorf("parents.LinkChild: %w", err)
	}
	return link, nil
}

// UnlinkChild removes the parent→student relationship.
func (s *Service) UnlinkChild(ctx context.Context, parentID, studentID uuid.UUID) error {
	existing, err := s.repo.GetLink(ctx, parentID, studentID)
	if err != nil {
		return fmt.Errorf("parents.UnlinkChild get: %w", err)
	}
	if existing == nil {
		return domain.ErrNotFound
	}
	if err := s.repo.Unlink(ctx, parentID, studentID); err != nil {
		return fmt.Errorf("parents.UnlinkChild: %w", err)
	}
	return nil
}

// ListChildren returns all students linked to the parent.
func (s *Service) ListChildren(ctx context.Context, parentID uuid.UUID) ([]*domain.ChildLink, error) {
	links, err := s.repo.ListChildren(ctx, parentID)
	if err != nil {
		return nil, fmt.Errorf("parents.ListChildren: %w", err)
	}
	return links, nil
}

// assertLinked verifies that parentID is linked to studentID.
func (s *Service) assertLinked(ctx context.Context, parentID, studentID uuid.UUID) error {
	link, err := s.repo.GetLink(ctx, parentID, studentID)
	if err != nil {
		return fmt.Errorf("parents.assertLinked: %w", err)
	}
	if link == nil {
		return domain.ErrForbidden
	}
	return nil
}

// ChildGroups returns groups the child belongs to (read-only for parent).
func (s *Service) ChildGroups(ctx context.Context, parentID, studentID uuid.UUID) ([]*domain.Group, error) {
	if err := s.assertLinked(ctx, parentID, studentID); err != nil {
		return nil, err
	}
	gs, err := s.groupMember.ListGroupsByStudent(ctx, studentID)
	if err != nil {
		return nil, fmt.Errorf("parents.ChildGroups: %w", err)
	}
	return gs, nil
}

// ChildGrades returns grades for a child in a group (parent read-only).
func (s *Service) ChildGrades(ctx context.Context, parentID, studentID, groupID uuid.UUID) ([]*domain.Grade, error) {
	if err := s.assertLinked(ctx, parentID, studentID); err != nil {
		return nil, err
	}
	gs, err := s.grades.ListByGroupStudent(ctx, groupID, studentID)
	if err != nil {
		return nil, fmt.Errorf("parents.ChildGrades: %w", err)
	}
	return gs, nil
}

// ChildAttendance returns attendance records for a child in a group.
func (s *Service) ChildAttendance(ctx context.Context, parentID, studentID, groupID uuid.UUID) ([]*domain.Attendance, error) {
	if err := s.assertLinked(ctx, parentID, studentID); err != nil {
		return nil, err
	}
	list, err := s.attendance.ListByGroupStudent(ctx, groupID, studentID)
	if err != nil {
		return nil, fmt.Errorf("parents.ChildAttendance: %w", err)
	}
	return list, nil
}

// WithHomework подключает задания ребёнка (экран «Задания» у родителя).
func (s *Service) WithHomework(h HomeworkReader) *Service {
	s.homework = h
	return s
}

// ChildAssignments — задания группы и сдача ребёнка.
func (s *Service) ChildAssignments(ctx context.Context, parentID, studentID, groupID uuid.UUID) ([]*domain.ChildAssignment, error) {
	if err := s.assertLinked(ctx, parentID, studentID); err != nil {
		return nil, err
	}
	if err := s.assertInGroup(ctx, studentID, groupID); err != nil {
		return nil, err
	}
	if s.homework == nil {
		return nil, domain.ErrNotFound
	}
	list, err := s.homework.ListForStudent(ctx, groupID, studentID)
	if err != nil {
		return nil, fmt.Errorf("parents.ChildAssignments: %w", err)
	}
	return list, nil
}

// assertInGroup — ребёнок учится в этой группе (иначе родитель видел бы чужие задания).
func (s *Service) assertInGroup(ctx context.Context, studentID, groupID uuid.UUID) error {
	gs, err := s.groupMember.ListGroupsByStudent(ctx, studentID)
	if err != nil {
		return fmt.Errorf("parents.assertInGroup: %w", err)
	}
	for _, g := range gs {
		if g.ID == groupID {
			return nil
		}
	}
	return domain.ErrForbidden
}

// ChildSummary — что видно на карточке ребёнка без захода внутрь, по группам.
func (s *Service) ChildSummary(ctx context.Context, parentID, studentID uuid.UUID, now time.Time) ([]GroupSummaryResponse, error) {
	gs, err := s.ChildGroups(ctx, parentID, studentID)
	if err != nil {
		return nil, err
	}
	teacherIDs := make([]uuid.UUID, len(gs))
	for i, g := range gs {
		teacherIDs[i] = g.TeacherID
	}
	contacts, err := s.repo.TeacherContacts(ctx, teacherIDs)
	if err != nil {
		return nil, fmt.Errorf("parents.ChildSummary teachers: %w", err)
	}
	out := make([]GroupSummaryResponse, 0, len(gs))
	monthAgo := now.AddDate(0, 0, -30)
	for _, g := range gs {
		sum := GroupSummaryResponse{GroupID: g.ID, Name: g.Name, Subject: g.Subject}
		if c, ok := contacts[g.TeacherID]; ok {
			sum.Teacher = &c
		}
		if sum.Schedule, err = s.groupMember.ListSchedule(ctx, g.ID); err != nil {
			return nil, fmt.Errorf("parents.ChildSummary schedule: %w", err)
		}
		members, err := s.groupMember.ListMembers(ctx, g.ID)
		if err != nil {
			return nil, fmt.Errorf("parents.ChildSummary members: %w", err)
		}
		for _, m := range members {
			if m.StudentID == studentID && m.PackageLessons != nil {
				sum.PackageTotal, sum.PackageLeft = m.PackageLessons, m.LessonsLeft
			}
		}
		grades, err := s.grades.ListByGroupStudent(ctx, g.ID, studentID)
		if err != nil {
			return nil, fmt.Errorf("parents.ChildSummary grades: %w", err)
		}
		for _, gr := range grades {
			if sum.LastGrade == nil || gr.GradedAt.After(sum.LastGrade.GradedAt) {
				sum.LastGrade = &LastGradeResponse{Subject: gr.Subject, Value: gr.Value, MaxValue: gr.MaxValue, GradedAt: gr.GradedAt}
			}
		}
		att, err := s.attendance.ListByGroupStudent(ctx, g.ID, studentID)
		if err != nil {
			return nil, fmt.Errorf("parents.ChildSummary attendance: %w", err)
		}
		for _, a := range att {
			if a.LessonDate.Before(monthAgo) {
				continue
			}
			switch a.Status {
			case domain.AttendanceAbsent:
				sum.Absences30d++
			case domain.AttendanceLate:
				sum.Late30d++
			}
		}
		if s.homework != nil {
			hw, err := s.homework.ListForStudent(ctx, g.ID, studentID)
			if err != nil {
				return nil, fmt.Errorf("parents.ChildSummary homework: %w", err)
			}
			for _, a := range hw {
				switch {
				case a.Overdue(now):
					sum.HomeworkOverdue++
				case a.SubmittedAt == nil:
					sum.HomeworkPending++
				}
			}
		}
		out = append(out, sum)
	}
	return out, nil
}
