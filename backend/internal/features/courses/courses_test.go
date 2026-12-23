package courses

import (
	"bytes"
	"context"
	"errors"
	"regexp"
	"slices"
	"sort"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

func TestYouTubeID(t *testing.T) {
	ok := map[string]string{
		"https://youtu.be/dQw4w9WgXcQ":                       "dQw4w9WgXcQ",
		"https://youtu.be/dQw4w9WgXcQ?si=abc":                "dQw4w9WgXcQ",
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ&t=42s":  "dQw4w9WgXcQ",
		"m.youtube.com/watch?v=dQw4w9WgXcQ":                  "dQw4w9WgXcQ",
		"https://youtube.com/shorts/dQw4w9WgXcQ":             "dQw4w9WgXcQ",
		"https://www.youtube.com/embed/dQw4w9WgXcQ":          "dQw4w9WgXcQ",
		"https://www.youtube.com/live/dQw4w9WgXcQ?feature=x": "dQw4w9WgXcQ",
		"  dQw4w9WgXcQ  ":                                    "dQw4w9WgXcQ",
	}
	for in, want := range ok {
		if got, good := YouTubeID(in); !good || got != want {
			t.Errorf("%q → %q %v", in, got, good)
		}
	}
	for _, bad := range []string{"", "https://vimeo.com/123", "https://youtube.com/watch?v=short", "https://evil.com/watch?v=dQw4w9WgXcQ", "https://youtube.com/channel/UC123"} {
		if id, good := YouTubeID(bad); good {
			t.Errorf("%q accepted as %q", bad, id)
		}
	}
}

// memRepo — репозиторий в памяти.
type memRepo struct {
	certs    []*domain.Certificate
	lfiles   []LessonFile
	cps      []*domain.LessonCheckpoint
	opts     []*domain.CheckpointOption
	passes   map[[2]uuid.UUID]bool
	courses  map[uuid.UUID]*domain.Course
	modules  map[uuid.UUID]*domain.CourseModule
	lessons  map[uuid.UUID]*domain.CourseLesson
	progress map[[2]uuid.UUID]*domain.LessonProgress
}

func newMem() *memRepo {
	return &memRepo{passes: map[[2]uuid.UUID]bool{}, courses: map[uuid.UUID]*domain.Course{},
		modules: map[uuid.UUID]*domain.CourseModule{}, lessons: map[uuid.UUID]*domain.CourseLesson{},
		progress: map[[2]uuid.UUID]*domain.LessonProgress{}}
}

func (m *memRepo) CreateCourse(_ context.Context, c *domain.Course) error {
	m.courses[c.ID] = c
	return nil
}
func (m *memRepo) GetCourse(_ context.Context, id uuid.UUID) (*domain.Course, error) {
	c := m.courses[id]
	if c == nil {
		return nil, nil
	}
	cp := *c
	return &cp, nil
}
func (m *memRepo) ListCourses(_ context.Context, g uuid.UUID) ([]*domain.Course, error) {
	var out []*domain.Course
	for _, c := range m.courses {
		if c.GroupID == g {
			out = append(out, c)
		}
	}
	return out, nil
}
func (m *memRepo) UpdateCourse(_ context.Context, c *domain.Course) error {
	m.courses[c.ID] = c
	return nil
}
func (m *memRepo) DeleteCourse(_ context.Context, id uuid.UUID) error {
	delete(m.courses, id)
	return nil
}
func (m *memRepo) AddModule(ctx context.Context, x *domain.CourseModule) error {
	ms, _ := m.ListModules(ctx, x.CourseID)
	x.Position = len(ms)
	m.modules[x.ID] = x
	return nil
}
func (m *memRepo) ListModules(_ context.Context, c uuid.UUID) ([]*domain.CourseModule, error) {
	var out []*domain.CourseModule
	for _, x := range m.modules {
		if x.CourseID == c {
			out = append(out, x)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Position < out[j].Position })
	return out, nil
}
func (m *memRepo) RenameModule(_ context.Context, id uuid.UUID, t string) error {
	m.modules[id].Title = t
	return nil
}
func (m *memRepo) DeleteModule(_ context.Context, id uuid.UUID) error {
	delete(m.modules, id)
	return nil
}
func (m *memRepo) AddLesson(_ context.Context, l *domain.CourseLesson) error {
	for _, x := range m.lessons {
		if x.ModuleID == l.ModuleID {
			l.Position++
		}
	}
	m.lessons[l.ID] = l
	return nil
}
func (m *memRepo) ListLessons(ctx context.Context, c uuid.UUID) ([]*domain.CourseLesson, error) {
	ms, _ := m.ListModules(ctx, c)
	var out []*domain.CourseLesson
	for _, mod := range ms {
		var ls []*domain.CourseLesson
		for _, l := range m.lessons {
			if l.ModuleID == mod.ID {
				cp := *l
				ls = append(ls, &cp)
			}
		}
		sort.Slice(ls, func(i, j int) bool { return ls[i].Position < ls[j].Position })
		out = append(out, ls...)
	}
	return out, nil
}
func (m *memRepo) UpdateLesson(_ context.Context, l *domain.CourseLesson) error {
	cp := *l
	m.lessons[l.ID] = &cp
	return nil
}
func (m *memRepo) DeleteLesson(_ context.Context, id uuid.UUID) error {
	delete(m.lessons, id)
	return nil
}
func (m *memRepo) LessonCounts(ctx context.Context, ids []uuid.UUID, st uuid.UUID) (map[uuid.UUID]Counts, error) {
	out := map[uuid.UUID]Counts{}
	for _, c := range ids {
		ls, _ := m.ListLessons(ctx, c)
		n := Counts{Total: len(ls)}
		for _, l := range ls {
			if p := m.progress[[2]uuid.UUID{l.ID, st}]; p != nil && p.CompletedAt != nil {
				n.Done++
			}
		}
		out[c] = n
	}
	return out, nil
}
func (m *memRepo) ListProgress(_ context.Context, _ uuid.UUID, st uuid.UUID) (map[uuid.UUID]*domain.LessonProgress, error) {
	out := map[uuid.UUID]*domain.LessonProgress{}
	for k, p := range m.progress {
		if k[1] == st {
			cp := *p
			out[k[0]] = &cp
		}
	}
	return out, nil
}
func (m *memRepo) SaveProgress(_ context.Context, p *domain.LessonProgress) error {
	cp := *p
	m.progress[[2]uuid.UUID{p.LessonID, p.StudentID}] = &cp
	return nil
}

func (m *memRepo) ReplaceCheckpoints(_ context.Context, l uuid.UUID, cps []*domain.LessonCheckpoint, opts []*domain.CheckpointOption) error {
	m.cps = slices.DeleteFunc(m.cps, func(c *domain.LessonCheckpoint) bool { return c.LessonID == l })
	m.cps = append(m.cps, cps...)
	m.opts = append(m.opts, opts...)
	return nil
}
func (m *memRepo) ListCheckpoints(context.Context, uuid.UUID) ([]*domain.LessonCheckpoint, error) {
	out := slices.Clone(m.cps)
	sort.SliceStable(out, func(i, j int) bool { return out[i].AtSec < out[j].AtSec })
	return out, nil
}
func (m *memRepo) ListCheckpointOptions(context.Context, uuid.UUID) ([]*domain.CheckpointOption, error) {
	return m.opts, nil
}
func (m *memRepo) ListPasses(_ context.Context, _ uuid.UUID, st uuid.UUID) (map[uuid.UUID]bool, error) {
	out := map[uuid.UUID]bool{}
	for k := range m.passes {
		if k[1] == st {
			out[k[0]] = true
		}
	}
	return out, nil
}
func (m *memRepo) SavePass(_ context.Context, cp, st uuid.UUID, _ time.Time) error {
	m.passes[[2]uuid.UUID{cp, st}] = true
	return nil
}

func (m *memRepo) AddLessonFile(_ context.Context, l, f uuid.UUID) error {
	m.lfiles = append(m.lfiles, LessonFile{LessonID: l, File: domain.File{ID: f, OriginalName: "kabina.pdf"}})
	return nil
}
func (m *memRepo) RemoveLessonFile(_ context.Context, l, f uuid.UUID) error {
	m.lfiles = slices.DeleteFunc(m.lfiles, func(x LessonFile) bool { return x.LessonID == l && x.ID == f })
	return nil
}
func (m *memRepo) ListLessonFiles(context.Context, uuid.UUID) ([]LessonFile, error) {
	return m.lfiles, nil
}

func (m *memRepo) GetCertificate(_ context.Context, c, st uuid.UUID) (*domain.Certificate, error) {
	for _, x := range m.certs {
		if x.CourseID == c && x.StudentID == st {
			return x, nil
		}
	}
	return nil, nil
}
func (m *memRepo) GetCertificateByNumber(_ context.Context, n string) (*domain.Certificate, error) {
	for _, x := range m.certs {
		if x.Number == n {
			return x, nil
		}
	}
	return nil, nil
}
func (m *memRepo) ListCourseProgress(context.Context, uuid.UUID) ([]*domain.LessonProgress, error) {
	var out []*domain.LessonProgress
	for _, p := range m.progress {
		out = append(out, p)
	}
	return out, nil
}
func (m *memRepo) ListCertificates(context.Context, uuid.UUID) ([]*domain.Certificate, error) {
	return m.certs, nil
}
func (m *memRepo) CreateCertificate(_ context.Context, c *domain.Certificate) error {
	m.certs = append(m.certs, c)
	return nil
}

// fakeQuizzes — тесты и попытки: score/max по ученику.
type fakeQuizzes struct {
	quizzes  map[uuid.UUID]*domain.Quiz
	attempts map[uuid.UUID][]*domain.QuizAttempt
}

func (f fakeQuizzes) GetQuizByID(_ context.Context, id uuid.UUID) (*domain.Quiz, error) {
	return f.quizzes[id], nil
}
func (f fakeQuizzes) ListAttempts(_ context.Context, _ uuid.UUID, st *uuid.UUID) ([]*domain.QuizAttempt, error) {
	var all []*domain.QuizAttempt
	for who, as := range f.attempts {
		if st != nil && who != *st {
			continue
		}
		for _, a := range as {
			cp := *a
			cp.StudentID = who // как в базе: у попытки есть ученик
			all = append(all, &cp)
		}
	}
	return all, nil
}

type fakeUsers map[uuid.UUID]string

func (f fakeUsers) GetUserByID(_ context.Context, id uuid.UUID) (*domain.User, error) {
	return &domain.User{ID: id, Name: f[id]}, nil
}

// fakeFiles — хранилище: файлы по id, ссылка — «url:<id>».
type fakeFiles map[uuid.UUID]*domain.File

func (f fakeFiles) GetFile(_ context.Context, id uuid.UUID) (*domain.File, error) { return f[id], nil }
func (f fakeFiles) MarkAttached(_ context.Context, id uuid.UUID) error {
	f[id].Status = domain.FileStatusAttached
	return nil
}
func (f fakeFiles) SignedURL(_ context.Context, x *domain.File) (string, error) {
	return "url:" + x.ID.String(), nil
}

type groups struct {
	group   *domain.Group
	members map[uuid.UUID]bool
	names   map[uuid.UUID]string
}

func (g groups) ListMembers(context.Context, uuid.UUID) ([]*domain.GroupMemberDetail, error) {
	var out []*domain.GroupMemberDetail
	for id := range g.members {
		out = append(out, &domain.GroupMemberDetail{GroupMember: domain.GroupMember{StudentID: id}, Name: g.names[id]})
	}
	return out, nil
}

func (g groups) GetGroupByID(context.Context, uuid.UUID) (*domain.Group, error) { return g.group, nil }
func (g groups) GetMember(_ context.Context, _ uuid.UUID, u uuid.UUID) (*domain.GroupMember, error) {
	if g.members[u] {
		return &domain.GroupMember{StudentID: u}, nil
	}
	return nil, nil
}

func TestCourse_WholePath(t *testing.T) {
	ctx := context.Background()
	teacher, ali, stranger := uuid.New(), uuid.New(), uuid.New()
	g := groups{group: &domain.Group{ID: uuid.New(), TeacherID: teacher}, members: map[uuid.UUID]bool{ali: true}}
	repo := newMem()
	svc := NewService(repo, g)
	clock := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return clock }
	gid := g.group.ID

	if _, err := svc.CreateCourse(ctx, gid, ali, "X", ""); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("a student can't create a course: %v", err)
	}
	c, err := svc.CreateCourse(ctx, gid, teacher, " Ekskavator ", "")
	if err != nil || c.Title != "Ekskavator" {
		t.Fatal(err, c)
	}
	pub := true
	if err := svc.UpdateCourse(ctx, gid, c.ID, teacher, CourseUpdate{Published: &pub}); !errors.Is(err, errEmpty) {
		t.Fatalf("an empty course can't be published: %v", err)
	}
	m1, _ := svc.AddModule(ctx, gid, c.ID, teacher, "Kirish")
	m2, _ := svc.AddModule(ctx, gid, c.ID, teacher, "1-keys")
	if m2.Position != 1 {
		t.Fatalf("modules go to the end: %d", m2.Position)
	}
	if _, err := svc.AddLesson(ctx, gid, c.ID, m1.ID, teacher, "Kirish", "https://vimeo.com/1"); !errors.Is(err, errYouTube) {
		t.Fatalf("only YouTube: %v", err)
	}
	l1, _ := svc.AddLesson(ctx, gid, c.ID, m1.ID, teacher, "Kirish", "https://youtu.be/dQw4w9WgXcQ")
	l2, _ := svc.AddLesson(ctx, gid, c.ID, m2.ID, teacher, "Xavfsizlik", "https://youtu.be/aaaaaaaaaaa")

	if _, err := svc.GetCourse(ctx, gid, c.ID, ali); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("a draft is hidden from students: %v", err)
	}
	if err := svc.UpdateCourse(ctx, gid, c.ID, teacher, CourseUpdate{Published: &pub}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetCourse(ctx, gid, c.ID, stranger); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("not in the group: %v", err)
	}
	v, _ := svc.GetCourse(ctx, gid, c.ID, ali)
	if v.Total != 2 || v.Modules[0].Lessons[0].Locked || !v.Modules[1].Lessons[0].Locked {
		t.Fatalf("first lesson open, the next one locked: %+v", v)
	}
	if _, err := svc.ReportProgress(ctx, gid, c.ID, l2.ID, ali, Progress{PositionSec: 5, DurationSec: 60}); !errors.Is(err, errLocked) {
		t.Fatalf("a locked lesson can't be watched: %v", err)
	}

	// Перемотка вперёд: «досмотрено» не дальше прошедшего времени + запас.
	lv, _ := svc.ReportProgress(ctx, gid, c.ID, l1.ID, ali, Progress{PositionSec: 590, DurationSec: 600})
	if lv.WatchedSec != grace || lv.DurationSec != 600 || lv.Completed {
		t.Fatalf("skip ahead is not counted: %+v", lv)
	}
	clock = clock.Add(100 * time.Second)
	lv, _ = svc.ReportProgress(ctx, gid, c.ID, l1.ID, ali, Progress{PositionSec: 110, DurationSec: 1})
	if lv.WatchedSec != 110 || lv.DurationSec != 600 {
		t.Fatalf("real watching counts; the duration is kept: %+v", lv)
	}
	clock = clock.Add(490 * time.Second)
	lv, _ = svc.ReportProgress(ctx, gid, c.ID, l1.ID, ali, Progress{PositionSec: 598})
	if !lv.Completed {
		t.Fatalf("watched to the end (minus %d s): %+v", endSlack, lv)
	}
	v, _ = svc.GetCourse(ctx, gid, c.ID, ali)
	if v.Done != 1 || !v.Modules[0].Completed || v.Modules[1].Lessons[0].Locked {
		t.Fatalf("the next lesson opens: %+v", v)
	}
	sum, _ := svc.ListCourses(ctx, gid, ali)
	if len(sum) != 1 || sum[0].Done != 1 || sum[0].Total != 2 {
		t.Fatalf("list with progress: %+v", sum)
	}

	// Репетитор смотрит без записи прогресса; ученик ничего не меняет.
	if _, err := svc.ReportProgress(ctx, gid, c.ID, l2.ID, teacher, Progress{PositionSec: 10, DurationSec: 300}); err != nil {
		t.Fatal(err)
	}
	if p := repo.progress[[2]uuid.UUID{l2.ID, teacher}]; p != nil {
		t.Fatal("tutor's preview is not progress")
	}
	if repo.lessons[l2.ID].DurationSec != 300 {
		t.Fatal("tutor's preview teaches the duration")
	}
	if err := svc.DeleteLesson(ctx, gid, c.ID, l1.ID, ali); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("students don't edit: %v", err)
	}
	link := "https://youtu.be/bbbbbbbbbbb"
	if err := svc.UpdateLesson(ctx, gid, c.ID, l2.ID, teacher, LessonUpdate{Link: &link}); err != nil {
		t.Fatal(err)
	}
	if l := repo.lessons[l2.ID]; l.YouTubeID != "bbbbbbbbbbb" || l.DurationSec != 0 {
		t.Fatalf("another video — duration learned again: %+v", l)
	}
}

func TestParseCheckpoints(t *testing.T) {
	got := ParseCheckpoints(`02:15 Что проверить перед запуском?
a) *Уровень масла
b) Радио

0:40 Где тормоз?
a) Слева
b) *Справа

Без минуты?
a) *Да
b) Нет

1:00:05 Длинное видео?
a) *Да
b) *Тоже да`, 600)
	if len(got) != 4 || got[0].AtSec != 0 || got[1].AtSec != 40 || got[2].AtSec != 135 {
		t.Fatalf("sorted by minute, untimed first: %+v", got)
	}
	if !slices.Contains(got[0].Problems, problemNoTime) {
		t.Fatalf("a question without a minute: %+v", got[0])
	}
	if got[1].Body != "Где тормоз?" || !got[1].Options[1].IsCorrect || len(got[1].Problems) != 0 {
		t.Fatalf("a clean question: %+v", got[1])
	}
	last := got[3]
	if last.AtSec != 3605 || !slices.Contains(last.Problems, problemNotOne) || !slices.Contains(last.Problems, problemPastEnd) {
		t.Fatalf("hours, two correct, past the end: %+v", last)
	}
}

func TestCheckpoints_GateTheVideo(t *testing.T) {
	ctx := context.Background()
	teacher, ali, bek := uuid.New(), uuid.New(), uuid.New()
	g := groups{group: &domain.Group{ID: uuid.New(), TeacherID: teacher}, members: map[uuid.UUID]bool{ali: true, bek: true}}
	repo := newMem()
	svc := NewService(repo, g)
	clock := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return clock }
	gid := g.group.ID
	c, _ := svc.CreateCourse(ctx, gid, teacher, "C", "")
	m, _ := svc.AddModule(ctx, gid, c.ID, teacher, "M")
	l, _ := svc.AddLesson(ctx, gid, c.ID, m.ID, teacher, "L", "dQw4w9WgXcQ")
	pub := true
	_ = svc.UpdateCourse(ctx, gid, c.ID, teacher, CourseUpdate{Published: &pub})
	_, _ = svc.ReportProgress(ctx, gid, c.ID, l.ID, teacher, Progress{DurationSec: 60})

	text := "00:20 Тормоз?\na) Слева\nb) *Справа\n"
	if _, err := svc.SetCheckpoints(ctx, gid, c.ID, l.ID, ali, text, false); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("students don't set questions: %v", err)
	}
	if _, err := svc.SetCheckpoints(ctx, gid, c.ID, l.ID, teacher, "00:20 Q?\na) x\nb) y", false); !errors.Is(err, errCheckpoints) {
		t.Fatalf("no correct option — not saved: %v", err)
	}
	if _, err := svc.SetCheckpoints(ctx, gid, c.ID, l.ID, teacher, text, false); err != nil {
		t.Fatal(err)
	}
	back, _ := svc.CheckpointsText(ctx, gid, c.ID, l.ID, teacher)
	if p := ParseCheckpoints(back, 60); len(p) != 1 || p[0].AtSec != 20 || len(p[0].Problems) != 0 || !p[0].Options[1].IsCorrect {
		t.Fatalf("the text round-trips: %q %+v", back, p)
	}

	v, _ := svc.GetCourse(ctx, gid, c.ID, ali)
	cp := v.Modules[0].Lessons[0].Checkpoints[0]
	if cp.AtSec != 20 || cp.Passed || len(cp.Options) != 2 {
		t.Fatalf("the student sees the question, not the answer: %+v", cp)
	}
	right, wrong := cp.Options[1].ID, cp.Options[0].ID

	if _, _, err := svc.AnswerCheckpoint(ctx, gid, c.ID, l.ID, cp.ID, bek, right); !errors.Is(err, errNotReached) {
		t.Fatalf("answering before the minute: %v", err)
	}
	_, _ = svc.ReportProgress(ctx, gid, c.ID, l.ID, ali, Progress{PositionSec: 5})
	clock = clock.Add(100 * time.Second)
	lv, _ := svc.ReportProgress(ctx, gid, c.ID, l.ID, ali, Progress{PositionSec: 60})
	if lv.WatchedSec != 20 || lv.Completed {
		t.Fatalf("watching stops at the unanswered question: %+v", lv)
	}
	if ok, _, _ := svc.AnswerCheckpoint(ctx, gid, c.ID, l.ID, cp.ID, ali, wrong); ok {
		t.Fatal("a wrong answer doesn't pass")
	}
	ok, lv, err := svc.AnswerCheckpoint(ctx, gid, c.ID, l.ID, cp.ID, ali, right)
	if err != nil || !ok || !lv.Checkpoints[0].Passed || lv.Completed {
		t.Fatalf("right answer passes; the lesson isn't watched yet: %v %+v", err, lv)
	}
	clock = clock.Add(45 * time.Second)
	lv, _ = svc.ReportProgress(ctx, gid, c.ID, l.ID, ali, Progress{PositionSec: 60})
	if lv.WatchedSec != 60 || !lv.Completed {
		t.Fatalf("watched to the end with every question passed: %+v", lv)
	}
}

func TestLessonFiles(t *testing.T) {
	ctx := context.Background()
	teacher, ali := uuid.New(), uuid.New()
	g := groups{group: &domain.Group{ID: uuid.New(), TeacherID: teacher}, members: map[uuid.UUID]bool{ali: true}}
	material := &domain.File{ID: uuid.New(), OwnerID: teacher, Purpose: domain.FilePurposeLessonMaterial, Status: domain.FileStatusPending}
	audio := &domain.File{ID: uuid.New(), OwnerID: teacher, Purpose: domain.FilePurposeQuizAudio}
	store := fakeFiles{material.ID: material, audio.ID: audio}
	svc := NewService(newMem(), g).WithFiles(store)
	gid := g.group.ID
	c, _ := svc.CreateCourse(ctx, gid, teacher, "C", "")
	m, _ := svc.AddModule(ctx, gid, c.ID, teacher, "M")
	l1, _ := svc.AddLesson(ctx, gid, c.ID, m.ID, teacher, "1", "aaaaaaaaaaa")
	l2, _ := svc.AddLesson(ctx, gid, c.ID, m.ID, teacher, "2", "bbbbbbbbbbb")
	pub := true
	_ = svc.UpdateCourse(ctx, gid, c.ID, teacher, CourseUpdate{Published: &pub})

	if err := svc.AttachFile(ctx, gid, c.ID, l1.ID, teacher, audio.ID); !errors.Is(err, errMaterialFile) {
		t.Fatalf("a quiz recording is not a lesson material: %v", err)
	}
	if err := svc.AttachFile(ctx, gid, c.ID, l1.ID, ali, material.ID); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("students don't attach: %v", err)
	}
	for _, l := range []uuid.UUID{l1.ID, l2.ID} {
		if err := svc.AttachFile(ctx, gid, c.ID, l, teacher, material.ID); err != nil {
			t.Fatal(err)
		}
	}
	if material.Status != domain.FileStatusAttached {
		t.Fatal("an attached file is not cleaned up as pending")
	}
	v, _ := svc.GetCourse(ctx, gid, c.ID, ali)
	open, closed := v.Modules[0].Lessons[0].Files, v.Modules[0].Lessons[1].Files
	if len(open) != 1 || open[0].URL == "" || open[0].Name != "kabina.pdf" {
		t.Fatalf("an open lesson gives a link: %+v", open)
	}
	if len(closed) != 1 || closed[0].URL != "" {
		t.Fatalf("a locked lesson shows the name only: %+v", closed)
	}
	_ = svc.DetachFile(ctx, gid, c.ID, l1.ID, teacher, material.ID)
	v, _ = svc.GetCourse(ctx, gid, c.ID, ali)
	if len(v.Modules[0].Lessons[0].Files) != 0 {
		t.Fatal("detached")
	}
}

func score(n int16) *int16 { return &n }

func TestFinalTestAndCertificate(t *testing.T) {
	ctx := context.Background()
	teacher, ali := uuid.New(), uuid.New()
	g := groups{group: &domain.Group{ID: uuid.New(), TeacherID: teacher, Name: "Ekskavator-1"}, members: map[uuid.UUID]bool{ali: true}}
	final := &domain.Quiz{ID: uuid.New(), GroupID: g.group.ID, Title: "Yakuniy test", IsPublished: true}
	other := &domain.Quiz{ID: uuid.New(), GroupID: uuid.New()}
	qz := fakeQuizzes{quizzes: map[uuid.UUID]*domain.Quiz{final.ID: final, other.ID: other}, attempts: map[uuid.UUID][]*domain.QuizAttempt{}}
	repo := newMem()
	svc := NewService(repo, g).WithResults(qz, fakeUsers{teacher: "Karimov B.", ali: "Ali Valiyev"})
	clock := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return clock }
	gid := g.group.ID
	c, _ := svc.CreateCourse(ctx, gid, teacher, "Ekskavator operatori", "")
	m, _ := svc.AddModule(ctx, gid, c.ID, teacher, "M")
	l, _ := svc.AddLesson(ctx, gid, c.ID, m.ID, teacher, "L", "aaaaaaaaaaa")
	pub, bad, fid, pass := true, other.ID.String(), final.ID.String(), 80
	_ = svc.UpdateCourse(ctx, gid, c.ID, teacher, CourseUpdate{Published: &pub})
	if err := svc.UpdateCourse(ctx, gid, c.ID, teacher, CourseUpdate{FinalQuizID: &bad}); !errors.Is(err, errFinalQuiz) {
		t.Fatalf("a quiz of another group: %v", err)
	}
	if err := svc.UpdateCourse(ctx, gid, c.ID, teacher, CourseUpdate{FinalQuizID: &fid, PassPercent: &pass}); err != nil {
		t.Fatal(err)
	}

	v, _ := svc.GetCourse(ctx, gid, c.ID, ali)
	if v.Final == nil || !v.Final.Locked || v.Final.PassPercent != 80 || !v.Final.Published || v.Completed {
		t.Fatalf("the final test waits for the lessons: %+v", v.Final)
	}
	if _, err := svc.IssueCertificate(ctx, gid, c.ID, ali); !errors.Is(err, errNotCompleted) {
		t.Fatalf("no certificate before the course is done: %v", err)
	}
	_, _ = svc.ReportProgress(ctx, gid, c.ID, l.ID, ali, Progress{PositionSec: 1, DurationSec: 20})
	clock = clock.Add(30 * time.Second)
	_, _ = svc.ReportProgress(ctx, gid, c.ID, l.ID, ali, Progress{PositionSec: 20})

	qz.attempts[ali] = []*domain.QuizAttempt{{Score: score(7), MaxScore: 10}, {MaxScore: 10}}
	v, _ = svc.GetCourse(ctx, gid, c.ID, ali)
	if v.Final.Locked || *v.Final.BestPercent != 70 || v.Final.Passed || v.Completed {
		t.Fatalf("70%% is below the 80%% pass mark: %+v %v", v.Final, v.Completed)
	}
	qz.attempts[ali] = append(qz.attempts[ali], &domain.QuizAttempt{Score: score(9), MaxScore: 10})
	v, _ = svc.GetCourse(ctx, gid, c.ID, ali)
	if !v.Final.Passed || !v.Completed || v.Certificate != nil {
		t.Fatalf("passed with 90%%: %+v", v)
	}
	if _, err := svc.IssueCertificate(ctx, gid, c.ID, teacher); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("the tutor doesn't get one: %v", err)
	}
	cert, err := svc.IssueCertificate(ctx, gid, c.ID, ali)
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^MAMU-[2-9A-HJKMNP-Z]{4}-[2-9A-HJKMNP-Z]{4}$`).MatchString(cert.Number) ||
		cert.StudentName != "Ali Valiyev" || cert.TeacherName != "Karimov B." || cert.GroupName != "Ekskavator-1" {
		t.Fatalf("certificate: %+v", cert)
	}
	again, _ := svc.IssueCertificate(ctx, gid, c.ID, ali)
	if again.Number != cert.Number {
		t.Fatal("asking again gives the same certificate")
	}
	v, _ = svc.GetCourse(ctx, gid, c.ID, ali)
	if v.Certificate == nil || v.Certificate.Number != cert.Number {
		t.Fatalf("the course shows the certificate: %+v", v.Certificate)
	}
	if found, _ := svc.CertificateByNumber(ctx, cert.Number); found == nil {
		t.Fatal("found by number for the QR check")
	}

	pdf, err := CertificatePDF(cert, "https://api.mamu.education/api/v1/certificates/"+cert.Number)
	if err != nil || !bytes.HasPrefix(pdf, []byte("%PDF-")) || len(pdf) < 10_000 {
		t.Fatalf("a real PDF with the font: %v, %d bytes", err, len(pdf))
	}
}

func TestProgressForTheCentre(t *testing.T) {
	ctx := context.Background()
	teacher, ali, bek := uuid.New(), uuid.New(), uuid.New()
	g := groups{group: &domain.Group{ID: uuid.New(), TeacherID: teacher, Name: "G"},
		members: map[uuid.UUID]bool{ali: true, bek: true}, names: map[uuid.UUID]string{ali: "Ali", bek: "Bek"}}
	final := &domain.Quiz{ID: uuid.New(), GroupID: g.group.ID, Title: "F"}
	qz := fakeQuizzes{quizzes: map[uuid.UUID]*domain.Quiz{final.ID: final}, attempts: map[uuid.UUID][]*domain.QuizAttempt{}}
	svc := NewService(newMem(), g).WithResults(qz, fakeUsers{teacher: "T", ali: "Ali", bek: "Bek"})
	clock := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return clock }
	gid := g.group.ID
	c, _ := svc.CreateCourse(ctx, gid, teacher, "C", "")
	m, _ := svc.AddModule(ctx, gid, c.ID, teacher, "M")
	l1, _ := svc.AddLesson(ctx, gid, c.ID, m.ID, teacher, "Kirish", "aaaaaaaaaaa")
	_, _ = svc.AddLesson(ctx, gid, c.ID, m.ID, teacher, "Kabina", "bbbbbbbbbbb")
	pub, fid := true, final.ID.String()
	_ = svc.UpdateCourse(ctx, gid, c.ID, teacher, CourseUpdate{Published: &pub, FinalQuizID: &fid})

	_, _ = svc.ReportProgress(ctx, gid, c.ID, l1.ID, ali, Progress{PositionSec: 1, DurationSec: 10})
	clock = clock.Add(20 * time.Second)
	_, _ = svc.ReportProgress(ctx, gid, c.ID, l1.ID, ali, Progress{PositionSec: 10})
	qz.attempts[ali] = []*domain.QuizAttempt{{Score: score(6), MaxScore: 10}}

	if _, err := svc.Progress(ctx, gid, c.ID, ali); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("students don't see the others: %v", err)
	}
	got, err := svc.Progress(ctx, gid, c.ID, teacher)
	if err != nil || len(got) != 2 {
		t.Fatal(err, got)
	}
	a, b := got[0], got[1]
	if a.Name != "Ali" || a.Done != 1 || a.Total != 2 || a.Current != "Kabina" || a.LastActivity == nil ||
		a.FinalPercent == nil || *a.FinalPercent != 60 || a.FinalPassed || a.Completed {
		t.Fatalf("Ali: one lesson, now on Kabina, 60%% < 70%%: %+v", a)
	}
	if b.Name != "Bek" || b.Done != 0 || b.Current != "Kirish" || b.LastActivity != nil || b.FinalPercent != nil {
		t.Fatalf("Bek hasn't started: %+v", b)
	}
}
