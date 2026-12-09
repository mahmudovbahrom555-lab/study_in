package notifications

import "strings"

// Kind — событие, о котором сообщаем. Тексты — на языке получателя; в них
// только то, что нужно, чтобы открыть приложение: название группы и задания,
// имя ученика — только его репетитору или родителю.
type Kind string

const (
	KindJoinRequest       Kind = "join_request"       // репетитору: заявка в группу
	KindHomeworkSubmitted Kind = "homework_submitted" // репетитору: ученик сдал ДЗ
	KindNewAssignment     Kind = "new_assignment"     // ученику: новое задание
	KindHomeworkGraded    Kind = "homework_graded"    // ученику: работа проверена
	KindChildAbsent       Kind = "child_absent"       // родителю: пропуск/опоздание
	KindPackageLow        Kind = "package_low"        // ученику и родителю: абонемент заканчивается
)

type text struct{ title, body string }

var messages = map[Kind]map[string]text{
	KindJoinRequest: {
		"ru": {"Новая заявка в группу", "{student} хочет вступить в группу «{group}». Откройте группу, чтобы принять или отклонить."},
		"uz": {"Guruhga yangi ariza", "{student} «{group}» guruhiga qo‘shilmoqchi. Qabul qilish yoki rad etish uchun guruhni oching."},
		"en": {"New request to join", "{student} wants to join “{group}”. Open the group to accept or decline."},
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
