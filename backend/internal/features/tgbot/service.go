// Package tgbot — бот MaMu Learn в Telegram: человек делится своим номером,
// и бот присылает ему коды входа вместо SMS (бесплатно).
package tgbot

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Messenger — отправка сообщений бота (infrastructure/telegram.Bot).
type Messenger interface {
	SendMessage(ctx context.Context, chatID int64, text string, markup any) error
	AnswerCallbackQuery(ctx context.Context, id, text string) error
	EditMessageText(ctx context.Context, chatID, messageID int64, text string, markup any) error
}

// CallbackResult — что сделала кнопка: пометка в сообщение, короткая
// подсказка на экране и новые кнопки (nil — кнопки убрать).
type CallbackResult struct {
	Note     string
	Toast    string
	Keyboard any
}

// Callbacks — обработчик кнопок под сообщениями владельцам (модуль complaints).
type Callbacks interface {
	HandleCallback(ctx context.Context, data, who string) (CallbackResult, error)
}

// Repository — номера, подтверждённые в боте.
type Repository interface {
	SaveChat(ctx context.Context, phone string, chatID, tgUserID int64) error
	ChatByPhone(ctx context.Context, phone string) (chatID int64, ok bool, err error)
}

// CodeSource — действующий код входа для номера (модуль auth), чтобы
// прислать его сразу, как только человек поделился номером.
type CodeSource interface {
	ActiveCode(ctx context.Context, phone string) (code string, ok bool, err error)
}

type Service struct {
	repo      Repository
	bot       Messenger
	codes     CodeSource
	admins    []int64 // чаты владельцев: жалобы и другие сообщения модерации
	callbacks Callbacks
}

// WithCallbacks включает кнопки модерации.
func (s *Service) WithCallbacks(c Callbacks) *Service {
	s.callbacks = c
	return s
}

// WithAdmins — чаты владельцев в Telegram для сообщений модерации.
func (s *Service) WithAdmins(chatIDs []int64) *Service {
	s.admins = chatIDs
	return s
}

// NotifyAdmins отправляет сообщение с кнопками каждому владельцу. Без
// настроенных чатов — ничего: жалоба всё равно сохранена в БД.
func (s *Service) NotifyAdmins(ctx context.Context, text string, keyboard any) error {
	var firstErr error
	for _, id := range s.admins {
		if err := s.bot.SendMessage(ctx, id, text, keyboard); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func NewService(repo Repository, bot Messenger, codes CodeSource) *Service {
	return &Service{repo: repo, bot: bot, codes: codes}
}

// Update — нужная нам часть обновления Telegram.
type Update struct {
	Message       *Message       `json:"message"`
	CallbackQuery *CallbackQuery `json:"callback_query"`
}

// CallbackQuery — нажатие кнопки под сообщением бота.
type CallbackQuery struct {
	ID   string `json:"id"`
	From struct {
		ID        int64  `json:"id"`
		FirstName string `json:"first_name"`
	} `json:"from"`
	Message *struct {
		MessageID int64  `json:"message_id"`
		Text      string `json:"text"`
		Chat      struct {
			ID int64 `json:"id"`
		} `json:"chat"`
	} `json:"message"`
	Data string `json:"data"`
}

type Message struct {
	Chat struct {
		ID int64 `json:"id"`
	} `json:"chat"`
	From *struct {
		ID int64 `json:"id"`
	} `json:"from"`
	Text    string   `json:"text"`
	Contact *Contact `json:"contact"`
}

type Contact struct {
	PhoneNumber string `json:"phone_number"`
	UserID      int64  `json:"user_id"`
}

// Тексты сразу на узбекском, русском и английском: язык человека бот ещё
// не знает (тексты проверены владельцами, 2026-12-01).
const (
	msgWelcome = "MaMu Learn: kirish kodini olish uchun quyidagi tugma orqali raqamingizni yuboring.\n\n" +
		"MaMu Learn: чтобы получать коды входа, отправьте свой номер кнопкой ниже.\n\n" +
		"MaMu Learn: to get sign-in codes, send your number with the button below."
	msgShareButton = "📱 Raqamni yuborish / Отправить номер / Send number"
	msgNotOwn      = "Faqat o'z raqamingizni tugma orqali yuboring.\n\n" +
		"Отправьте свой номер — кнопкой ниже, а не чужой контакт.\n\n" +
		"Send your own number with the button below, not someone else's contact."
	msgLinked = "Raqam tasdiqlandi. Ilovaga qayting va kodni kiriting.\n\n" +
		"Номер подтверждён. Вернитесь в приложение и введите код.\n\n" +
		"Number confirmed. Go back to the app and enter the code."
)

func shareKeyboard() any {
	return map[string]any{
		"keyboard": [][]map[string]any{{
			{"text": msgShareButton, "request_contact": true},
		}},
		"resize_keyboard":   true,
		"one_time_keyboard": true,
	}
}

func removeKeyboard() any { return map[string]any{"remove_keyboard": true} }

// HandleUpdate: /start и любой текст — просим номер; свой контакт —
// запоминаем номер и сразу шлём ожидающий код, если человек его уже запросил.
func (s *Service) HandleUpdate(ctx context.Context, u Update) error {
	if u.CallbackQuery != nil {
		return s.handleCallback(ctx, u.CallbackQuery)
	}
	m := u.Message
	if m == nil || m.From == nil {
		return nil
	}
	if m.Contact == nil {
		return s.bot.SendMessage(ctx, m.Chat.ID, msgWelcome, shareKeyboard())
	}
	// Контакт можно переслать чужой — Telegram ставит user_id владельца номера.
	if m.Contact.UserID != m.From.ID {
		return s.bot.SendMessage(ctx, m.Chat.ID, msgNotOwn, shareKeyboard())
	}
	phone := NormalizePhone(m.Contact.PhoneNumber)
	if err := s.repo.SaveChat(ctx, phone, m.Chat.ID, m.From.ID); err != nil {
		return fmt.Errorf("tgbot save chat: %w", err)
	}
	if err := s.bot.SendMessage(ctx, m.Chat.ID, msgLinked, removeKeyboard()); err != nil {
		return err
	}
	code, ok, err := s.codes.ActiveCode(ctx, phone)
	if err != nil || !ok {
		return err
	}
	return s.bot.SendMessage(ctx, m.Chat.ID, codeMessage(code), nil)
}

// SendCode присылает код входа в Telegram. false — номер ещё не подтверждён
// в боте: приложение предложит открыть бота, а код придёт после этого.
func (s *Service) SendCode(ctx context.Context, phone, code string) (bool, error) {
	chatID, ok, err := s.repo.ChatByPhone(ctx, NormalizePhone(phone))
	if err != nil || !ok {
		return false, err
	}
	if err := s.bot.SendMessage(ctx, chatID, codeMessage(code), nil); err != nil {
		return false, err
	}
	return true, nil
}

func codeMessage(code string) string {
	return fmt.Sprintf("MaMu Learn: kirish kodi / код входа / sign-in code — %s\n\n"+
		"Kodni hech kimga bermang. / Никому не сообщайте код. / Do not share the code.", code)
}

// NormalizePhone приводит номер к виду +998901234567: Telegram присылает его
// то с плюсом, то без, приложение — с плюсом.
func NormalizePhone(p string) string {
	var b strings.Builder
	for _, r := range p {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return "+" + b.String()
}

// handleCallback: кнопки модерации нажимают только владельцы — их чаты
// с ботом личные, поэтому id отправителя совпадает с id чата.
func (s *Service) handleCallback(ctx context.Context, q *CallbackQuery) error {
	if s.callbacks == nil || !slices.Contains(s.admins, q.From.ID) {
		return s.bot.AnswerCallbackQuery(ctx, q.ID, "Нет доступа")
	}
	res, err := s.callbacks.HandleCallback(ctx, q.Data, q.From.FirstName)
	if err != nil {
		_ = s.bot.AnswerCallbackQuery(ctx, q.ID, "Ошибка, попробуйте ещё раз")
		return err
	}
	if err := s.bot.AnswerCallbackQuery(ctx, q.ID, res.Toast); err != nil {
		return err
	}
	if q.Message == nil {
		return nil
	}
	keyboard := res.Keyboard
	if keyboard == nil {
		keyboard = map[string]any{"inline_keyboard": [][]any{}}
	}
	text := q.Message.Text + "\n\n" + res.Note
	return s.bot.EditMessageText(ctx, q.Message.Chat.ID, q.Message.MessageID, text, keyboard)
}

// SendToPhone — сообщение пользователю, который делился номером с ботом, с
// кнопкой «Открыть MaMu». false — бот этого номера не знает.
func (s *Service) SendToPhone(ctx context.Context, phone, text, buttonURL string) (bool, error) {
	chatID, ok, err := s.repo.ChatByPhone(ctx, NormalizePhone(phone))
	if err != nil || !ok {
		return false, err
	}
	var markup any
	if buttonURL != "" {
		markup = map[string]any{"inline_keyboard": [][]map[string]string{{{"text": "MaMu Learn", "url": buttonURL}}}}
	}
	if err := s.bot.SendMessage(ctx, chatID, text, markup); err != nil {
		return false, err
	}
	return true, nil
}
