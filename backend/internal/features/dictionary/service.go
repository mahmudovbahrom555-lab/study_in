// Package dictionary — «Мой словарь»: слова, которые ученик добавляет сам, их
// проверка парами и отчёт репетитору (docs/design/DICTIONARY.md).
package dictionary

import (
	"context"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

// Repository — хранение слов учеников.
type Repository interface {
	Add(ctx context.Context, w *domain.StudentWord) error // ErrWordExists — уже есть
	List(ctx context.Context, studentID uuid.UUID) ([]*domain.StudentWord, error)
	Count(ctx context.Context, studentID uuid.UUID) (int, error)
	Delete(ctx context.Context, id, studentID uuid.UUID) (bool, error)
	// Update — новое слово/перевод и прогресс; ErrWordExists — слово уже есть.
	Update(ctx context.Context, w *domain.StudentWord) error
	SaveProgress(ctx context.Context, w *domain.StudentWord) error
	// Summaries — итоги по ученикам группы; since — начало «за 7 дней».
	Summaries(ctx context.Context, studentIDs []uuid.UUID, since time.Time) (map[uuid.UUID]Summary, error)
	// Weeks — сколько слов группа добавила и выучила по неделям с from.
	Weeks(ctx context.Context, studentIDs []uuid.UUID, from time.Time) ([]Week, error)
	// CachedLookup — перевод из общей базы (nil — слова там нет).
	CachedLookup(ctx context.Context, word, lang string) (*Lookup, error)
	SaveLookup(ctx context.Context, word, lang string, l *Lookup) error
}

// GroupChecker — группы: чья, кто в ней.
type GroupChecker interface {
	GetGroupByID(ctx context.Context, id uuid.UUID) (*domain.Group, error)
	GetMember(ctx context.Context, groupID, userID uuid.UUID) (*domain.GroupMember, error)
	ListMembers(ctx context.Context, groupID uuid.UUID) ([]*domain.GroupMemberDetail, error)
}

// Translator — переводы слова и «похожие» неверные (ИИ). Ошибка — ученик
// пишет перевод сам.
type Translator interface {
	Lookup(ctx context.Context, studentID uuid.UUID, role domain.Role, word, lang string) (*Lookup, error)
}

// Lookup — что предложить ученику при добавлении слова.
type Lookup struct {
	Translations []string `json:"translations"`
	Decoys       []string `json:"decoys"`
}

// XPAwarder — очки ученику за занятие: засчитывает день в серию.
type XPAwarder interface {
	AwardXP(ctx context.Context, studentID uuid.UUID, amount int, reason string) error
}

// Summary — словарь одного ученика глазами репетитора.
type Summary struct {
	Words   int `db:"words" json:"words"`
	Added7d int `db:"added_7d" json:"added_7d"`
	Learned int `db:"learned" json:"learned"`
	// Answered7d — сколько слов ученик проверял за 7 дней: учит ли вообще.
	Answered7d int `db:"answered_7d" json:"answered_7d"`
}

// Week — неделя группы: начало (понедельник) и сколько слов добавлено и
// выучено (выученное сейчас, по дню, когда стало выученным).
type Week struct {
	Start   time.Time `db:"week" json:"week"`
	Added   int       `db:"added" json:"added"`
	Learned int       `db:"learned" json:"learned"`
}

const (
	learnedStreak = 3    // правильных ответов в разные дни подряд
	maxWords      = 2000 // слов у одного ученика
	roundSize     = 5    // слов в одной проверке парами
	roundDecoys   = 2    // лишних переводов справа
	maxDecoys     = 5
	maxAnswers    = 20
	weeksInReport = 8
)

var (
	ErrWordExists = domain.NewError("WORD_EXISTS", "this word is already in the dictionary", domain.ErrConflict)
	errWordFull   = domain.NewError("DICTIONARY_FULL", "the dictionary is full (2000 words)", domain.ErrValidation)
	errWord       = domain.NewError("VALIDATION", "word (up to 100 characters) and translation (up to 200) are required", domain.ErrValidation)
)

type Service struct {
	repo   Repository
	groups GroupChecker
	tr     Translator // nil — переводы не подсказываются
	xp     XPAwarder  // nil — без очков
	now    func() time.Time
}

func NewService(repo Repository, groups GroupChecker) *Service {
	return &Service{repo: repo, groups: groups, now: time.Now}
}

// WithTranslator подключает подбор перевода (ИИ).
func (s *Service) WithTranslator(t Translator) *Service {
	s.tr = t
	return s
}

// WithXP начисляет очки за правильные ответы.
func (s *Service) WithXP(x XPAwarder) *Service {
	s.xp = x
	return s
}

// WordView — слово с процентом: 0, 33, 67 или 100.
type WordView struct {
	*domain.StudentWord
	Percent int
	Learned bool
}

func view(w *domain.StudentWord) WordView {
	return WordView{StudentWord: w, Percent: (min(w.Streak, learnedStreak)*100 + learnedStreak/2) / learnedStreak, Learned: w.LearnedAt != nil}
}

func views(ws []*domain.StudentWord) []WordView {
	out := make([]WordView, len(ws))
	for i, w := range ws {
		out[i] = view(w)
	}
	return out
}

// Lookup — переводы и «похожие» для нового слова. lang — язык приложения:
// uz — на узбекский, иначе на русский.
func (s *Service) Lookup(ctx context.Context, studentID uuid.UUID, role domain.Role, word, lang string) (*Lookup, error) {
	word = strings.TrimSpace(word)
	if word == "" || len([]rune(word)) > 100 {
		return nil, errWord
	}
	if lang != "uz" {
		lang = "ru"
	}
	// Общая база: слово уже переводили — сразу и без ИИ (и без лимита).
	key := strings.ToLower(strings.Join(strings.Fields(word), " "))
	if l, err := s.repo.CachedLookup(ctx, key, lang); err != nil || l != nil {
		return l, err
	}
	if s.tr == nil {
		return nil, domain.ErrForbidden
	}
	l, err := s.tr.Lookup(ctx, studentID, role, word, lang)
	if err != nil {
		return nil, err
	}
	if err := s.repo.SaveLookup(ctx, key, lang, l); err != nil {
		return nil, err
	}
	return l, nil
}

// clean — непустые строки без переносов, без повторов и без самого перевода.
func clean(decoys []string, translation string) string {
	var out []string
	for _, d := range decoys {
		d = strings.Join(strings.Fields(d), " ")
		if d == "" || len([]rune(d)) > 200 || strings.EqualFold(d, translation) ||
			slices.ContainsFunc(out, func(o string) bool { return strings.EqualFold(o, d) }) {
			continue
		}
		out = append(out, d)
		if len(out) == maxDecoys {
			break
		}
	}
	return strings.Join(out, "\n")
}

// Add — слово в словарь ученика.
func (s *Service) Add(ctx context.Context, studentID uuid.UUID, word, translation string, decoys []string) (*WordView, error) {
	word = strings.Join(strings.Fields(word), " ")
	translation = strings.Join(strings.Fields(translation), " ")
	if word == "" || translation == "" || len([]rune(word)) > 100 || len([]rune(translation)) > 200 {
		return nil, errWord
	}
	n, err := s.repo.Count(ctx, studentID)
	if err != nil {
		return nil, err
	}
	if n >= maxWords {
		return nil, errWordFull
	}
	w := &domain.StudentWord{
		ID: uuid.New(), StudentID: studentID, Word: word, Translation: translation,
		Decoys: clean(decoys, translation), CreatedAt: s.now(),
	}
	if err := s.repo.Add(ctx, w); err != nil {
		return nil, err
	}
	v := view(w)
	return &v, nil
}

// List — словарь ученика, новые сверху.
func (s *Service) List(ctx context.Context, studentID uuid.UUID) ([]WordView, error) {
	ws, err := s.repo.List(ctx, studentID)
	if err != nil {
		return nil, err
	}
	return views(ws), nil
}

// Edit — ученик исправил слово или перевод. Пара стала другой — прогресс с
// нуля, иначе процент был бы нечестным. Новое слово — «похожие» от старого не
// годятся, проверка возьмёт переводы других слов.
func (s *Service) Edit(ctx context.Context, studentID, id uuid.UUID, word, translation string) (*WordView, error) {
	word = strings.Join(strings.Fields(word), " ")
	translation = strings.Join(strings.Fields(translation), " ")
	if word == "" || translation == "" || len([]rune(word)) > 100 || len([]rune(translation)) > 200 {
		return nil, errWord
	}
	ws, err := s.repo.List(ctx, studentID)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(ws, func(w *domain.StudentWord) bool { return w.ID == id })
	if i < 0 {
		return nil, domain.ErrNotFound
	}
	w := ws[i]
	if w.Word == word && w.Translation == translation {
		v := view(w)
		return &v, nil
	}
	if !strings.EqualFold(w.Word, word) {
		w.Decoys = ""
	}
	w.Word, w.Translation = word, translation
	w.Decoys = clean(strings.Split(w.Decoys, "\n"), translation)
	w.Streak, w.LastCorrectOn, w.LearnedAt = 0, nil, nil
	if err := s.repo.Update(ctx, w); err != nil {
		return nil, err
	}
	v := view(w)
	return &v, nil
}

func (s *Service) Delete(ctx context.Context, studentID, id uuid.UUID) error {
	ok, err := s.repo.Delete(ctx, id, studentID)
	if err != nil {
		return err
	}
	if !ok {
		return domain.ErrNotFound
	}
	return nil
}

// Round — проверка парами: слова и перемешанные переводы с лишними.
type Round struct {
	Words   []RoundWord
	Choices []string
}

// RoundWord — слово слева и его перевод: приложение сразу показывает, верна
// ли пара.
type RoundWord struct {
	ID          uuid.UUID
	Word        string
	Translation string
}

// day — календарный день ученика. Узбекистан — UTC+5 без перехода на летнее
// время; день меняется в полночь по Ташкенту.
var tashkent = time.FixedZone("UZT", 5*60*60)

func day(t time.Time) time.Time {
	y, m, d := t.In(tashkent).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// NextRound — до 5 слов: сначала невыученные и не отвеченные верно сегодня
// (меньшая серия — раньше), потом выученные для повторения. Меньше двух
// слов — проверять нечего (nil).
func (s *Service) NextRound(ctx context.Context, studentID uuid.UUID) (*Round, error) {
	ws, err := s.repo.List(ctx, studentID)
	if err != nil {
		return nil, err
	}
	today := day(s.now())
	doneToday := func(w *domain.StudentWord) bool {
		return w.LastCorrectOn != nil && !day(*w.LastCorrectOn).Before(today)
	}
	var fresh, review []*domain.StudentWord
	for _, w := range ws {
		switch {
		case doneToday(w):
		case w.LearnedAt == nil:
			fresh = append(fresh, w)
		default:
			review = append(review, w)
		}
	}
	rand.Shuffle(len(fresh), func(i, j int) { fresh[i], fresh[j] = fresh[j], fresh[i] })
	slices.SortStableFunc(fresh, func(a, b *domain.StudentWord) int { return a.Streak - b.Streak })
	rand.Shuffle(len(review), func(i, j int) { review[i], review[j] = review[j], review[i] })
	pick := slices.Concat(fresh, review)
	if len(pick) > roundSize {
		pick = pick[:roundSize]
	}
	if len(pick) < 2 {
		return nil, nil
	}

	r := &Round{}
	taken := map[string]bool{}
	for _, w := range pick {
		r.Words = append(r.Words, RoundWord{ID: w.ID, Word: w.Word, Translation: w.Translation})
		r.Choices = append(r.Choices, w.Translation)
		taken[strings.ToLower(w.Translation)] = true
	}
	// Лишние: «похожие» этих слов, а без них — переводы других слов ученика.
	var extra []string
	for _, w := range pick {
		extra = append(extra, strings.Split(w.Decoys, "\n")...)
	}
	rand.Shuffle(len(extra), func(i, j int) { extra[i], extra[j] = extra[j], extra[i] })
	for _, w := range ws {
		extra = append(extra, w.Translation)
	}
	for _, d := range extra {
		if len(r.Choices) == len(pick)+roundDecoys {
			break
		}
		if d != "" && !taken[strings.ToLower(d)] {
			r.Choices = append(r.Choices, d)
			taken[strings.ToLower(d)] = true
		}
	}
	rand.Shuffle(len(r.Choices), func(i, j int) { r.Choices[i], r.Choices[j] = r.Choices[j], r.Choices[i] })
	return r, nil
}

// Answer — пара соединена с первого раза (correct) или с ошибкой.
type Answer struct {
	ID      uuid.UUID `json:"id"`
	Correct bool      `json:"correct"`
}

// answer меняет серию слова. Верно — +1, если сегодня ещё не засчитано
// (серия — по разным дням); 3 — выучено. Ошибка обнуляет серию и снимает
// «выучено»: процент должен быть честным.
func answer(w *domain.StudentWord, correct bool, now time.Time) (counted bool) {
	w.AnsweredAt = &now
	if !correct {
		w.Streak, w.LearnedAt = 0, nil
		return false
	}
	today := day(now)
	if w.LastCorrectOn != nil && !day(*w.LastCorrectOn).Before(today) {
		return false
	}
	w.Streak++
	w.LastCorrectOn = &today
	if w.Streak >= learnedStreak && w.LearnedAt == nil {
		w.LearnedAt = &now
	}
	return true
}

// Answers — итог проверки парами. Возвращает слова с новым процентом.
func (s *Service) Answers(ctx context.Context, studentID uuid.UUID, as []Answer) ([]WordView, error) {
	if len(as) == 0 || len(as) > maxAnswers {
		return nil, domain.ErrValidation
	}
	ws, err := s.repo.List(ctx, studentID)
	if err != nil {
		return nil, err
	}
	byID := make(map[uuid.UUID]*domain.StudentWord, len(ws))
	for _, w := range ws {
		byID[w.ID] = w
	}
	now := s.now()
	var out []*domain.StudentWord
	points := 0
	for _, a := range as {
		w := byID[a.ID]
		if w == nil || slices.Contains(out, w) {
			continue
		}
		if answer(w, a.Correct, now) {
			points++
		}
		if err := s.repo.SaveProgress(ctx, w); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	if s.xp != nil && points > 0 {
		if err := s.xp.AwardXP(ctx, studentID, points, "dictionary"); err != nil {
			return nil, fmt.Errorf("dictionary.Answers xp: %w", err)
		}
	}
	return views(out), nil
}

// StudentReport — строка отчёта репетитору.
type StudentReport struct {
	StudentID uuid.UUID `json:"student_id"`
	Name      string    `json:"name"`
	Summary
	Percent int `json:"percent"` // выучено от всех слов
}

// GroupReport — словари учеников группы: по ученикам и по неделям.
type GroupReport struct {
	Students []StudentReport `json:"students"`
	Weeks    []Week          `json:"weeks"`
}

// owned — группа этого репетитора и её ученики.
func (s *Service) owned(ctx context.Context, groupID, teacherID uuid.UUID) ([]*domain.GroupMemberDetail, error) {
	g, err := s.groups.GetGroupByID(ctx, groupID)
	if err != nil {
		return nil, fmt.Errorf("dictionary group: %w", err)
	}
	if g == nil {
		return nil, domain.ErrNotFound
	}
	if g.TeacherID != teacherID {
		return nil, domain.ErrForbidden
	}
	return s.groups.ListMembers(ctx, groupID)
}

// Report — отчёт репетитору группы.
func (s *Service) Report(ctx context.Context, groupID, teacherID uuid.UUID) (*GroupReport, error) {
	members, err := s.owned(ctx, groupID, teacherID)
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, len(members))
	for i, m := range members {
		ids[i] = m.StudentID
	}
	now := s.now()
	sums, err := s.repo.Summaries(ctx, ids, now.AddDate(0, 0, -7))
	if err != nil {
		return nil, err
	}
	rep := &GroupReport{Students: make([]StudentReport, 0, len(members))}
	for _, m := range members {
		sum := sums[m.StudentID]
		pct := 0
		if sum.Words > 0 {
			pct = sum.Learned * 100 / sum.Words
		}
		rep.Students = append(rep.Students, StudentReport{StudentID: m.StudentID, Name: m.Name, Summary: sum, Percent: pct})
	}
	// Активные сверху: кто больше выучил, потом кто больше добавил.
	slices.SortStableFunc(rep.Students, func(a, b StudentReport) int {
		if a.Learned != b.Learned {
			return b.Learned - a.Learned
		}
		return b.Words - a.Words
	})
	rep.Weeks, err = s.weeks(ctx, ids, now)
	if err != nil {
		return nil, err
	}
	return rep, nil
}

// weeks — 8 недель подряд, включая пустые: график без дыр.
func (s *Service) weeks(ctx context.Context, ids []uuid.UUID, now time.Time) ([]Week, error) {
	today := day(now)
	monday := today.AddDate(0, 0, -((int(today.Weekday()) + 6) % 7))
	from := monday.AddDate(0, 0, -7*(weeksInReport-1))
	got, err := s.repo.Weeks(ctx, ids, from)
	if err != nil {
		return nil, err
	}
	out := make([]Week, weeksInReport)
	for i := range out {
		out[i].Start = from.AddDate(0, 0, 7*i)
	}
	for _, w := range got {
		i := int(day(w.Start).Sub(from).Hours()/24) / 7
		if i >= 0 && i < weeksInReport {
			out[i].Added += w.Added
			out[i].Learned += w.Learned
		}
	}
	return out, nil
}

// StudentWords — слова ученика группы для её репетитора.
func (s *Service) StudentWords(ctx context.Context, groupID, teacherID, studentID uuid.UUID) ([]WordView, error) {
	members, err := s.owned(ctx, groupID, teacherID)
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(members, func(m *domain.GroupMemberDetail) bool { return m.StudentID == studentID }) {
		return nil, domain.ErrNotFound
	}
	return s.List(ctx, studentID)
}
