// Package lessons — события вокруг занятий по расписанию группы: напоминание
// ученикам за час и «опаздываю / не приду» от ученика репетитору.
package lessons

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

// remindBefore — за сколько до начала напоминаем; remindWindow — ширина окна
// проверки (раз в минуту, с запасом на задержки; дубли отсекает база).
const (
	remindBefore = time.Hour
	remindWindow = 5 * time.Minute
)

// DueLesson — занятие из расписания, о котором пора напомнить.
type DueLesson struct {
	GroupID   uuid.UUID `db:"group_id"`
	GroupName string    `db:"group_name"`
	StartTime string    `db:"start_time"` // «ЧЧ:ММ»
}

type Repository interface {
	// DueLessons — занятия дня недели weekday (1 — понедельник) с началом в [from, to).
	DueLessons(ctx context.Context, weekday int, from, to string) ([]DueLesson, error)
	// ClaimReminder отмечает напоминание; false — уже было.
	ClaimReminder(ctx context.Context, groupID uuid.UUID, date time.Time, start string) (bool, error)
	StudentIDs(ctx context.Context, groupID uuid.UUID) ([]uuid.UUID, error)
	// ClaimNotice отмечает «опаздываю/не приду»; false — сегодня уже было.
	ClaimNotice(ctx context.Context, groupID, studentID uuid.UUID, date time.Time, kind string) (bool, error)
	// MemberGroup — группа, если ученик в ней состоит (иначе nil).
	MemberGroup(ctx context.Context, groupID, studentID uuid.UUID) (*domain.Group, error)
	UserName(ctx context.Context, id uuid.UUID) (string, error)
}

// Notifier — модуль notifications (текст на языке получателя, приложение + Telegram).
type Notifier interface {
	Notify(ctx context.Context, userID uuid.UUID, kind string, params map[string]string) error
}

type Service struct {
	repo   Repository
	notify Notifier
	loc    *time.Location
}

func NewService(repo Repository, n Notifier) *Service {
	loc, err := time.LoadLocation("Asia/Tashkent")
	if err != nil {
		loc = time.FixedZone("UZT", 5*3600)
	}
	return &Service{repo: repo, notify: n, loc: loc}
}

// dateOnly — календарный день по Ташкенту как DATE.
func (s *Service) dateOnly(t time.Time) time.Time {
	y, m, d := t.In(s.loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// SendReminders — «урок через час» всем ученикам групп, у которых занятие
// начинается через 60–65 минут. Возвращает число напомненных занятий.
func (s *Service) SendReminders(ctx context.Context, now time.Time) (int, error) {
	from := now.In(s.loc).Add(remindBefore)
	to := from.Add(remindWindow)
	if to.Day() != from.Day() {
		return 0, nil // окно через полночь: таких занятий у репетиторов нет
	}
	wd := int(from.Weekday())
	if wd == 0 {
		wd = 7
	}
	due, err := s.repo.DueLessons(ctx, wd, from.Format("15:04"), to.Format("15:04"))
	if err != nil {
		return 0, err
	}
	sent := 0
	date := s.dateOnly(from)
	for _, l := range due {
		ok, err := s.repo.ClaimReminder(ctx, l.GroupID, date, l.StartTime)
		if err != nil || !ok {
			continue
		}
		ids, err := s.repo.StudentIDs(ctx, l.GroupID)
		if err != nil {
			continue
		}
		for _, id := range ids {
			if err := s.notify.Notify(ctx, id, "lesson_soon", map[string]string{"group": l.GroupName, "time": l.StartTime, "group_id": l.GroupID.String()}); err != nil {
				slog.WarnContext(ctx, "lesson reminder failed", slog.Any("err", err))
			}
		}
		sent++
	}
	return sent, nil
}

var errBadNoticeKind = domain.NewError("BAD_NOTICE", "kind must be late or absent", domain.ErrValidation)

// Notice — ученик сообщает репетитору «опаздываю» или «не приду» на сегодня.
// Повтор того же вида в тот же день молча игнорируется.
func (s *Service) Notice(ctx context.Context, groupID, studentID uuid.UUID, kind string) error {
	if kind != "late" && kind != "absent" {
		return errBadNoticeKind
	}
	g, err := s.repo.MemberGroup(ctx, groupID, studentID)
	if err != nil {
		return fmt.Errorf("lessons.Notice group: %w", err)
	}
	if g == nil {
		return domain.ErrForbidden
	}
	now := time.Now()
	ok, err := s.repo.ClaimNotice(ctx, groupID, studentID, s.dateOnly(now), kind)
	if err != nil {
		return fmt.Errorf("lessons.Notice claim: %w", err)
	}
	if !ok {
		return nil
	}
	name, _ := s.repo.UserName(ctx, studentID)
	return s.notify.Notify(ctx, g.TeacherID, "student_"+kind, map[string]string{
		"student": name, "group": g.Name, "date": now.In(s.loc).Format("02.01.2006"),
		"group_id": g.ID.String(), "student_id": studentID.String(),
	})
}

// Run — раз в минуту проверяет, кому пора напомнить. Блокирует до отмены ctx.
func (s *Service) Run(ctx context.Context, log *slog.Logger) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		if n, err := s.SendReminders(ctx, time.Now()); err != nil {
			log.Error("lesson reminders failed", slog.String("err", err.Error()))
		} else if n > 0 {
			log.Info("lesson reminders", slog.Int("lessons", n))
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
