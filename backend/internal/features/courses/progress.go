package courses

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

// Прогресс учеников для центра (этап 5): кто где остановился, сдал ли
// итоговый тест, получил ли сертификат, когда занимался последний раз.

// StudentProgress — ученик группы в курсе.
type StudentProgress struct {
	StudentID    uuid.UUID  `json:"student_id"`
	Name         string     `json:"name"`
	Done         int        `json:"done"`
	Total        int        `json:"total"`
	Current      string     `json:"current,omitempty"`       // первый непройденный урок
	FinalPercent *int       `json:"final_percent,omitempty"` // лучшая попытка итогового теста
	FinalPassed  bool       `json:"final_passed"`
	Completed    bool       `json:"completed"`
	Certificate  string     `json:"certificate,omitempty"`
	LastActivity *time.Time `json:"last_activity,omitempty"`
}

// Progress — все ученики группы по курсу (только репетитору), по имени.
func (s *Service) Progress(ctx context.Context, groupID, courseID, userID uuid.UUID) ([]StudentProgress, error) {
	c, err := s.owned(ctx, groupID, courseID, userID)
	if err != nil {
		return nil, err
	}
	members, err := s.groups.ListMembers(ctx, groupID)
	if err != nil {
		return nil, err
	}
	lessons, err := s.repo.ListLessons(ctx, courseID)
	if err != nil {
		return nil, err
	}
	rows, err := s.repo.ListCourseProgress(ctx, courseID)
	if err != nil {
		return nil, err
	}
	certs, err := s.repo.ListCertificates(ctx, courseID)
	if err != nil {
		return nil, err
	}
	best, err := s.finalScores(ctx, c, nil)
	if err != nil {
		return nil, err
	}
	byStudent := map[uuid.UUID]map[uuid.UUID]*domain.LessonProgress{}
	for _, p := range rows {
		if byStudent[p.StudentID] == nil {
			byStudent[p.StudentID] = map[uuid.UUID]*domain.LessonProgress{}
		}
		byStudent[p.StudentID][p.LessonID] = p
	}
	certOf := map[uuid.UUID]string{}
	for _, ct := range certs {
		certOf[ct.StudentID] = ct.Number
	}
	out := make([]StudentProgress, 0, len(members))
	for _, m := range members {
		sp := StudentProgress{StudentID: m.StudentID, Name: m.Name, Total: len(lessons), Certificate: certOf[m.StudentID]}
		for _, l := range lessons {
			p := byStudent[m.StudentID][l.ID]
			if p != nil && (sp.LastActivity == nil || p.UpdatedAt.After(*sp.LastActivity)) {
				sp.LastActivity = &p.UpdatedAt
			}
			if p != nil && p.CompletedAt != nil {
				sp.Done++
			} else if sp.Current == "" {
				sp.Current = l.Title
			}
		}
		if pct, ok := best[m.StudentID]; ok {
			sp.FinalPercent = &pct
			sp.FinalPassed = pct >= c.PassPercent
		}
		sp.Completed = sp.Total > 0 && sp.Done == sp.Total && (c.FinalQuizID == nil || sp.FinalPassed)
		out = append(out, sp)
	}
	slices.SortStableFunc(out, func(a, b StudentProgress) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
}

// finalScores — лучший процент итогового теста по ученикам (законченные
// попытки); studentID — только этот ученик, nil — все.
func (s *Service) finalScores(ctx context.Context, c *domain.Course, studentID *uuid.UUID) (map[uuid.UUID]int, error) {
	best := map[uuid.UUID]int{}
	if c.FinalQuizID == nil || s.quizzes == nil {
		return best, nil
	}
	attempts, err := s.quizzes.ListAttempts(ctx, *c.FinalQuizID, studentID)
	if err != nil {
		return nil, err
	}
	for _, a := range attempts {
		if a.Score == nil || a.MaxScore <= 0 {
			continue
		}
		p := int(*a.Score) * 100 / int(a.MaxScore)
		if old, ok := best[a.StudentID]; !ok || p > old {
			best[a.StudentID] = p
		}
	}
	return best, nil
}
