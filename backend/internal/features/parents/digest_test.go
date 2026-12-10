package parents

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

var tashkent = time.FixedZone("UZT", 5*3600)

func TestWeekStart_MondayInTashkent(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"2026-12-13 20:00", "2026-12-07"}, // воскресенье вечер — неделя с понедельника 7-го
		{"2026-12-07 00:00", "2026-12-07"}, // сам понедельник
		{"2026-12-10 09:00", "2026-12-07"},
	} {
		in, _ := time.ParseInLocation("2006-01-02 15:04", tc.in, tashkent)
		if got := weekStart(in).Format("2006-01-02"); got != tc.want {
			t.Errorf("%s: %s, want %s", tc.in, got, tc.want)
		}
	}
}

// Ребёнок с одной группой: оценки, посещаемость и задания с датами вокруг недели.
type weekGrades struct{}

func (weekGrades) ListByGroupStudent(context.Context, uuid.UUID, uuid.UUID) ([]*domain.Grade, error) {
	at := func(s string) time.Time { v, _ := time.ParseInLocation("2006-01-02 15:04", s, tashkent); return v }
	return []*domain.Grade{
		{Value: 90, MaxValue: 100, GradedAt: at("2026-12-08 10:00")},
		{Value: 2, MaxValue: 3, GradedAt: at("2026-12-13 18:00")},
		{Value: 50, MaxValue: 100, GradedAt: at("2026-12-06 23:59")}, // прошлая неделя
	}, nil
}

type weekAttendance struct{}

func (weekAttendance) ListByGroupStudent(context.Context, uuid.UUID, uuid.UUID) ([]*domain.Attendance, error) {
	d := func(s string) time.Time { v, _ := time.Parse("2006-01-02", s); return v } // DATE из БД — UTC
	return []*domain.Attendance{
		{Status: domain.AttendanceAbsent, LessonDate: d("2026-12-07")},
		{Status: domain.AttendanceLate, LessonDate: d("2026-12-13")},
		{Status: domain.AttendanceAbsent, LessonDate: d("2026-12-06")}, // прошлая неделя
		{Status: domain.AttendancePresent, LessonDate: d("2026-12-09")},
	}, nil
}

type weekGroups struct{ student uuid.UUID }

func (weekGroups) ListGroupsByStudent(context.Context, uuid.UUID) ([]*domain.Group, error) {
	return []*domain.Group{{ID: uuid.New(), Name: "English A1"}}, nil
}
func (weekGroups) ListSchedule(context.Context, uuid.UUID) ([]domain.ScheduleSlot, error) {
	return nil, nil
}
func (g weekGroups) ListMembers(context.Context, uuid.UUID) ([]*domain.GroupMemberDetail, error) {
	total, left := int16(8), 7
	return []*domain.GroupMemberDetail{{GroupMember: domain.GroupMember{StudentID: g.student, PackageLessons: &total}, LessonsLeft: &left}}, nil
}

type weekHomework struct{}

func (weekHomework) ListForStudent(context.Context, uuid.UUID, uuid.UUID) ([]*domain.ChildAssignment, error) {
	recent, old := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC), time.Date(2026, 10, 1, 12, 0, 0, 0, time.UTC)
	return []*domain.ChildAssignment{{DueDate: &recent}, {DueDate: &old}}, nil
}

type recNotify struct {
	got []map[string]string
}

func (r *recNotify) Notify(_ context.Context, _ uuid.UUID, kind string, p map[string]string) error {
	if kind == "weekly_digest" {
		r.got = append(r.got, p)
	}
	return nil
}

type digestRepo struct {
	Repository
	links   []*domain.ChildLink
	claimed map[string]bool
}

func (r *digestRepo) ListAllChildren(context.Context) ([]*domain.ChildLink, error) {
	return r.links, nil
}

func (r *digestRepo) ClaimDigest(_ context.Context, p, s uuid.UUID, w time.Time) (bool, error) {
	k := p.String() + s.String() + w.Format("2006-01-02")
	if r.claimed[k] {
		return false, nil
	}
	r.claimed[k] = true
	return true, nil
}

func TestWeeklyDigest_CountsWeekAndSendsOncePerWeek(t *testing.T) {
	student, parent := uuid.New(), uuid.New()
	repo := &digestRepo{
		links:   []*domain.ChildLink{{ParentLink: domain.ParentLink{ParentID: parent, StudentID: student}, StudentName: "Ali"}},
		claimed: map[string]bool{},
	}
	n := &recNotify{}
	svc := NewService(repo, weekGrades{}, weekAttendance{}, weekGroups{student: student}).
		WithHomework(weekHomework{}).WithNotifier(n)
	ctx := context.Background()
	at := func(s string) time.Time { v, _ := time.ParseInLocation("2006-01-02 15:04", s, tashkent); return v }

	if sent, _ := svc.SendWeeklyDigests(ctx, at("2026-12-13 18:59"), tashkent); sent != 0 {
		t.Fatal("sent before Sunday 19:00")
	}
	if sent, _ := svc.SendWeeklyDigests(ctx, at("2026-12-12 20:00"), tashkent); sent != 0 {
		t.Fatal("sent on Saturday")
	}
	sent, err := svc.SendWeeklyDigests(ctx, at("2026-12-13 19:05"), tashkent)
	if err != nil || sent != 1 {
		t.Fatalf("sent %d, err %v", sent, err)
	}
	if again, _ := svc.SendWeeklyDigests(ctx, at("2026-12-13 21:00"), tashkent); again != 0 {
		t.Fatal("sent twice in one week")
	}
	want := map[string]string{
		"student": "Ali", "week": "07.12–13.12", "grades": "2", "avg": "78%",
		"absences": "1", "late": "1", "overdue": "1", "package": "English A1 7/8",
	}
	for k, v := range want {
		if n.got[0][k] != v {
			t.Errorf("%s = %q, want %q", k, n.got[0][k], v)
		}
	}
}
