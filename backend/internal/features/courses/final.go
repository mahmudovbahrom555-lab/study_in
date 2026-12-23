package courses

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

// Итоговый тест и сертификат (этап 4). Итоговый тест — обычный тест группы;
// курс пройден, когда пройдены все уроки и лучшая попытка теста не ниже
// проходного балла. Ученик сам получает сертификат «теория пройдена».

// Quizzes — тесты группы и попытки ученика (модуль quizzes).
type Quizzes interface {
	GetQuizByID(ctx context.Context, id uuid.UUID) (*domain.Quiz, error)
	ListAttempts(ctx context.Context, quizID uuid.UUID, studentID *uuid.UUID) ([]*domain.QuizAttempt, error)
}

// Users — имена для сертификата.
type Users interface {
	GetUserByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
}

// FinalView — итоговый тест в оглавлении.
type FinalView struct {
	QuizID      uuid.UUID `json:"quiz_id"`
	Title       string    `json:"title"`
	PassPercent int       `json:"pass_percent"`
	BestPercent *int      `json:"best_percent,omitempty"` // лучшая законченная попытка ученика
	Passed      bool      `json:"passed"`
	Locked      bool      `json:"locked"` // уроки ещё не пройдены
}

// CertificateView — выданный сертификат.
type CertificateView struct {
	Number   string    `json:"number"`
	IssuedAt time.Time `json:"issued_at"`
}

var (
	errFinalQuiz    = domain.NewError("FINAL_QUIZ_INVALID", "pick a published quiz of this group", domain.ErrValidation)
	errPassPercent  = domain.NewError("VALIDATION", "pass mark is 1–100%", domain.ErrValidation)
	errNotCompleted = domain.NewError("COURSE_NOT_COMPLETED", "finish all lessons and pass the final test first", domain.ErrForbidden)
)

// WithResults включает итоговый тест и сертификаты.
func (s *Service) WithResults(q Quizzes, u Users) *Service {
	s.quizzes, s.users = q, u
	return s
}

// setFinal — итоговый тест курса: тест этой группы ("" — убрать).
func (s *Service) setFinal(ctx context.Context, c *domain.Course, quizID string) error {
	if quizID == "" {
		c.FinalQuizID = nil
		return nil
	}
	id, err := uuid.Parse(quizID)
	if err != nil || s.quizzes == nil {
		return errFinalQuiz
	}
	q, err := s.quizzes.GetQuizByID(ctx, id)
	if err != nil {
		return err
	}
	if q == nil || q.GroupID != c.GroupID {
		return errFinalQuiz
	}
	c.FinalQuizID = &id
	return nil
}

// final — итоговый тест в оглавлении; nil — его нет. lessonsDone — все уроки пройдены.
func (s *Service) final(ctx context.Context, c *domain.Course, owner bool, userID uuid.UUID, lessonsDone bool) (*FinalView, error) {
	if c.FinalQuizID == nil || s.quizzes == nil {
		return nil, nil
	}
	q, err := s.quizzes.GetQuizByID(ctx, *c.FinalQuizID)
	if err != nil || q == nil {
		return nil, err
	}
	f := &FinalView{QuizID: q.ID, Title: q.Title, PassPercent: c.PassPercent}
	if owner {
		return f, nil
	}
	f.Locked = !lessonsDone
	attempts, err := s.quizzes.ListAttempts(ctx, q.ID, &userID)
	if err != nil {
		return nil, err
	}
	for _, a := range attempts {
		if a.Score == nil || a.MaxScore <= 0 {
			continue // не закончена
		}
		p := int(*a.Score) * 100 / int(a.MaxScore)
		if f.BestPercent == nil || p > *f.BestPercent {
			f.BestPercent = &p
		}
	}
	f.Passed = f.BestPercent != nil && *f.BestPercent >= c.PassPercent
	return f, nil
}

// IssueCertificate — сертификат ученику, прошедшему курс; повторный вызов
// возвращает тот же.
func (s *Service) IssueCertificate(ctx context.Context, groupID, courseID, userID uuid.UUID) (*domain.Certificate, error) {
	c, owner, err := s.course(ctx, groupID, courseID, userID)
	if err != nil {
		return nil, err
	}
	if owner {
		return nil, domain.ErrForbidden
	}
	if have, err := s.repo.GetCertificate(ctx, courseID, userID); err != nil || have != nil {
		return have, err
	}
	v, err := s.view(ctx, c, false, userID)
	if err != nil {
		return nil, err
	}
	if !v.Completed {
		return nil, errNotCompleted
	}
	if s.users == nil {
		return nil, domain.ErrNotFound
	}
	g, err := s.groups.GetGroupByID(ctx, groupID)
	if err != nil {
		return nil, err
	}
	student, err := s.users.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	teacher, err := s.users.GetUserByID(ctx, g.TeacherID)
	if err != nil {
		return nil, err
	}
	if student == nil || teacher == nil {
		return nil, domain.ErrNotFound
	}
	cert := &domain.Certificate{
		ID: uuid.New(), CourseID: courseID, StudentID: userID,
		StudentName: student.Name, CourseTitle: c.Title, GroupName: g.Name, TeacherName: teacher.Name,
		IssuedAt: s.now(),
	}
	// Номер случайный; совпадение почти невозможно, но проверяет база.
	for range 3 {
		if cert.Number, err = certificateNumber(); err != nil {
			return nil, err
		}
		err = s.repo.CreateCertificate(ctx, cert)
		if !errors.Is(err, ErrNumberTaken) {
			break
		}
	}
	if err != nil {
		return nil, err
	}
	return cert, nil
}

// ErrNumberTaken — такой номер сертификата уже есть (репозиторий).
var ErrNumberTaken = errors.New("certificate number taken")

// CertificateByNumber — сертификат для проверки по QR; nil — нет такого.
func (s *Service) CertificateByNumber(ctx context.Context, number string) (*domain.Certificate, error) {
	return s.repo.GetCertificateByNumber(ctx, number)
}

// certAlphabet — без похожих символов (0/O, 1/I/L): номер читают с бумаги.
const certAlphabet = "23456789ABCDEFGHJKMNPQRSTUVWXYZ"

// certificateNumber: «MAMU-7K3Q-9XWD».
func certificateNumber() (string, error) {
	b := make([]byte, 8)
	for i := range b {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(certAlphabet))))
		if err != nil {
			return "", fmt.Errorf("certificate number: %w", err)
		}
		b[i] = certAlphabet[n.Int64()]
	}
	return "MAMU-" + string(b[:4]) + "-" + string(b[4:]), nil
}
