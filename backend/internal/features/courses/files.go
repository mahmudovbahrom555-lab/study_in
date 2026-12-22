package courses

import (
	"context"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

// Материалы к уроку (этап 3): PDF, Word, презентации, фото. Репетитор
// загружает файл в общее хранилище (POST /files, purpose=lesson_material) и
// прикрепляет к уроку; ученик скачивает по временной ссылке, когда урок открыт.

// Files — общее хранилище файлов: найти, прикрепить, временная ссылка.
type Files interface {
	GetFile(ctx context.Context, id uuid.UUID) (*domain.File, error)
	MarkAttached(ctx context.Context, id uuid.UUID) error
	SignedURL(ctx context.Context, f *domain.File) (string, error)
}

// LessonFile — файл урока для оглавления.
type LessonFile struct {
	LessonID uuid.UUID `db:"lesson_id"`
	domain.File
}

// FileView — материал урока; URL пустой, пока урок закрыт.
type FileView struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	MimeType string    `json:"mime_type"`
	Size     int64     `json:"size_bytes"`
	URL      string    `json:"url,omitempty"`
}

var errMaterialFile = domain.NewError("FILE_INVALID", "upload the file as a lesson material first", domain.ErrValidation)

// WithFiles включает материалы к урокам; без хранилища их нет.
func (s *Service) WithFiles(f Files) *Service {
	s.files = f
	return s
}

// AttachFile прикрепляет к уроку загруженный репетитором материал.
func (s *Service) AttachFile(ctx context.Context, groupID, courseID, lessonID, userID, fileID uuid.UUID) error {
	if _, err := s.owned(ctx, groupID, courseID, userID); err != nil {
		return err
	}
	if _, _, err := s.lesson(ctx, courseID, lessonID); err != nil {
		return err
	}
	if s.files == nil {
		return domain.ErrNotFound
	}
	f, err := s.files.GetFile(ctx, fileID)
	if err != nil {
		return err
	}
	if f == nil || f.OwnerID != userID || f.Purpose != domain.FilePurposeLessonMaterial {
		return errMaterialFile
	}
	if err := s.files.MarkAttached(ctx, f.ID); err != nil {
		return err
	}
	return s.repo.AddLessonFile(ctx, lessonID, fileID)
}

// DetachFile убирает материал из урока.
func (s *Service) DetachFile(ctx context.Context, groupID, courseID, lessonID, userID, fileID uuid.UUID) error {
	if _, err := s.owned(ctx, groupID, courseID, userID); err != nil {
		return err
	}
	if _, _, err := s.lesson(ctx, courseID, lessonID); err != nil {
		return err
	}
	return s.repo.RemoveLessonFile(ctx, lessonID, fileID)
}

// fileViews — материалы уроков курса; ссылки — только к открытым урокам
// (locked решает вызывающий: у репетитора всё открыто).
func (s *Service) fileViews(ctx context.Context, courseID uuid.UUID, open func(lessonID uuid.UUID) bool) (map[uuid.UUID][]FileView, error) {
	rows, err := s.repo.ListLessonFiles(ctx, courseID)
	if err != nil {
		return nil, err
	}
	out := map[uuid.UUID][]FileView{}
	for _, r := range rows {
		v := FileView{ID: r.ID, Name: r.OriginalName, MimeType: r.MimeType, Size: r.SizeBytes}
		if open(r.LessonID) && s.files != nil {
			f := r.File
			if v.URL, err = s.files.SignedURL(ctx, &f); err != nil {
				return nil, err
			}
		}
		out[r.LessonID] = append(out[r.LessonID], v)
	}
	return out, nil
}
