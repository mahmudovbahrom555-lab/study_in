package notifications

import "strings"

// Kind — событие, о котором сообщаем. Тексты — на языке получателя; в них
// только то, что нужно, чтобы открыть приложение: название группы и задания,
// имя ученика — только его репетитору или родителю.
type Kind string

const (
	KindJoinRequest       Kind = "join_request"       // репетитору: заявка в группу
	KindStudentJoined     Kind = "student_joined"     // репетитору: ученик вступил по его ссылке
	KindHomeworkSubmitted Kind = "homework_submitted" // репетитору: ученик сдал ДЗ
	KindNewAssignment     Kind = "new_assignment"     // ученику: новое задание
	KindHomeworkGraded    Kind = "homework_graded"    // ученику: работа проверена
	KindChildAbsent       Kind = "child_absent"       // родителю: пропуск/опоздание
	KindPackageLow        Kind = "package_low"        // ученику и родителю: абонемент заканчивается
	KindLessonSoon        Kind = "lesson_soon"        // ученику: урок через час
	KindLessonStarted     Kind = "lesson_started"     // ученику: онлайн-урок начался, ссылка
	KindStudentLate       Kind = "student_late"       // репетитору: ученик опаздывает
	KindStudentAbsent     Kind = "student_absent"     // репетитору: ученик не придёт
	KindWeeklyDigest      Kind = "weekly_digest"      // родителю: итог недели ребёнка
)

type text struct{ title, body string }

var messages = map[Kind]map[string]text{
	KindJoinRequest: {
		"ru": {"Новая заявка в группу", "{student} хочет вступить в группу «{group}». Откройте группу, чтобы принять или отклонить."},
		"uz": {"Guruhga yangi ariza", "{student} «{group}» guruhiga qo‘shilmoqchi. Qabul qilish yoki rad etish uchun guruhni oching."},
		"en": {"New request to join", "{student} wants to join “{group}”. Open the group to accept or decline."},
	},
	KindStudentJoined: {
		"ru": {"Новый ученик в группе", "{student} вступил(а) в группу «{group}» по вашей ссылке — пробный период. Изменить статус или удалить ученика можно в группе."},
		"uz": {"Guruhda yangi o‘quvchi", "{student} sizning havolangiz orqali «{group}» guruhiga qo‘shildi — sinov davri. Holatni o‘zgartirish yoki o‘quvchini o‘chirish guruh ichida."},
		"en": {"New student in your group", "{student} joined “{group}” with your link — trial period. Change the status or remove the student in the group."},
	},
	KindHomeworkSubmitted: {
		"ru": {"Сдано домашнее задание", "{student} сдал(а) «{title}» в группе «{group}»."},
		"uz": {"Uy vazifasi topshirildi", "{student} «{group}» guruhida «{title}» vazifasini topshirdi."},
		"en": {"Homework handed in", "{student} handed in “{title}” in “{group}”."},
	},
	KindNewAssignment: {
		"ru": {"Новое задание", "В группе «{group}»: «{title}»."},
		"uz": {"Yangi vazifa", "«{group}» guruhida: «{title}»."},
		"en": {"New assignment", "In “{group}”: “{title}”."},
	},
	KindHomeworkGraded: {
		"ru": {"Работа проверена", "«{title}» — {score}. Комментарий репетитора — в MaMu."},
		"uz": {"Ish tekshirildi", "«{title}» — {score}. Repetitor izohi — MaMu ilovasida."},
		"en": {"Your work was graded", "“{title}” — {score}. The tutor’s comment is in MaMu."},
	},
	KindLessonSoon: {
		"ru": {"Урок через час", "«{group}» в {time}. Если опаздываете или не сможете прийти — сообщите репетитору в MaMu."},
		"uz": {"Dars bir soatdan keyin", "«{group}» soat {time}da. Kechiksangiz yoki kela olmasangiz — MaMu orqali repetitorga xabar bering."},
		"en": {"Lesson in an hour", "“{group}” at {time}. Running late or can’t come? Let the tutor know in MaMu."},
	},
	// Ссылка — в тексте: в Telegram её нажимают сразу, без захода в MaMu.
	KindLessonStarted: {
		"ru": {"Урок начался", "«{group}» — войти на онлайн-урок: {url}"},
		"uz": {"Dars boshlandi", "«{group}» — onlayn darsga kirish: {url}"},
		"en": {"The lesson has started", "“{group}” — join the online lesson: {url}"},
	},
	KindStudentLate: {
		"ru": {"{student} опаздывает", "Группа «{group}», {date}."},
		"uz": {"{student} kechikmoqda", "«{group}» guruhi, {date}."},
		"en": {"{student} is running late", "“{group}”, {date}."},
	},
	KindStudentAbsent: {
		"ru": {"{student} не придёт", "Группа «{group}», {date}."},
		"uz": {"{student} kelmaydi", "«{group}» guruhi, {date}."},
		"en": {"{student} won’t come", "“{group}”, {date}."},
	},
	KindWeeklyDigest: {
		"ru": {"Итоги недели: {student}", "{week}: оценок — {grades}, средняя — {avg}; пропусков — {absences}, опозданий — {late}; не сдано вовремя — {overdue}. Абонемент: {package}."},
		"uz": {"Hafta yakunlari: {student}", "{week}: baholar — {grades}, o‘rtacha — {avg}; qoldirilgan darslar — {absences}, kechikishlar — {late}; o‘z vaqtida topshirilmagan — {overdue}. Abonement: {package}."},
		"en": {"Week summary: {student}", "{week}: grades — {grades}, average — {avg}; absences — {absences}, late — {late}; missed deadlines — {overdue}. Package: {package}."},
	},
	KindPackageLow: {
		"ru": {"Абонемент заканчивается", "{student}, группа «{group}»: осталось занятий — {left}. Пора продлить оплату."},
		"uz": {"Abonement tugayapti", "{student}, «{group}» guruhi: qolgan darslar — {left}. To‘lovni uzaytirish vaqti keldi."},
		"en": {"Lesson package is running out", "{student}, “{group}”: lessons left — {left}. Time to renew the payment."},
	},
	KindChildAbsent: {
		"ru": {"{student}: {status}", "{date}, группа «{group}»."},
		"uz": {"{student}: {status}", "{date}, «{group}» guruhi."},
		"en": {"{student}: {status}", "{date}, “{group}”."},
	},
}

// statusWords — «отсутствовал(а)» / «опоздал(а)» для KindChildAbsent.
var statusWords = map[string]map[string]string{
	"absent": {"ru": "пропуск занятия", "uz": "darsga kelmadi", "en": "missed the lesson"},
	"late":   {"ru": "опоздание", "uz": "kechikdi", "en": "was late"},
}

// StatusWord переводит статус посещаемости для текста уведомления.
func StatusWord(status, lang string) string {
	if m, ok := statusWords[status]; ok {
		if w, ok := m[lang]; ok {
			return w
		}
		return m["ru"]
	}
	return status
}

// render подставляет параметры {name}; неизвестный язык — русский.
// pushGeneric — текст push, где подробностей быть не должно.
var pushGeneric = map[string]text{
	"ru": {"MaMu Learn", "Новое уведомление — откройте MaMu."},
	"uz": {"MaMu Learn", "Yangi bildirishnoma — MaMuʼni oching."},
	"en": {"MaMu Learn", "New notification — open MaMu."},
}

// pushText — что видно в push: только вид события («Работа проверена»,
// «Новая заявка в группу»), без оценок, имён и названий. Push проходит через
// Google и виден на заблокированном экране; подробности — в приложении и
// Telegram. Заголовок с именем ученика заменяется общим.
func pushText(kind Kind, lang string) (string, string) {
	g, ok := pushGeneric[lang]
	if !ok {
		g = pushGeneric["ru"]
	}
	t, ok := messages[kind][lang]
	if !ok {
		t, ok = messages[kind]["ru"]
	}
	if !ok || strings.Contains(t.title, "{") {
		return g.title, g.body
	}
	return t.title, g.body
}

func render(kind Kind, lang string, p map[string]string) (string, string, bool) {
	byLang, ok := messages[kind]
	if !ok {
		return "", "", false
	}
	t, ok := byLang[lang]
	if !ok {
		t = byLang["ru"]
	}
	title, body := t.title, t.body
	for k, v := range p {
		title = strings.ReplaceAll(title, "{"+k+"}", v)
		body = strings.ReplaceAll(body, "{"+k+"}", v)
	}
	return title, body, true
}
