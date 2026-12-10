package parents

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

// Notifier — уведомление на языке получателя (в приложении и в Telegram).
type Notifier interface {
	Notify(ctx context.Context, userID uuid.UUID, kind string, params map[string]string) error
}

// WithNotifier подключает итог недели родителям.
func (s *Service) WithNotifier(n Notifier) *Service {
	s.notify = n
	return s
}

// Итог недели уходит в воскресенье вечером: неделя закончилась, а родитель
// ещё успевает поговорить с ребёнком до понедельника.
const (
	digestWeekday = time.Sunday
	digestHour    = 19
)

// WeekDigest — неделя ребёнка по всем его группам.
type WeekDigest struct {
	Grades       int
	AvgPercent   float64 // NaN — оценок не было
	Absences     int
	Late         int
	Overdue      int      // задания со сроком на этой неделе или раньше (до 30 дней), не сданы
	Packages     []string // «English A1 7/8» по группам с абонементом
	GroupsActive int
}

// weekStart — понедельник 00:00 недели, в которую попадает t (в loc).
func weekStart(t time.Time) time.Time {
	y, m, d := t.Date()
	day := time.Date(y, m, d, 0, 0, 0, 0, t.Location())
	return day.AddDate(0, 0, -((int(day.Weekday()) + 6) % 7))
}

// ChildWeek считает неделю [from, to) ребёнка. now — для «просрочено».
func (s *Service) ChildWeek(ctx context.Context, studentID uuid.UUID, from, to, now time.Time) (*WeekDigest, error) {
	groups, err := s.groupMember.ListGroupsByStudent(ctx, studentID)
	if err != nil {
		return nil, fmt.Errorf("parents.ChildWeek groups: %w", err)
	}
	wd := &WeekDigest{AvgPercent: math.NaN(), GroupsActive: len(groups)}
	sum := 0.0
	for _, g := range groups {
		grades, err := s.grades.ListByGroupStudent(ctx, g.ID, studentID)
		if err != nil {
			return nil, fmt.Errorf("parents.ChildWeek grades: %w", err)
		}
		for _, gr := range grades {
			if gr.GradedAt.Before(from) || !gr.GradedAt.Before(to) || gr.MaxValue <= 0 {
				continue
			}
			wd.Grades++
			sum += gr.Value * 100 / gr.MaxValue
		}
		att, err := s.attendance.ListByGroupStudent(ctx, g.ID, studentID)
		if err != nil {
			return nil, fmt.Errorf("parents.ChildWeek attendance: %w", err)
		}
		for _, a := range att {
			if a.LessonDate.Before(from) || !a.LessonDate.Before(to) {
				continue
			}
			switch a.Status {
			case domain.AttendanceAbsent:
				wd.Absences++
			case domain.AttendanceLate:
				wd.Late++
			}
		}
		if s.homework != nil {
			hw, err := s.homework.ListForStudent(ctx, g.ID, studentID)
			if err != nil {
				return nil, fmt.Errorf("parents.ChildWeek homework: %w", err)
			}
			for _, a := range hw {
				// Старые долги не тянем вечно: только сроки за последние 30 дней.
				if a.Overdue(now) && a.DueDate.After(now.AddDate(0, 0, -30)) {
					wd.Overdue++
				}
			}
		}
		members, err := s.groupMember.ListMembers(ctx, g.ID)
		if err != nil {
			return nil, fmt.Errorf("parents.ChildWeek members: %w", err)
		}
		for _, m := range members {
			if m.StudentID == studentID && m.PackageLessons != nil && m.LessonsLeft != nil {
				wd.Packages = append(wd.Packages, fmt.Sprintf("%s %d/%d", g.Name, max(*m.LessonsLeft, 0), *m.PackageLessons))
			}
		}
	}
	if wd.Grades > 0 {
		wd.AvgPercent = sum / float64(wd.Grades)
	}
	return wd, nil
}

// SendWeeklyDigests рассылает итог недели, если в loc сейчас воскресенье
// после 19:00. Каждой паре «родитель — ребёнок» — один раз за неделю.
// Возвращает, сколько отправлено.
func (s *Service) SendWeeklyDigests(ctx context.Context, now time.Time, loc *time.Location) (int, error) {
	local := now.In(loc)
	if s.notify == nil || local.Weekday() != digestWeekday || local.Hour() < digestHour {
		return 0, nil
	}
	from := weekStart(local)
	to := from.AddDate(0, 0, 7)
	links, err := s.repo.ListAllChildren(ctx)
	if err != nil {
		return 0, err
	}
	sent := 0
	for _, l := range links {
		wd, err := s.ChildWeek(ctx, l.StudentID, from, to, now)
		if err != nil {
			return sent, err
		}
		if wd.GroupsActive == 0 {
			continue // ребёнок ещё ни в одной группе — рассказывать нечего
		}
		ok, err := s.repo.ClaimDigest(ctx, l.ParentID, l.StudentID, from)
		if err != nil {
			return sent, err
		}
		if !ok {
			continue
		}
		if err := s.notify.Notify(ctx, l.ParentID, "weekly_digest", digestParams(l.StudentName, from, to, wd)); err != nil {
			return sent, fmt.Errorf("parents.SendWeeklyDigests notify: %w", err)
		}
		sent++
	}
	return sent, nil
}

func digestParams(student string, from, to time.Time, wd *WeekDigest) map[string]string {
	avg, pkg := "—", "—"
	if !math.IsNaN(wd.AvgPercent) {
		avg = fmt.Sprintf("%.0f%%", wd.AvgPercent)
	}
	if len(wd.Packages) > 0 {
		pkg = strings.Join(wd.Packages, ", ")
	}
	return map[string]string{
		"student":  student,
		"week":     from.Format("02.01") + "–" + to.AddDate(0, 0, -1).Format("02.01"),
		"grades":   fmt.Sprint(wd.Grades),
		"avg":      avg,
		"absences": fmt.Sprint(wd.Absences),
		"late":     fmt.Sprint(wd.Late),
		"overdue":  fmt.Sprint(wd.Overdue),
		"package":  pkg,
	}
}

// RunWeeklyDigests раз в 10 минут проверяет, не пора ли разослать итоги
// недели. Блокирует до отмены ctx.
func (s *Service) RunWeeklyDigests(ctx context.Context, log *slog.Logger, loc *time.Location) {
	t := time.NewTicker(10 * time.Minute)
	defer t.Stop()
	for {
		if n, err := s.SendWeeklyDigests(ctx, time.Now(), loc); err != nil {
			log.Error("weekly digests failed", slog.String("err", err.Error()))
		} else if n > 0 {
			log.Info("weekly digests", slog.Int("sent", n))
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
