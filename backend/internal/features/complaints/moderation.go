package complaints

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/tgbot"
)

// Кнопка под жалобой: "c:<действие>:<тип>:<id>" — до 64 байт, как требует Telegram.
type action struct {
	label string // текст кнопки
	done  string // пометка в сообщении после нажатия
	undo  string // действие кнопки «Вернуть»; "" — вернуть нечего
}

var actions = map[string]action{
	"hide":      {"🙈 Скрыть пост", "Пост скрыт", "restore"},
	"restore":   {"↩️ Вернуть пост", "Пост возвращён", ""},
	"unlist":    {"🔍 Убрать из поиска", "Группа убрана из поиска", "list"},
	"list":      {"↩️ Вернуть в поиск", "Группа снова в поиске", ""},
	"archive":   {"📦 В архив", "Группа в архиве", "unarchive"},
	"unarchive": {"↩️ Из архива", "Группа вернулась из архива", ""},
	"block":     {"⛔ Заблокировать", "Аккаунт заблокирован", "unblock"},
	"unblock":   {"↩️ Разблокировать", "Аккаунт разблокирован", ""},
	// Автор поста или репетитор группы — блокируется прямо из жалобы на неё.
	"blockowner":   {"⛔ Заблокировать автора", "Автор заблокирован", "unblockowner"},
	"unblockowner": {"↩️ Разблокировать автора", "Автор разблокирован", ""},
	"dismiss":      {"✅ Отклонить жалобу", "Жалоба отклонена", ""},
}

func button(name, targetType string, id uuid.UUID) map[string]string {
	return map[string]string{
		"text":          actions[name].label,
		"callback_data": fmt.Sprintf("c:%s:%s:%s", name, targetType, id),
	}
}

// actionsKeyboard — кнопки под новой жалобой.
func actionsKeyboard(targetType string, id uuid.UUID, groupPublic bool) any {
	var rows [][]map[string]string
	switch targetType {
	case "post":
		rows = append(rows, []map[string]string{button("hide", targetType, id)})
		rows = append(rows, []map[string]string{button("blockowner", targetType, id)})
	case "group":
		if groupPublic {
			rows = append(rows, []map[string]string{button("unlist", targetType, id)})
		}
		rows = append(rows, []map[string]string{button("archive", targetType, id)})
		rows = append(rows, []map[string]string{button("blockowner", targetType, id)})
	case "user":
		rows = append(rows, []map[string]string{button("block", targetType, id)})
	}
	rows = append(rows, []map[string]string{button("dismiss", targetType, id)})
	return map[string]any{"inline_keyboard": rows}
}

// undoKeyboard — одна кнопка «Вернуть» после действия (или автоскрытия).
func undoKeyboard(targetType string, id uuid.UUID, done string) any {
	undo := actions[done].undo
	if undo == "" {
		return nil
	}
	return map[string]any{"inline_keyboard": [][]map[string]string{{button(undo, targetType, id)}}}
}

// HandleCallback выполняет нажатую владельцем кнопку и закрывает жалобы на
// эту цель. Повторное нажатие безопасно: действия идемпотентны.
func (s *Service) HandleCallback(ctx context.Context, data, who string) (tgbot.CallbackResult, error) {
	parts := strings.Split(data, ":")
	if len(parts) != 4 || parts[0] != "c" {
		return tgbot.CallbackResult{Toast: "Неизвестная кнопка"}, nil
	}
	name, targetType := parts[1], parts[2]
	id, err := uuid.Parse(parts[3])
	a, known := actions[name]
	if err != nil || !known {
		return tgbot.CallbackResult{Toast: "Неизвестная кнопка"}, nil
	}
	if err := s.apply(ctx, name, targetType, id); err != nil {
		return tgbot.CallbackResult{}, err
	}
	if err := s.repo.ResolveTarget(ctx, targetType, id); err != nil {
		return tgbot.CallbackResult{}, fmt.Errorf("complaints resolve: %w", err)
	}
	return tgbot.CallbackResult{
		Note:     fmt.Sprintf("✔️ %s — %s, %s", a.done, who, time.Now().Format("02.01 15:04")),
		Toast:    a.done,
		Keyboard: undoKeyboard(targetType, id, name),
	}, nil
}

func (s *Service) apply(ctx context.Context, name, targetType string, id uuid.UUID) error {
	switch name {
	case "blockowner", "unblockowner":
		owner, ok, err := s.repo.OwnerOf(ctx, targetType, id)
		if err != nil || !ok {
			return err
		}
		return s.repo.SetUserActive(ctx, owner, name == "unblockowner")
	case "hide", "restore":
		return s.repo.SetPostHidden(ctx, id, name == "hide")
	case "unlist", "list":
		return s.repo.SetGroupPublic(ctx, id, name == "list")
	case "archive", "unarchive":
		return s.repo.SetGroupArchived(ctx, id, name == "archive")
	case "block", "unblock":
		return s.repo.SetUserActive(ctx, id, name == "unblock")
	}
	return nil // dismiss — только закрыть жалобы
}
