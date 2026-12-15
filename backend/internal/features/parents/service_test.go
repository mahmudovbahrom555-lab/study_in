package parents_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/parents"
)

// ─── in-memory repo ───────────────────────────────────────────────────────────

type memRepo struct {
	links map[string]*domain.ParentLink
	codes map[string]*domain.ParentLinkCode
	// итог недели: отправлено (parent|student + неделя)
	digests map[string]bool
}

func newMemRepo() *memRepo {
	return &memRepo{
		links: make(map[string]*domain.ParentLink),
		codes: make(map[string]*domain.ParentLinkCode),
	}
}

// tutorID — репетитор группы Math в stubGroups.
var tutorID = uuid.New()

func (r *memRepo) TeacherContacts(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]parents.TeacherContact, error) {
	phone := "+998901112233"
	out := map[uuid.UUID]parents.TeacherContact{}
	for _, id := range ids {
		if id == tutorID {
			out[id] = parents.TeacherContact{ID: id, Name: "Dilnoza", Phone: &phone}
		}
	}
	return out, nil
}

func (r *memRepo) ListAllChildren(_ context.Context) ([]*domain.ChildLink, error) {
	var out []*domain.ChildLink
	for _, l := range r.links {
		out = append(out, &domain.ChildLink{ParentLink: *l, StudentName: "Ali"})
	}
	return out, nil
}

func (r *memRepo) ClaimDigest(_ context.Context, p, st uuid.UUID, week time.Time) (bool, error) {
	if r.digests == nil {
		r.digests = map[string]bool{}
	}
	k := key(p, st) + week.Format("2006-01-02")
	if r.digests[k] {
		return false, nil
	}
	r.digests[k] = true
	return true, nil
}

func (r *memRepo) CreateLinkCode(_ context.Context, c *domain.ParentLinkCode) error {
	cp := *c
	r.codes[c.Code] = &cp
	return nil
}
func (r *memRepo) GetActiveLinkCode(_ context.Context, code string) (*domain.ParentLinkCode, error) {
	c, ok := r.codes[code]
	if !ok || time.Now().After(c.ExpiresAt) {
		return nil, nil
	}
	cp := *c
	return &cp, nil
}

func key(p, s uuid.UUID) string { return p.String() + ":" + s.String() }

func (r *memRepo) Link(_ context.Context, l *domain.ParentLink) error {
	cp := *l
	r.links[key(l.ParentID, l.StudentID)] = &cp
	return nil
}
func (r *memRepo) Unlink(_ context.Context, p, s uuid.UUID) error {
	delete(r.links, key(p, s))
	return nil
}
func (r *memRepo) GetLink(_ context.Context, p, s uuid.UUID) (*domain.ParentLink, error) {
	l, ok := r.links[key(p, s)]
	if !ok {
		return nil, nil
	}
	cp := *l
	return &cp, nil
}
func (r *memRepo) ListChildren(_ context.Context, p uuid.UUID) ([]*domain.ChildLink, error) {
	var out []*domain.ChildLink
	for _, l := range r.links {
		if l.ParentID == p {
			out = append(out, &domain.ChildLink{ParentLink: *l, StudentName: "Bekzod"})
		}
	}
	return out, nil
}
func (r *memRepo) ListParents(_ context.Context, s uuid.UUID) ([]*domain.ParentLink, error) {
	var out []*domain.ParentLink
	for _, l := range r.links {
		if l.StudentID == s {
			cp := *l
			out = append(out, &cp)
		}
	}
	return out, nil
}

// ─── stubs ────────────────────────────────────────────────────────────────────

type stubGrades struct{}

func (stubGrades) ListByGroupStudent(_ context.Context, _, _ uuid.UUID) ([]*domain.Grade, error) {
	return []*domain.Grade{{Value: 90, MaxValue: 100}}, nil
}

type stubAttendance struct{}

func (stubAttendance) ListByGroupStudent(_ context.Context, _, _ uuid.UUID) ([]*domain.Attendance, error) {
	return []*domain.Attendance{{Status: domain.AttendancePresent, LessonDate: time.Now()}}, nil
}

type stubGroups struct{}

func (stubGroups) ListGroupsByStudent(_ context.Context, _ uuid.UUID) ([]*domain.Group, error) {
	return []*domain.Group{{ID: groupID, Name: "Math", TeacherID: tutorID}}, nil
}

func (stubGroups) ListSchedule(_ context.Context, _ uuid.UUID) ([]domain.ScheduleSlot, error) {
	return []domain.ScheduleSlot{{Weekday: 1, StartTime: "17:00", DurationMin: 60}}, nil
}

func (stubGroups) ListMembers(_ context.Context, _ uuid.UUID) ([]*domain.GroupMemberDetail, error) {
	total, left := int16(8), 7
	return []*domain.GroupMemberDetail{
		{GroupMember: domain.GroupMember{StudentID: uuid.New()}},
		{GroupMember: domain.GroupMember{StudentID: studentID, PackageLessons: &total}, LessonsLeft: &left},
	}, nil
}

// stubHomework: одно просрочено, одно ждёт сдачи, одно сдано.
type stubHomework struct{}

func (stubHomework) ListForStudent(_ context.Context, _, _ uuid.UUID) ([]*domain.ChildAssignment, error) {
	past, future, done := time.Now().Add(-48*time.Hour), time.Now().Add(48*time.Hour), time.Now()
	return []*domain.ChildAssignment{
		{Title: "late", DueDate: &past},
		{Title: "soon", DueDate: &future},
		{Title: "done", DueDate: &past, SubmittedAt: &done},
	}, nil
}

// ─── helpers ─────────────────────────────────────────────────────────────────

var (
	parentID  = uuid.New()
	studentID = uuid.New()
	groupID   = uuid.New()
)

func buildSvc() *parents.Service {
	return parents.NewService(newMemRepo(), stubGrades{}, stubAttendance{}, stubGroups{})
}

// ─── tests ────────────────────────────────────────────────────────────────────

func TestLinkChild_Success(t *testing.T) {
	svc := buildSvc()
	link, err := svc.LinkChild(context.Background(), parentID, studentID)
	require.NoError(t, err)
	assert.Equal(t, studentID, link.StudentID)
}

func TestLinkChild_DuplicateForbidden(t *testing.T) {
	svc := buildSvc()
	_, _ = svc.LinkChild(context.Background(), parentID, studentID)
	_, err := svc.LinkChild(context.Background(), parentID, studentID)
	assert.ErrorIs(t, err, domain.ErrConflict)
}

func TestUnlinkChild_Success(t *testing.T) {
	svc := buildSvc()
	_, _ = svc.LinkChild(context.Background(), parentID, studentID)
	err := svc.UnlinkChild(context.Background(), parentID, studentID)
	require.NoError(t, err)

	children, _ := svc.ListChildren(context.Background(), parentID)
	assert.Len(t, children, 0)
}

func TestUnlinkChild_NotFound(t *testing.T) {
	svc := buildSvc()
	err := svc.UnlinkChild(context.Background(), parentID, studentID)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestChildGrades_RequiresLink(t *testing.T) {
	svc := buildSvc()
	_, err := svc.ChildGrades(context.Background(), parentID, studentID, groupID)
	assert.ErrorIs(t, err, domain.ErrForbidden)
}

func TestChildGrades_LinkedParent(t *testing.T) {
	svc := buildSvc()
	_, _ = svc.LinkChild(context.Background(), parentID, studentID)
	grades, err := svc.ChildGrades(context.Background(), parentID, studentID, groupID)
	require.NoError(t, err)
	assert.Len(t, grades, 1)
}

func TestChildAttendance_RequiresLink(t *testing.T) {
	svc := buildSvc()
	_, err := svc.ChildAttendance(context.Background(), parentID, studentID, groupID)
	assert.ErrorIs(t, err, domain.ErrForbidden)
}

func TestChildGroups_LinkedParent(t *testing.T) {
	svc := buildSvc()
	_, _ = svc.LinkChild(context.Background(), parentID, studentID)
	groups, err := svc.ChildGroups(context.Background(), parentID, studentID)
	require.NoError(t, err)
	assert.Len(t, groups, 1)
}

// ─── link codes ───────────────────────────────────────────────────────────────

func TestCreateLinkCode_Format(t *testing.T) {
	svc := buildSvc()
	c, err := svc.CreateLinkCode(context.Background(), studentID, false)
	require.NoError(t, err)
	assert.Len(t, c.Code, 6)
	assert.Regexp(t, `^[2-9A-HJ-NP-Z]{6}$`, c.Code, "no ambiguous 0/O/1/I")
	assert.Equal(t, studentID, c.StudentID)
	assert.WithinDuration(t, time.Now().Add(24*time.Hour), c.ExpiresAt, time.Minute)
}

func TestCreateLinkCode_InviteLivesAWeek(t *testing.T) {
	svc := buildSvc()
	c, err := svc.CreateLinkCode(context.Background(), studentID, true)
	require.NoError(t, err)
	assert.Regexp(t, `^[2-9A-HJ-NP-Z]{8}$`, c.Code)
	assert.WithinDuration(t, time.Now().Add(7*24*time.Hour), c.ExpiresAt, time.Minute)

	// По коду из ссылки родитель привязывается так же, как по обычному.
	link, err := svc.LinkByCode(context.Background(), parentID, c.Code)
	require.NoError(t, err)
	assert.Equal(t, studentID, link.StudentID)
}

func TestLinkByCode_Success_NormalizesInput(t *testing.T) {
	svc := buildSvc()
	c, err := svc.CreateLinkCode(context.Background(), studentID, false)
	require.NoError(t, err)

	// Родитель может ввести код строчными буквами и с пробелами.
	typed := " " + c.Code[:3] + " " + strings.ToLower(c.Code[3:]) + " "
	link, err := svc.LinkByCode(context.Background(), parentID, typed)
	require.NoError(t, err)
	assert.Equal(t, studentID, link.StudentID)
	assert.Equal(t, parentID, link.ParentID)
}

func TestLinkByCode_AlreadyLinkedIsSuccess(t *testing.T) {
	svc := buildSvc()
	ctx := context.Background()
	c, err := svc.CreateLinkCode(ctx, studentID, false)
	require.NoError(t, err)
	first, err := svc.LinkByCode(ctx, parentID, c.Code)
	require.NoError(t, err)

	// Повторное нажатие «Привязать» — та же привязка, а не ошибка.
	again, err := svc.LinkByCode(ctx, parentID, c.Code)
	require.NoError(t, err)
	assert.Equal(t, first.ID, again.ID)
}

func TestLinkByCode_InvalidCode(t *testing.T) {
	svc := buildSvc()
	_, err := svc.LinkByCode(context.Background(), parentID, "ZZZZZZ")
	assert.ErrorIs(t, err, domain.ErrValidation)
}

func TestLinkByCode_ExpiredCode(t *testing.T) {
	repo := newMemRepo()
	svc := parents.NewService(repo, stubGrades{}, stubAttendance{}, stubGroups{})
	require.NoError(t, repo.CreateLinkCode(context.Background(), &domain.ParentLinkCode{
		Code: "ABC234", StudentID: studentID, ExpiresAt: time.Now().Add(-time.Minute),
	}))
	_, err := svc.LinkByCode(context.Background(), parentID, "ABC234")
	assert.ErrorIs(t, err, domain.ErrValidation)
}

func TestLinkByCode_SecondParentCanUseSameCode(t *testing.T) {
	svc := buildSvc()
	c, err := svc.CreateLinkCode(context.Background(), studentID, false)
	require.NoError(t, err)
	_, err = svc.LinkByCode(context.Background(), parentID, c.Code)
	require.NoError(t, err)
	_, err = svc.LinkByCode(context.Background(), uuid.New(), c.Code)
	assert.NoError(t, err)
}

func TestChildSummary_CardFacts(t *testing.T) {
	ctx := context.Background()
	svc := buildSvc().WithHomework(stubHomework{})
	_, err := svc.ChildSummary(ctx, parentID, studentID, time.Now())
	assert.ErrorIs(t, err, domain.ErrForbidden, "не привязан — ничего не видно")

	_, _ = svc.LinkChild(ctx, parentID, studentID)
	sums, err := svc.ChildSummary(ctx, parentID, studentID, time.Now())
	require.NoError(t, err)
	require.Len(t, sums, 1)
	s := sums[0]
	assert.Equal(t, "Math", s.Name)
	assert.Len(t, s.Schedule, 1)
	require.NotNil(t, s.PackageLeft)
	assert.Equal(t, 7, *s.PackageLeft, "абонемент — именно этого ребёнка")
	assert.Equal(t, int16(8), *s.PackageTotal)
	assert.Equal(t, 1, s.HomeworkOverdue)
	assert.Equal(t, 1, s.HomeworkPending)
	require.NotNil(t, s.Teacher, "родитель видит, кто ведёт группу")
	assert.Equal(t, "Dilnoza", s.Teacher.Name)
	assert.Equal(t, "+998901112233", *s.Teacher.Phone)
}

func TestChildAssignments_OnlyChildsGroups(t *testing.T) {
	ctx := context.Background()
	svc := buildSvc().WithHomework(stubHomework{})
	_, _ = svc.LinkChild(ctx, parentID, studentID)

	list, err := svc.ChildAssignments(ctx, parentID, studentID, groupID)
	require.NoError(t, err)
	assert.Len(t, list, 3)

	_, err = svc.ChildAssignments(ctx, parentID, studentID, uuid.New())
	assert.ErrorIs(t, err, domain.ErrForbidden, "группа, где ребёнок не учится")
	_, err = svc.ChildAssignments(ctx, uuid.New(), studentID, groupID)
	assert.ErrorIs(t, err, domain.ErrForbidden, "чужой родитель")
}
