// Package courses — курсы с видео для учебных центров (docs/design/COURSES.md):
// курс группы → модули → видео-уроки с YouTube. Уроки открываются по порядку;
// сколько досмотрено, засчитывает сервер — вперёд быстрее времени не уйти.
package courses

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

type Repository interface {
	CreateCourse(ctx context.Context, c *domain.Course) error
	GetCourse(ctx context.Context, id uuid.UUID) (*domain.Course, error) // nil — нет
	ListCourses(ctx context.Context, groupID uuid.UUID) ([]*domain.Course, error)
	UpdateCourse(ctx context.Context, c *domain.Course) error
	DeleteCourse(ctx context.Context, id uuid.UUID) error
	// AddModule / AddLesson ставят новый в конец и заполняют Position.
	AddModule(ctx context.Context, m *domain.CourseModule) error
	ListModules(ctx context.Context, courseID uuid.UUID) ([]*domain.CourseModule, error)
	RenameModule(ctx context.Context, id uuid.UUID, title string) error
	DeleteModule(ctx context.Context, id uuid.UUID) error
	AddLesson(ctx context.Context, l *domain.CourseLesson) error
	// ListLessons — уроки курса в порядке прохождения (модуль, затем урок).
	ListLessons(ctx context.Context, courseID uuid.UUID) ([]*domain.CourseLesson, error)
	UpdateLesson(ctx context.Context, l *domain.CourseLesson) error
	DeleteLesson(ctx context.Context, id uuid.UUID) error
	// LessonCounts — сколько уроков в курсах и сколько из них пройдено учеником.
	LessonCounts(ctx context.Context, courseIDs []uuid.UUID, studentID uuid.UUID) (map[uuid.UUID]Counts, error)
	ListProgress(ctx context.Context, courseID, studentID uuid.UUID) (map[uuid.UUID]*domain.LessonProgress, error)
	SaveProgress(ctx context.Context, p *domain.LessonProgress) error
	// Вопросы внутри видео: замена всех вопросов урока, списки по курсу
	// (вопросы по уроку и минуте, варианты по порядку), пройденные учеником.
	ReplaceCheckpoints(ctx context.Context, lessonID uuid.UUID, cps []*domain.LessonCheckpoint, opts []*domain.CheckpointOption) error
	ListCheckpoints(ctx context.Context, courseID uuid.UUID) ([]*domain.LessonCheckpoint, error)
	ListCheckpointOptions(ctx context.Context, courseID uuid.UUID) ([]*domain.CheckpointOption, error)
	ListPasses(ctx context.Context, courseID, studentID uuid.UUID) (map[uuid.UUID]bool, error)
	SavePass(ctx context.Context, checkpointID, studentID uuid.UUID, at time.Time) error
	// Материалы к урокам: файлы курса по урокам (по времени прикрепления).
	AddLessonFile(ctx context.Context, lessonID, fileID uuid.UUID) error
	RemoveLessonFile(ctx context.Context, lessonID, fileID uuid.UUID) error
	ListLessonFiles(ctx context.Context, courseID uuid.UUID) ([]LessonFile, error)
	// Сертификаты: курса и ученика (nil — нет), по номеру; CreateCertificate
	// возвращает ErrNumberTaken, если номер уже занят.
	GetCertificate(ctx context.Context, courseID, studentID uuid.UUID) (*domain.Certificate, error)
	GetCertificateByNumber(ctx context.Context, number string) (*domain.Certificate, error)
	CreateCertificate(ctx context.Context, c *domain.Certificate) error
	// Для экрана прогресса центра: прогресс и сертификаты всех учеников курса.
	ListCourseProgress(ctx context.Context, courseID uuid.UUID) ([]*domain.LessonProgress, error)
	ListCertificates(ctx context.Context, courseID uuid.UUID) ([]*domain.Certificate, error)
}

// GroupChecker — доступ к группе.
type GroupChecker interface {
	GetGroupByID(ctx context.Context, id uuid.UUID) (*domain.Group, error)
	GetMember(ctx context.Context, groupID, userID uuid.UUID) (*domain.GroupMember, error)
	ListMembers(ctx context.Context, groupID uuid.UUID) ([]*domain.GroupMemberDetail, error)
}

// Counts — уроки курса: всего и пройдено.
type Counts struct {
	Total int `db:"total"`
	Done  int `db:"done"`
}

const (
	// grace — запас к «досмотрено не дальше прошедшего времени»: отчёты
	// приходят раз в ~10 с, сеть задерживает.
	grace = 15
	// endSlack — урок пройден, если досмотрен до конца без последних секунд
	// (титры, плеер останавливается чуть раньше).
	endSlack = 3
	// maxDuration — длиннее видео не бывает; иначе плеер прислал мусор.
	maxDuration = 6 * 3600
)

var (
	errLocked   = domain.NewError("LESSON_LOCKED", "finish the previous lessons first", domain.ErrForbidden)
	errYouTube  = domain.NewError("YOUTUBE_LINK", "paste a YouTube video link", domain.ErrValidation)
	errTitle    = domain.NewError("VALIDATION", "title is required (up to 200 characters)", domain.ErrValidation)
	errEmpty    = domain.NewError("COURSE_EMPTY", "add at least one lesson before publishing", domain.ErrValidation)
	errDescLong = domain.NewError("VALIDATION", "description is up to 2000 characters", domain.ErrValidation)
)

type Service struct {
	repo   Repository
	groups GroupChecker
	files  Files // nil — без материалов к урокам
	// quizzes, users — итоговый тест и сертификаты; nil — их нет.
	quizzes Quizzes
	users   Users
	now     func() time.Time
}

func NewService(repo Repository, groups GroupChecker) *Service {
	return &Service{repo: repo, groups: groups, now: time.Now}
}

// LessonView — урок в оглавлении; поля ученика пустые у репетитора.
type LessonView struct {
	ID          uuid.UUID `json:"id"`
	Title       string    `json:"title"`
	YouTubeID   string    `json:"youtube_id"`
	DurationSec int       `json:"duration_sec"`
	WatchedSec  int       `json:"watched_sec"`
	Completed   bool      `json:"completed"`
	Locked      bool      `json:"locked"`
	// Checkpoints — вопросы внутри видео по минутам.
	Checkpoints []CheckpointView `json:"checkpoints"`
	// Files — материалы к уроку; ссылки только у открытого урока.
	Files []FileView `json:"files"`
}

type ModuleView struct {
	ID        uuid.UUID    `json:"id"`
	Title     string       `json:"title"`
	Completed bool         `json:"completed"`
	Lessons   []LessonView `json:"lessons"`
}

// CourseView — курс целиком: оглавление и прогресс ученика.
type CourseView struct {
	ID          uuid.UUID    `json:"id"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Published   bool         `json:"published"`
	Done        int          `json:"done"`
	Total       int          `json:"total"`
	Modules     []ModuleView `json:"modules"`
	// Final — итоговый тест; Completed — ученик прошёл курс целиком;
	// Certificate — уже выданный сертификат.
	Final       *FinalView       `json:"final,omitempty"`
	Completed   bool             `json:"completed"`
	Certificate *CertificateView `json:"certificate,omitempty"`
}

// Summary — курс в списке группы.
type Summary struct {
	ID          uuid.UUID `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Published   bool      `json:"published"`
	Done        int       `json:"done"`
	Total       int       `json:"total"`
}

// access — учитель группы или её ученик; isOwner — это учитель.
func (s *Service) access(ctx context.Context, groupID, userID uuid.UUID) (isOwner bool, err error) {
	g, err := s.groups.GetGroupByID(ctx, groupID)
	if err != nil {
		return false, fmt.Errorf("courses.access group: %w", err)
	}
	if g == nil {
		return false, domain.ErrNotFound
	}
	if g.TeacherID == userID {
		return true, nil
	}
	m, err := s.groups.GetMember(ctx, groupID, userID)
	if err != nil {
		return false, fmt.Errorf("courses.access member: %w", err)
	}
	if m == nil {
		return false, domain.ErrForbidden
	}
	return false, nil
}

// course — курс этой группы, видимый вызывающему: черновик — только репетитору.
func (s *Service) course(ctx context.Context, groupID, courseID, userID uuid.UUID) (*domain.Course, bool, error) {
	owner, err := s.access(ctx, groupID, userID)
	if err != nil {
		return nil, false, err
	}
	c, err := s.repo.GetCourse(ctx, courseID)
	if err != nil {
		return nil, false, err
	}
	if c == nil || c.GroupID != groupID || (!owner && c.PublishedAt == nil) {
		return nil, false, domain.ErrNotFound
	}
	return c, owner, nil
}

// owned — курс, который меняет репетитор группы.
func (s *Service) owned(ctx context.Context, groupID, courseID, userID uuid.UUID) (*domain.Course, error) {
	c, owner, err := s.course(ctx, groupID, courseID, userID)
	if err != nil {
		return nil, err
	}
	if !owner {
		return nil, domain.ErrForbidden
	}
	return c, nil
}

func cleanTitle(t string) (string, error) {
	t = strings.TrimSpace(t)
	if t == "" || utf8.RuneCountInString(t) > 200 {
		return "", errTitle
	}
	return t, nil
}

func cleanDescription(d string) (string, error) {
	d = strings.TrimSpace(d)
	if utf8.RuneCountInString(d) > 2000 {
		return "", errDescLong
	}
	return d, nil
}

func (s *Service) CreateCourse(ctx context.Context, groupID, userID uuid.UUID, title, description string) (*domain.Course, error) {
	owner, err := s.access(ctx, groupID, userID)
	if err != nil {
		return nil, err
	}
	if !owner {
		return nil, domain.ErrForbidden
	}
	if title, err = cleanTitle(title); err != nil {
		return nil, err
	}
	if description, err = cleanDescription(description); err != nil {
		return nil, err
	}
	c := &domain.Course{ID: uuid.New(), GroupID: groupID, Title: title, Description: description, CreatedAt: s.now(), PassPercent: 70}
	if err := s.repo.CreateCourse(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

// CourseUpdate — что меняет репетитор; nil — не трогать.
type CourseUpdate struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Published   *bool   `json:"published"`
	// FinalQuizID — итоговый тест группы ("" — убрать); PassPercent — проходной балл.
	FinalQuizID *string `json:"final_quiz_id"`
	PassPercent *int    `json:"pass_percent"`
}

func (s *Service) UpdateCourse(ctx context.Context, groupID, courseID, userID uuid.UUID, u CourseUpdate) error {
	c, err := s.owned(ctx, groupID, courseID, userID)
	if err != nil {
		return err
	}
	if u.Title != nil {
		if c.Title, err = cleanTitle(*u.Title); err != nil {
			return err
		}
	}
	if u.Description != nil {
		if c.Description, err = cleanDescription(*u.Description); err != nil {
			return err
		}
	}
	if u.FinalQuizID != nil {
		if err := s.setFinal(ctx, c, *u.FinalQuizID); err != nil {
			return err
		}
	}
	if u.PassPercent != nil {
		if *u.PassPercent < 1 || *u.PassPercent > 100 {
			return errPassPercent
		}
		c.PassPercent = *u.PassPercent
	}
	if u.Published != nil {
		switch {
		case !*u.Published:
			c.PublishedAt = nil
		case c.PublishedAt == nil:
			lessons, err := s.repo.ListLessons(ctx, c.ID)
			if err != nil {
				return err
			}
			if len(lessons) == 0 {
				return errEmpty
			}
			now := s.now()
			c.PublishedAt = &now
		}
	}
	return s.repo.UpdateCourse(ctx, c)
}

func (s *Service) DeleteCourse(ctx context.Context, groupID, courseID, userID uuid.UUID) error {
	if _, err := s.owned(ctx, groupID, courseID, userID); err != nil {
		return err
	}
	return s.repo.DeleteCourse(ctx, courseID)
}

// ListCourses — курсы группы; ученику — опубликованные, с его прогрессом.
func (s *Service) ListCourses(ctx context.Context, groupID, userID uuid.UUID) ([]Summary, error) {
	owner, err := s.access(ctx, groupID, userID)
	if err != nil {
		return nil, err
	}
	all, err := s.repo.ListCourses(ctx, groupID)
	if err != nil {
		return nil, err
	}
	var ids []uuid.UUID
	var visible []*domain.Course
	for _, c := range all {
		if owner || c.PublishedAt != nil {
			visible = append(visible, c)
			ids = append(ids, c.ID)
		}
	}
	counts, err := s.repo.LessonCounts(ctx, ids, userID)
	if err != nil {
		return nil, err
	}
	out := make([]Summary, len(visible))
	for i, c := range visible {
		n := counts[c.ID]
		out[i] = Summary{ID: c.ID, Title: c.Title, Description: c.Description, Published: c.PublishedAt != nil, Done: n.Done, Total: n.Total}
		if owner {
			out[i].Done = 0
		}
	}
	return out, nil
}

// GetCourse — оглавление: модули, уроки, у ученика — прогресс и замки.
func (s *Service) GetCourse(ctx context.Context, groupID, courseID, userID uuid.UUID) (*CourseView, error) {
	c, owner, err := s.course(ctx, groupID, courseID, userID)
	if err != nil {
		return nil, err
	}
	return s.view(ctx, c, owner, userID)
}

func (s *Service) view(ctx context.Context, c *domain.Course, owner bool, userID uuid.UUID) (*CourseView, error) {
	modules, err := s.repo.ListModules(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	lessons, err := s.repo.ListLessons(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	progress := map[uuid.UUID]*domain.LessonProgress{}
	passed := map[uuid.UUID]bool{}
	if !owner {
		if progress, err = s.repo.ListProgress(ctx, c.ID, userID); err != nil {
			return nil, err
		}
		if passed, err = s.repo.ListPasses(ctx, c.ID, userID); err != nil {
			return nil, err
		}
	}
	cps, opts, err := s.checkpoints(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	v := &CourseView{ID: c.ID, Title: c.Title, Description: c.Description, Published: c.PublishedAt != nil, Total: len(lessons)}
	byModule := map[uuid.UUID][]LessonView{}
	open := true // все предыдущие пройдены
	for _, l := range lessons {
		lv := lessonView(l, progress[l.ID], cps[l.ID], opts, passed)
		if !owner {
			lv.Locked = !open
			open = open && lv.Completed
			if lv.Completed {
				v.Done++
			}
		}
		byModule[l.ModuleID] = append(byModule[l.ModuleID], lv)
	}
	locked := map[uuid.UUID]bool{}
	for _, ls := range byModule {
		for _, l := range ls {
			locked[l.ID] = l.Locked
		}
	}
	files, err := s.fileViews(ctx, c.ID, func(id uuid.UUID) bool { return !locked[id] })
	if err != nil {
		return nil, err
	}
	for _, m := range modules {
		for i, l := range byModule[m.ID] {
			if fs := files[l.ID]; fs != nil {
				byModule[m.ID][i].Files = fs
			}
		}
		mv := ModuleView{ID: m.ID, Title: m.Title, Lessons: byModule[m.ID]}
		if mv.Lessons == nil {
			mv.Lessons = []LessonView{}
		}
		mv.Completed = !owner && len(mv.Lessons) > 0
		for _, l := range mv.Lessons {
			mv.Completed = mv.Completed && l.Completed
		}
		v.Modules = append(v.Modules, mv)
	}
	if v.Modules == nil {
		v.Modules = []ModuleView{}
	}
	lessonsDone := v.Total > 0 && v.Done == v.Total
	if v.Final, err = s.final(ctx, c, owner, userID, lessonsDone); err != nil {
		return nil, err
	}
	if owner {
		return v, nil
	}
	v.Completed = lessonsDone && (v.Final == nil || v.Final.Passed)
	cert, err := s.repo.GetCertificate(ctx, c.ID, userID)
	if err != nil {
		return nil, err
	}
	if cert != nil {
		v.Certificate = &CertificateView{Number: cert.Number, IssuedAt: cert.IssuedAt}
	}
	return v, nil
}

func (s *Service) AddModule(ctx context.Context, groupID, courseID, userID uuid.UUID, title string) (*domain.CourseModule, error) {
	if _, err := s.owned(ctx, groupID, courseID, userID); err != nil {
		return nil, err
	}
	title, err := cleanTitle(title)
	if err != nil {
		return nil, err
	}
	m := &domain.CourseModule{ID: uuid.New(), CourseID: courseID, Title: title}
	if err := s.repo.AddModule(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}

// module — модуль этого курса.
func (s *Service) module(ctx context.Context, courseID, moduleID uuid.UUID) error {
	modules, err := s.repo.ListModules(ctx, courseID)
	if err != nil {
		return err
	}
	for _, m := range modules {
		if m.ID == moduleID {
			return nil
		}
	}
	return domain.ErrNotFound
}

func (s *Service) RenameModule(ctx context.Context, groupID, courseID, moduleID, userID uuid.UUID, title string) error {
	if _, err := s.owned(ctx, groupID, courseID, userID); err != nil {
		return err
	}
	if err := s.module(ctx, courseID, moduleID); err != nil {
		return err
	}
	title, err := cleanTitle(title)
	if err != nil {
		return err
	}
	return s.repo.RenameModule(ctx, moduleID, title)
}

func (s *Service) DeleteModule(ctx context.Context, groupID, courseID, moduleID, userID uuid.UUID) error {
	if _, err := s.owned(ctx, groupID, courseID, userID); err != nil {
		return err
	}
	if err := s.module(ctx, courseID, moduleID); err != nil {
		return err
	}
	return s.repo.DeleteModule(ctx, moduleID)
}

func (s *Service) AddLesson(ctx context.Context, groupID, courseID, moduleID, userID uuid.UUID, title, link string) (*domain.CourseLesson, error) {
	if _, err := s.owned(ctx, groupID, courseID, userID); err != nil {
		return nil, err
	}
	if err := s.module(ctx, courseID, moduleID); err != nil {
		return nil, err
	}
	title, err := cleanTitle(title)
	if err != nil {
		return nil, err
	}
	id, ok := YouTubeID(link)
	if !ok {
		return nil, errYouTube
	}
	l := &domain.CourseLesson{ID: uuid.New(), ModuleID: moduleID, Title: title, YouTubeID: id}
	if err := s.repo.AddLesson(ctx, l); err != nil {
		return nil, err
	}
	return l, nil
}

// lesson — урок этого курса и уроки курса по порядку.
func (s *Service) lesson(ctx context.Context, courseID, lessonID uuid.UUID) (*domain.CourseLesson, []*domain.CourseLesson, error) {
	lessons, err := s.repo.ListLessons(ctx, courseID)
	if err != nil {
		return nil, nil, err
	}
	for _, l := range lessons {
		if l.ID == lessonID {
			return l, lessons, nil
		}
	}
	return nil, nil, domain.ErrNotFound
}

// LessonUpdate — что меняет репетитор; nil — не трогать.
type LessonUpdate struct {
	Title *string `json:"title"`
	Link  *string `json:"youtube_url"`
}

func (s *Service) UpdateLesson(ctx context.Context, groupID, courseID, lessonID, userID uuid.UUID, u LessonUpdate) error {
	if _, err := s.owned(ctx, groupID, courseID, userID); err != nil {
		return err
	}
	l, _, err := s.lesson(ctx, courseID, lessonID)
	if err != nil {
		return err
	}
	if u.Title != nil {
		if l.Title, err = cleanTitle(*u.Title); err != nil {
			return err
		}
	}
	if u.Link != nil {
		id, ok := YouTubeID(*u.Link)
		if !ok {
			return errYouTube
		}
		if id != l.YouTubeID {
			l.YouTubeID, l.DurationSec = id, 0 // другое видео — длительность узнаем заново
		}
	}
	return s.repo.UpdateLesson(ctx, l)
}

func (s *Service) DeleteLesson(ctx context.Context, groupID, courseID, lessonID, userID uuid.UUID) error {
	if _, err := s.owned(ctx, groupID, courseID, userID); err != nil {
		return err
	}
	if _, _, err := s.lesson(ctx, courseID, lessonID); err != nil {
		return err
	}
	return s.repo.DeleteLesson(ctx, lessonID)
}

// Progress — отчёт плеера: где сейчас воспроизведение и длина видео.
type Progress struct {
	PositionSec int `json:"position_sec"`
	DurationSec int `json:"duration_sec"`
}

// ReportProgress засчитывает просмотр. «Досмотрено» растёт не быстрее
// реального времени между отчётами (+grace) и не дальше первого вопроса без
// верного ответа: перемотка и пропуск вопросов не засчитаются. Урок пройден,
// когда досмотрен до конца и все вопросы пройдены. Просмотр репетитора не пишется.
func (s *Service) ReportProgress(ctx context.Context, groupID, courseID, lessonID, userID uuid.UUID, p Progress) (*LessonView, error) {
	_, owner, err := s.course(ctx, groupID, courseID, userID)
	if err != nil {
		return nil, err
	}
	l, lessons, err := s.lesson(ctx, courseID, lessonID)
	if err != nil {
		return nil, err
	}
	progress := map[uuid.UUID]*domain.LessonProgress{}
	passed := map[uuid.UUID]bool{}
	if !owner {
		if progress, err = s.repo.ListProgress(ctx, courseID, userID); err != nil {
			return nil, err
		}
		if locked(lessons, l.ID, progress) {
			return nil, errLocked
		}
		if passed, err = s.repo.ListPasses(ctx, courseID, userID); err != nil {
			return nil, err
		}
	}
	// Длительность — из первого плеера, которому урок открыт.
	if l.DurationSec == 0 && p.DurationSec > 0 && p.DurationSec <= maxDuration {
		l.DurationSec = p.DurationSec
		if err := s.repo.UpdateLesson(ctx, l); err != nil {
			return nil, err
		}
	}
	cps, opts, err := s.checkpoints(ctx, courseID)
	if err != nil {
		return nil, err
	}
	if owner {
		v := lessonView(l, nil, cps[l.ID], opts, passed)
		return &v, nil
	}
	now := s.now()
	cur := progress[l.ID]
	if cur == nil {
		cur = &domain.LessonProgress{LessonID: l.ID, StudentID: userID, UpdatedAt: now}
	}
	allowed := cur.WatchedSec + int(now.Sub(cur.UpdatedAt).Seconds()) + grace
	if g := gate(cps[l.ID], passed); g >= 0 {
		allowed = min(allowed, g)
	}
	watched := max(cur.WatchedSec, min(p.PositionSec, allowed))
	if l.DurationSec > 0 {
		watched = min(watched, l.DurationSec)
	}
	cur.WatchedSec, cur.UpdatedAt = watched, now
	if cur.CompletedAt == nil && done(l, watched, cps[l.ID], passed) {
		cur.CompletedAt = &now
	}
	if err := s.repo.SaveProgress(ctx, cur); err != nil {
		return nil, err
	}
	v := lessonView(l, cur, cps[l.ID], opts, passed)
	return &v, nil
}
