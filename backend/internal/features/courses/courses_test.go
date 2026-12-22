package courses

import (
	"context"
	"errors"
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
	courses  map[uuid.UUID]*domain.Course
	modules  map[uuid.UUID]*domain.CourseModule
	lessons  map[uuid.UUID]*domain.CourseLesson
	progress map[[2]uuid.UUID]*domain.LessonProgress
}

func newMem() *memRepo {
	return &memRepo{map[uuid.UUID]*domain.Course{}, map[uuid.UUID]*domain.CourseModule{},
		map[uuid.UUID]*domain.CourseLesson{}, map[[2]uuid.UUID]*domain.LessonProgress{}}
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

type groups struct {
	group   *domain.Group
	members map[uuid.UUID]bool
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
