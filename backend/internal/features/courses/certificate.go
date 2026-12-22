package courses

import (
	"bytes"
	_ "embed"
	"fmt"

	"github.com/go-pdf/fpdf"
	qrcode "github.com/skip2/go-qrcode"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

// Шрифт бренда Golos Text (OFL, certfont/OFL.txt): кириллица и узбекская
// латиница (o‘, g‘ — через U+2018).
var (
	//go:embed certfont/GolosText-400.ttf
	fontRegular []byte
	//go:embed certfont/GolosText-700.ttf
	fontBold []byte
)

// CertificatePDF — сертификат на одну страницу A4 (альбомная): имя, курс,
// группа, преподаватель, дата, номер и QR на страницу проверки verifyURL.
// Текст на узбекском и русском. Прямо сказано, что это не удостоверение.
func CertificatePDF(c *domain.Certificate, verifyURL string) ([]byte, error) {
	qr, err := qrcode.Encode(verifyURL, qrcode.Medium, 512)
	if err != nil {
		return nil, fmt.Errorf("certificate qr: %w", err)
	}
	pdf := fpdf.New("L", "mm", "A4", "")
	pdf.SetTitle("MaMu Learn — "+c.Number, true)
	pdf.AddUTF8FontFromBytes("golos", "", fontRegular)
	pdf.AddUTF8FontFromBytes("golos", "B", fontBold)
	pdf.SetAutoPageBreak(false, 0)
	pdf.AddPage()
	w, h := pdf.GetPageSize()

	// Рамка в цвете бренда.
	pdf.SetDrawColor(37, 99, 235)
	pdf.SetLineWidth(1.2)
	pdf.Rect(10, 10, w-20, h-20, "D")
	pdf.SetLineWidth(0.3)
	pdf.Rect(13, 13, w-26, h-26, "D")

	center := func(y float64, size float64, style, text string, r, g, b int) {
		pdf.SetFont("golos", style, size)
		pdf.SetTextColor(r, g, b)
		pdf.SetXY(20, y)
		pdf.MultiCell(w-40, size*0.5, text, "", "C", false)
	}
	center(26, 14, "B", "MaMu Learn", 37, 99, 235)
	center(42, 30, "B", "SERTIFIKAT / СЕРТИФИКАТ", 17, 24, 39)
	center(66, 24, "B", c.StudentName, 17, 24, 39)
	center(84, 13, "", fmt.Sprintf("«%s» kursining nazariy qismini muvaffaqiyatli tamomladi", c.CourseTitle), 55, 65, 81)
	center(94, 13, "", fmt.Sprintf("Теоретическая часть курса «%s» успешно пройдена", c.CourseTitle), 55, 65, 81)
	center(110, 11, "", fmt.Sprintf("Guruh / Группа: %s    O‘qituvchi / Преподаватель: %s", c.GroupName, c.TeacherName), 75, 85, 99)
	center(118, 11, "", "Sana / Дата: "+c.IssuedAt.Format("02.01.2006"), 75, 85, 99)

	// Номер и QR — внизу справа; оговорка — внизу слева.
	const qrSize = 38.0
	pdf.RegisterImageOptionsReader("qr", fpdf.ImageOptions{ImageType: "PNG"}, bytes.NewReader(qr))
	pdf.ImageOptions("qr", w-20-qrSize, h-24-qrSize, qrSize, qrSize, false, fpdf.ImageOptions{ImageType: "PNG"}, 0, "")
	pdf.SetFont("golos", "B", 11)
	pdf.SetTextColor(17, 24, 39)
	pdf.SetXY(w-20-qrSize-70, h-24-12)
	pdf.CellFormat(66, 6, "№ "+c.Number, "", 0, "R", false, 0, "")
	pdf.SetFont("golos", "", 8)
	pdf.SetXY(w-20-qrSize-70, h-24-6)
	pdf.CellFormat(66, 5, "Tekshirish / Проверка: QR", "", 0, "R", false, 0, "")

	pdf.SetFont("golos", "", 8)
	pdf.SetTextColor(107, 114, 128)
	pdf.SetXY(20, h-34)
	pdf.MultiCell(140, 4.5, "Sertifikat nazariy kurs tugaganini tasdiqlaydi; texnikani boshqarish guvohnomasi emas.\n"+
		"Сертификат подтверждает прохождение теоретического курса и не является удостоверением на право управления техникой.", "", "L", false)

	var out bytes.Buffer
	if err := pdf.Output(&out); err != nil {
		return nil, fmt.Errorf("certificate pdf: %w", err)
	}
	return out.Bytes(), nil
}
