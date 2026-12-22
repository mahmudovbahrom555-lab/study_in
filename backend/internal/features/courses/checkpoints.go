package courses

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/quizzes"
)

// Вопросы внутри видео (этап 2): репетитор пишет их текстом, как тест, только
// вопрос начинается с минуты: «02:15 Что проверить?» и варианты «a) *Масло».
// Видео на этой минуте останавливается; дальше — после верного ответа.

const (
	problemNoTime   = "no_time"  // у вопроса нет минуты «мм:сс»
	problemNotOne   = "not_one"  // нужен ровно один верный вариант
	problemPastEnd  = "past_end" // минута позже конца видео
	timedNumberBase = 900        // номера вопросов с минутой при разборе — не пересекутся с номерами из текста
)

// reTimed — строка вопроса с минутой: «2:15 …», «02:15 …», «1:02:15 …».
var reTimed = regexp.MustCompile(`^\s*(?:(\d{1,2}):)?(\d{1,2}):([0-5]\d)\s+(\S.*)$`)

var (
	errCheckpoints = domain.NewError("CHECKPOINTS_INVALID", "fix the questions marked with problems", domain.ErrValidation)
	errNotReached  = domain.NewError("CHECKPOINT_NOT_REACHED", "watch the video up to the question first", domain.ErrForbidden)
)

// ParsedCheckpoint — вопрос из текста и где в видео он стоит.
type ParsedCheckpoint struct {
	AtSec    int                    `json:"at_sec"`
	Body     string                 `json:"body"`
	Options  []quizzes.ParsedOption `json:"options"`
	Problems []string               `json:"problems,omitempty"`
}

// CheckpointView — вопрос глазами ученика: без отметки верного.
type CheckpointView struct {
	ID      uuid.UUID    `json:"id"`
	AtSec   int          `json:"at_sec"`
	Body    string       `json:"body"`
	Options []OptionView `json:"options"`
	Passed  bool         `json:"passed"`
}

type OptionView struct {
	ID   uuid.UUID `json:"id"`
	Body string    `json:"body"`
}

// ParseCheckpoints разбирает текст репетитора; durationSec > 0 — проверить,
// что вопросы не позже конца видео. Вопросы — по порядку минут.
func ParseCheckpoints(text string, durationSec int) []ParsedCheckpoint {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	at := map[int]int{} // номер для разбора → секунда
	for i, line := range lines {
		m := reTimed.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		h, _ := strconv.Atoi(m[1])
		mm, _ := strconv.Atoi(m[2])
		ss, _ := strconv.Atoi(m[3])
		n := timedNumberBase + len(at)
		at[n] = h*3600 + mm*60 + ss
		lines[i] = fmt.Sprintf("%d. %s", n, m[4])
	}
	parsed := quizzes.ParseQuizText(strings.Join(lines, "\n"))
	out := make([]ParsedCheckpoint, 0, len(parsed))
	for _, q := range parsed {
		cp := ParsedCheckpoint{Body: q.Body, Options: q.Options}
		sec, timed := at[q.Number]
		cp.AtSec = sec
		if !timed {
			cp.Problems = append(cp.Problems, problemNoTime)
		}
		correct := 0
		for _, o := range q.Options {
			if o.IsCorrect {
				correct++
			}
		}
		if q.Kind != domain.QuestionSingle || len(q.Options) < 2 || correct != 1 {
			cp.Problems = append(cp.Problems, problemNotOne)
		}
		if durationSec > 0 && sec >= durationSec {
			cp.Problems = append(cp.Problems, problemPastEnd)
		}
		out = append(out, cp)
	}
	slices.SortStableFunc(out, func(a, b ParsedCheckpoint) int { return a.AtSec - b.AtSec })
	return out
}

// SetCheckpoints заменяет вопросы урока текстом; dryRun — только разбор.
// С ошибками не сохраняется. Замена стирает ответы учеников на старые вопросы.
func (s *Service) SetCheckpoints(ctx context.Context, groupID, courseID, lessonID, userID uuid.UUID, text string, dryRun bool) ([]ParsedCheckpoint, error) {
	if _, err := s.owned(ctx, groupID, courseID, userID); err != nil {
		return nil, err
	}
	l, _, err := s.lesson(ctx, courseID, lessonID)
	if err != nil {
		return nil, err
	}
	parsed := ParseCheckpoints(text, l.DurationSec)
	if dryRun {
		return parsed, nil
	}
	var cps []*domain.LessonCheckpoint
	var opts []*domain.CheckpointOption
	for _, p := range parsed {
		if len(p.Problems) > 0 {
			return parsed, errCheckpoints
		}
		cp := &domain.LessonCheckpoint{ID: uuid.New(), LessonID: l.ID, AtSec: p.AtSec, Body: p.Body}
		cps = append(cps, cp)
		for i, o := range p.Options {
			opts = append(opts, &domain.CheckpointOption{ID: uuid.New(), CheckpointID: cp.ID, Position: i, Body: o.Body, IsCorrect: o.IsCorrect})
		}
	}
	if err := s.repo.ReplaceCheckpoints(ctx, l.ID, cps, opts); err != nil {
		return nil, err
	}
	return parsed, nil
}

// CheckpointsText — вопросы урока тем же текстом, что вставлял репетитор
// (чтобы поправить и сохранить заново).
func (s *Service) CheckpointsText(ctx context.Context, groupID, courseID, lessonID, userID uuid.UUID) (string, error) {
	if _, err := s.owned(ctx, groupID, courseID, userID); err != nil {
		return "", err
	}
	if _, _, err := s.lesson(ctx, courseID, lessonID); err != nil {
		return "", err
	}
	cps, opts, err := s.checkpoints(ctx, courseID)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, cp := range cps[lessonID] {
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "%s %s\n", clock(cp.AtSec), cp.Body)
		for i, o := range opts[cp.ID] {
			mark := ""
			if o.IsCorrect {
				mark = "*"
			}
			fmt.Fprintf(&b, "%c) %s%s\n", 'a'+i, mark, o.Body)
		}
	}
	return b.String(), nil
}

// clock: 135 → «02:15», 3735 → «1:02:15».
func clock(sec int) string {
	if sec >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", sec/3600, sec%3600/60, sec%60)
	}
	return fmt.Sprintf("%02d:%02d", sec/60, sec%60)
}

// checkpoints — вопросы курса по урокам (по минутам) и варианты по вопросам.
func (s *Service) checkpoints(ctx context.Context, courseID uuid.UUID) (map[uuid.UUID][]*domain.LessonCheckpoint, map[uuid.UUID][]*domain.CheckpointOption, error) {
	cps, err := s.repo.ListCheckpoints(ctx, courseID)
	if err != nil {
		return nil, nil, err
	}
	opts, err := s.repo.ListCheckpointOptions(ctx, courseID)
	if err != nil {
		return nil, nil, err
	}
	byLesson := map[uuid.UUID][]*domain.LessonCheckpoint{}
	for _, cp := range cps {
		byLesson[cp.LessonID] = append(byLesson[cp.LessonID], cp)
	}
	byCP := map[uuid.UUID][]*domain.CheckpointOption{}
	for _, o := range opts {
		byCP[o.CheckpointID] = append(byCP[o.CheckpointID], o)
	}
	return byLesson, byCP, nil
}

// gate — до какой секунды можно досмотреть урок: до первого вопроса без
// верного ответа; -1 — все вопросы пройдены (или их нет).
func gate(cps []*domain.LessonCheckpoint, passed map[uuid.UUID]bool) int {
	for _, cp := range cps {
		if !passed[cp.ID] {
			return cp.AtSec
		}
	}
	return -1
}

// AnswerCheckpoint — ответ ученика на вопрос в видео. Верно — вопрос пройден;
// если видео уже досмотрено и вопросов не осталось, урок пройден.
func (s *Service) AnswerCheckpoint(ctx context.Context, groupID, courseID, lessonID, checkpointID, userID, optionID uuid.UUID) (bool, *LessonView, error) {
	_, owner, err := s.course(ctx, groupID, courseID, userID)
	if err != nil {
		return false, nil, err
	}
	if owner {
		return false, nil, domain.ErrForbidden
	}
	l, lessons, err := s.lesson(ctx, courseID, lessonID)
	if err != nil {
		return false, nil, err
	}
	progress, err := s.repo.ListProgress(ctx, courseID, userID)
	if err != nil {
		return false, nil, err
	}
	if locked(lessons, l.ID, progress) {
		return false, nil, errLocked
	}
	cps, opts, err := s.checkpoints(ctx, courseID)
	if err != nil {
		return false, nil, err
	}
	i := slices.IndexFunc(cps[l.ID], func(c *domain.LessonCheckpoint) bool { return c.ID == checkpointID })
	if i < 0 {
		return false, nil, domain.ErrNotFound
	}
	cp := cps[l.ID][i]
	now := s.now()
	// Дошёл ли до вопроса: «досмотрено» и время с последнего отчёта плеера.
	cur := progress[l.ID]
	reach := grace
	if cur != nil {
		reach += cur.WatchedSec + int(now.Sub(cur.UpdatedAt).Seconds())
	}
	if reach < cp.AtSec {
		return false, nil, errNotReached
	}
	j := slices.IndexFunc(opts[cp.ID], func(o *domain.CheckpointOption) bool { return o.ID == optionID })
	if j < 0 {
		return false, nil, domain.ErrNotFound
	}
	if !opts[cp.ID][j].IsCorrect {
		return false, nil, nil
	}
	if err := s.repo.SavePass(ctx, cp.ID, userID, now); err != nil {
		return false, nil, err
	}
	passed, err := s.repo.ListPasses(ctx, courseID, userID)
	if err != nil {
		return false, nil, err
	}
	if cur != nil && cur.CompletedAt == nil && done(l, cur.WatchedSec, cps[l.ID], passed) {
		cur.CompletedAt = &now
		if err := s.repo.SaveProgress(ctx, cur); err != nil {
			return false, nil, err
		}
	}
	v := lessonView(l, cur, cps[l.ID], opts, passed)
	return true, &v, nil
}

// done — урок пройден: досмотрен до конца и все вопросы в нём пройдены.
func done(l *domain.CourseLesson, watched int, cps []*domain.LessonCheckpoint, passed map[uuid.UUID]bool) bool {
	return l.DurationSec > 0 && watched >= l.DurationSec-endSlack && gate(cps, passed) < 0
}

// locked — урок закрыт: какой-то предыдущий не пройден.
func locked(lessons []*domain.CourseLesson, lessonID uuid.UUID, progress map[uuid.UUID]*domain.LessonProgress) bool {
	for _, prev := range lessons {
		if prev.ID == lessonID {
			return false
		}
		if p := progress[prev.ID]; p == nil || p.CompletedAt == nil {
			return true
		}
	}
	return false
}

// lessonView — урок с прогрессом и вопросами (без отметки верных).
func lessonView(l *domain.CourseLesson, p *domain.LessonProgress, cps []*domain.LessonCheckpoint,
	opts map[uuid.UUID][]*domain.CheckpointOption, passed map[uuid.UUID]bool) LessonView {
	v := LessonView{ID: l.ID, Title: l.Title, YouTubeID: l.YouTubeID, DurationSec: l.DurationSec,
		Checkpoints: []CheckpointView{}, Files: []FileView{}}
	if p != nil {
		v.WatchedSec, v.Completed = p.WatchedSec, p.CompletedAt != nil
	}
	for _, cp := range cps {
		cv := CheckpointView{ID: cp.ID, AtSec: cp.AtSec, Body: cp.Body, Passed: passed[cp.ID]}
		for _, o := range opts[cp.ID] {
			cv.Options = append(cv.Options, OptionView{ID: o.ID, Body: o.Body})
		}
		v.Checkpoints = append(v.Checkpoints, cv)
	}
	return v
}
