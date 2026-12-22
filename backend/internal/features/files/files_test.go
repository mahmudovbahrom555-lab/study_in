package files

import (
	"archive/zip"
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

// --- образцы файлов ---

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.White)
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}

func zipWith(t *testing.T, name string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	f, err := zw.Create(name)
	require.NoError(t, err)
	_, _ = f.Write([]byte("<xml/>"))
	require.NoError(t, zw.Close())
	return buf.Bytes()
}

var (
	jpegHead = append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, make([]byte, 16)...)
	pdfHead  = []byte("%PDF-1.7\n%\xE2\xE3\xCF\xD3\n")
	oleHead  = append([]byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}, make([]byte, 16)...)
	exeHead  = append([]byte("MZ\x90\x00"), make([]byte, 16)...)
)

// --- распознавание типа ---

func TestDetect_Allowed(t *testing.T) {
	cases := []struct {
		name, file string
		data       []byte
		mime       string
	}{
		{"jpeg", "photo.jpg", jpegHead, MimeJPEG},
		{"jpeg без расширения", "IMG_0001", jpegHead, MimeJPEG},
		{"png", "scan.png", pngBytes(t, 4, 3), MimePNG},
		{"pdf", "work.pdf", pdfHead, MimePDF},
		{"docx", "essay.docx", zipWith(t, "word/document.xml"), MimeDOCX},
		{"doc", "old.doc", oleHead, MimeDOC},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d, ok := detect(c.file, c.data)
			require.True(t, ok)
			assert.Equal(t, c.mime, d.mime)
		})
	}
}

func TestDetect_Rejected(t *testing.T) {
	cases := []struct {
		name, file string
		data       []byte
	}{
		{"exe, переименованный в jpg", "photo.jpg", exeHead},
		{"обычный zip под видом docx", "essay.docx", zipWith(t, "readme.txt")},
		{"старый Excel (.xls) — тоже OLE2", "table.xls", oleHead},
		{"текст", "notes.txt", []byte("hello")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, ok := detect(c.file, c.data)
			assert.False(t, ok)
		})
	}
}

func TestDetect_ImageSize(t *testing.T) {
	d, ok := detect("a.png", pngBytes(t, 40, 30))
	require.True(t, ok)
	require.NotNil(t, d.width)
	assert.Equal(t, 40, *d.width)
	assert.Equal(t, 30, *d.height)
}

// --- сервис ---

type memRepo struct{ files map[uuid.UUID]*domain.File }

func (r *memRepo) Create(_ context.Context, f *domain.File) error {
	cp := *f
	r.files[f.ID] = &cp
	return nil
}
func (r *memRepo) Delete(_ context.Context, id uuid.UUID) error { delete(r.files, id); return nil }
func (r *memRepo) ListStalePending(_ context.Context, before time.Time, limit int) ([]*domain.File, error) {
	var out []*domain.File
	for _, f := range r.files {
		if f.Status == domain.FileStatusPending && f.CreatedAt.Before(before) && len(out) < limit {
			cp := *f
			out = append(out, &cp)
		}
	}
	return out, nil
}

type memStore struct{ objects map[string][]byte }

func (s *memStore) PutObject(_ context.Context, key string, r io.Reader, _ int64, _ string) error {
	b, _ := io.ReadAll(r)
	s.objects[key] = b
	return nil
}
func (s *memStore) RemoveObject(_ context.Context, key string) error {
	delete(s.objects, key)
	return nil
}

type noopSigner struct{}

func (noopSigner) PresignedGetURL(_ context.Context, key, _ string) (string, error) { return key, nil }

func newSvc() (*Service, *memRepo, *memStore) {
	repo := &memRepo{files: map[uuid.UUID]*domain.File{}}
	store := &memStore{objects: map[string][]byte{}}
	return NewService(repo, store, noopSigner{}), repo, store
}

func TestUpload_StoresPendingWithMetadata(t *testing.T) {
	svc, repo, store := newSvc()
	owner := uuid.New()
	data := pngBytes(t, 8, 6)

	f, err := svc.Upload(context.Background(), owner, domain.FilePurposeSubmission, `C:\Users\kid\Desktop\tetrad.png`, bytes.NewReader(data))
	require.NoError(t, err)

	assert.Equal(t, domain.FileStatusPending, f.Status)
	assert.Equal(t, MimePNG, f.MimeType)
	assert.Equal(t, "tetrad.png", f.OriginalName, "путь клиента отрезан")
	assert.Equal(t, int64(len(data)), f.SizeBytes)
	require.NotNil(t, f.SHA256)
	assert.Len(t, *f.SHA256, 64)
	assert.True(t, strings.HasPrefix(f.ObjectKey, "files/"+owner.String()+"/"))
	assert.True(t, strings.HasSuffix(f.ObjectKey, ".png"), "расширение — по содержимому")
	assert.Contains(t, repo.files, f.ID)
	assert.Equal(t, data, store.objects[f.ObjectKey])
}

func TestUpload_TooLarge(t *testing.T) {
	svc, _, store := newSvc()
	big := append(append([]byte{}, jpegHead...), make([]byte, MaxFileSize)...)
	_, err := svc.Upload(context.Background(), uuid.New(), domain.FilePurposeSubmission, "big.jpg", bytes.NewReader(big))
	assert.ErrorIs(t, err, domain.ErrValidation)
	assert.Empty(t, store.objects, "в хранилище ничего не попало")
}

func TestUpload_TypeNotAllowed(t *testing.T) {
	svc, _, store := newSvc()
	_, err := svc.Upload(context.Background(), uuid.New(), domain.FilePurposeSubmission, "photo.jpg", bytes.NewReader(exeHead))
	assert.ErrorIs(t, err, domain.ErrValidation)
	assert.Empty(t, store.objects)
}

func TestCleanupPending_RemovesOnlyStaleUnattached(t *testing.T) {
	svc, repo, store := newSvc()
	now := time.Now()
	mk := func(status domain.FileStatus, age time.Duration) uuid.UUID {
		id := uuid.New()
		key := "files/x/" + id.String()
		repo.files[id] = &domain.File{ID: id, ObjectKey: key, Status: status, CreatedAt: now.Add(-age)}
		store.objects[key] = []byte("x")
		return id
	}
	stale := mk(domain.FileStatusPending, 25*time.Hour)
	fresh := mk(domain.FileStatusPending, time.Hour)
	attached := mk(domain.FileStatusAttached, 48*time.Hour)

	n, err := svc.CleanupPending(context.Background(), now)
	require.NoError(t, err)

	assert.Equal(t, 1, n)
	assert.NotContains(t, repo.files, stale)
	assert.Contains(t, repo.files, fresh)
	assert.Contains(t, repo.files, attached)
	assert.Len(t, store.objects, 2)
}

func TestDetect_Audio(t *testing.T) {
	m4a := append([]byte{0, 0, 0, 0x20}, []byte("ftypM4A \x00\x00\x00\x00")...)
	wav := append([]byte("RIFF\x24\x00\x00\x00WAVE"), make([]byte, 8)...)
	cases := []struct {
		name string
		data []byte
		mime string
	}{
		{"id3.mp3", append([]byte("ID3\x04\x00"), make([]byte, 20)...), MimeMP3},
		{"frame.mp3", []byte{0xFF, 0xFB, 0x90, 0x44, 0, 0}, MimeMP3},
		{"voice.m4a", m4a, MimeM4A},
		{"a.ogg", []byte("OggS\x00\x02"), MimeOGG},
		{"a.wav", wav, MimeWAV},
	}
	for _, c := range cases {
		d, ok := detect(c.name, c.data)
		if !ok || d.mime != c.mime {
			t.Errorf("%s: %v %q, want %q", c.name, ok, d.mime, c.mime)
		}
	}
}

// Запись к тесту — только звук; сдача ДЗ — без звука.
func TestUpload_PurposeDecidesTypes(t *testing.T) {
	svc, _, _ := newSvc()
	ctx := context.Background()
	mp3 := append([]byte("ID3\x04\x00"), make([]byte, 64)...)
	pdf := []byte("%PDF-1.7 hello")

	if _, err := svc.Upload(ctx, uuid.New(), domain.FilePurposeQuizAudio, "l.mp3", bytes.NewReader(mp3)); err != nil {
		t.Errorf("audio for quiz: %v", err)
	}
	if _, err := svc.Upload(ctx, uuid.New(), domain.FilePurposeQuizAudio, "x.pdf", bytes.NewReader(pdf)); err == nil {
		t.Error("pdf accepted as quiz audio")
	}
	if _, err := svc.Upload(ctx, uuid.New(), domain.FilePurposeSubmission, "l.mp3", bytes.NewReader(mp3)); err == nil {
		t.Error("audio accepted as homework")
	}
}

// Материалы к уроку курса: презентации — да, и до 20 МБ; ученику в сдачу ДЗ
// PowerPoint нельзя, лимит прежний 10 МБ.
func TestUpload_LessonMaterial(t *testing.T) {
	svc, _, _ := newSvc()
	ctx := context.Background()
	pptx := zipWith(t, "ppt/presentation.xml")

	f, err := svc.Upload(ctx, uuid.New(), domain.FilePurposeLessonMaterial, "kabina.pptx", bytes.NewReader(pptx))
	require.NoError(t, err)
	assert.Equal(t, MimePPTX, f.MimeType)
	assert.True(t, strings.HasSuffix(f.ObjectKey, ".pptx"))

	_, err = svc.Upload(ctx, uuid.New(), domain.FilePurposeSubmission, "kabina.pptx", bytes.NewReader(pptx))
	assert.ErrorIs(t, err, domain.ErrValidation, "a presentation is not a homework answer")

	big := append([]byte("%PDF-"), bytes.Repeat([]byte{0}, 15<<20)...)
	_, err = svc.Upload(ctx, uuid.New(), domain.FilePurposeLessonMaterial, "qollanma.pdf", bytes.NewReader(big))
	require.NoError(t, err, "15 MB is fine for lesson materials")
	_, err = svc.Upload(ctx, uuid.New(), domain.FilePurposeSubmission, "big.pdf", bytes.NewReader(big))
	assert.ErrorIs(t, err, domain.ErrValidation, "still 10 MB for homework")

	_, err = svc.Upload(ctx, uuid.New(), domain.FilePurposeLessonMaterial, "song.mp3", strings.NewReader("ID3xxxxxxxx"))
	assert.ErrorIs(t, err, domain.ErrValidation, "no audio in lesson materials")
}
