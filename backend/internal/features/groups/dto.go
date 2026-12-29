package groups

import (
	"time"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

// --- Requests ---

type CreateGroupRequest struct {
	Name        string  `json:"name"        validate:"required,min=2,max=200"`
	Subject     *string `json:"subject"     validate:"omitempty,max=100"`
	Description *string `json:"description"`
	IsPublic    bool    `json:"is_public"`
	OnlineURL   *string `json:"online_url"`
}

type UpdateGroupRequest struct {
	Name        *string `json:"name"        validate:"omitempty,min=2,max=200"`
	Subject     *string `json:"subject"     validate:"omitempty,max=100"`
	Description *string `json:"description"`
	IsPublic    *bool   `json:"is_public"`
	// "" — убрать ссылку.
	OnlineURL *string `json:"online_url"`
	// AbsenceBurns — пропуск списывает занятие абонемента.
	AbsenceBurns *bool `json:"absence_burns"`
}

// SetPackageRequest — абонемент ученика: число оплаченных занятий с сегодня;
// 0 — снять абонемент.
type SetPackageRequest struct {
	Lessons int `json:"lessons" validate:"min=0,max=200"`
}

// SetScheduleRequest — расписание группы целиком.
type SetScheduleRequest struct {
	Slots []domain.ScheduleSlot `json:"slots" validate:"max=14"`
}

type JoinGroupRequest struct {
	InviteCode string `json:"invite_code" validate:"required,min=4,max=10"`
	// Via — откуда код: link (ссылка, код или QR репетитора) — вступает сразу;
	// search или пусто (поиск, старые версии приложения) — заявка репетитору.
	Via string `json:"via" validate:"omitempty,oneof=link search"`
}

// EnrollChildRequest — родитель записывает своего ребёнка в группу.
type EnrollChildRequest struct {
	InviteCode string    `json:"invite_code" validate:"required,min=4,max=10"`
	StudentID  uuid.UUID `json:"student_id"  validate:"required"`
	Via        string    `json:"via"          validate:"omitempty,oneof=link search"`
}

type UpdatePaymentRequest struct {
	Status domain.PaymentStatus `json:"status" validate:"required,oneof=paid pending trial"`
}

// --- Responses ---

type GroupResponse struct {
	ID          uuid.UUID `json:"id"`
	TeacherID   uuid.UUID `json:"teacher_id"`
	Name        string    `json:"name"`
	Subject     *string   `json:"subject"`
	Description *string   `json:"description"`
	InviteCode  string    `json:"invite_code"`
	IsArchived  bool      `json:"is_archived"`
	IsPublic    bool      `json:"is_public"`
	OnlineURL   *string   `json:"online_url"`
	// AbsenceBurns — правило абонемента: пропуск списывает занятие.
	AbsenceBurns bool `json:"absence_burns"`
	MemberCount  int  `json:"member_count,omitempty"`
	// Чат класса (docs/design/CHAT.md): непрочитанные — только в списке своих классов.
	UnreadCount int `json:"unread_count"`
	// Только в списке «Мои группы»: расписание (ближайший урок на карточке)
	// и для репетитора — заявки и сданные работы без оценки.
	Schedule        []domain.ScheduleSlot `json:"schedule,omitempty"`
	PendingRequests int                   `json:"pending_requests,omitempty"`
	ToReview        int                   `json:"to_review,omitempty"`
	ChatTTLSeconds  int                   `json:"chat_ttl_seconds"`
	ChatMode        string                `json:"chat_mode"`
	CreatedAt       time.Time             `json:"created_at"`
}

type MemberResponse struct {
	StudentID     uuid.UUID            `json:"student_id"`
	Name          string               `json:"name"`
	Phone         string               `json:"phone,omitempty"` // только репетитору группы
	AvatarURL     *string              `json:"avatar_url"`
	AvatarPreset  *string              `json:"avatar_preset"`
	JoinedAt      time.Time            `json:"joined_at"`
	PaymentStatus domain.PaymentStatus `json:"payment_status,omitempty"` // только репетитору группы
	ChatMuted     bool                 `json:"chat_muted,omitempty"`     // только репетитору группы
	// Абонемент — только репетитору группы.
	PackageLessons *int16 `json:"package_lessons,omitempty"`
	LessonsLeft    *int   `json:"lessons_left,omitempty"`
}

func groupToResponse(g *domain.Group) GroupResponse {
	return GroupResponse{
		ID:             g.ID,
		TeacherID:      g.TeacherID,
		Name:           g.Name,
		Subject:        g.Subject,
		Description:    g.Description,
		InviteCode:     g.InviteCode,
		IsArchived:     g.IsArchived,
		IsPublic:       g.IsPublic,
		OnlineURL:      g.OnlineURL,
		AbsenceBurns:   g.AbsenceBurns,
		ChatTTLSeconds: g.ChatTTLSeconds,
		ChatMode:       string(g.ChatMode),
		CreatedAt:      g.CreatedAt,
	}
}

func memberToResponse(m *domain.GroupMemberDetail) MemberResponse {
	phone := ""
	if m.Phone != nil {
		phone = *m.Phone
	}
	return MemberResponse{
		StudentID:      m.StudentID,
		Name:           m.Name,
		Phone:          phone,
		AvatarPreset:   m.AvatarPreset,
		JoinedAt:       m.JoinedAt,
		PaymentStatus:  m.PaymentStatus,
		ChatMuted:      m.ChatMuted,
		PackageLessons: m.PackageLessons,
		LessonsLeft:    m.LessonsLeft,
	}
}

// JoinRequestResponse — заявка ученика (ему же в ответ на «вступить»).
type JoinRequestResponse struct {
	ID        uuid.UUID                `json:"id"`
	GroupID   uuid.UUID                `json:"group_id"`
	GroupName string                   `json:"group_name"`
	Status    domain.JoinRequestStatus `json:"status"`
	// У заявки ребёнка (parent_pending): привязан ли родитель, которого
	// уведомили. false — приложение предлагает позвать родителя.
	HasParent bool `json:"has_parent"`
}

// JoinRequestItem — заявка в списке репетитора.
type JoinRequestItem struct {
	ID           uuid.UUID `json:"id"`
	StudentID    uuid.UUID `json:"student_id"`
	StudentName  string    `json:"student_name"`
	AvatarURL    *string   `json:"avatar_url"`
	AvatarPreset *string   `json:"avatar_preset"`
	CreatedAt    time.Time `json:"created_at"`
	// Родитель, разрешивший заявку ребёнка младше 13.
	ParentName *string `json:"approved_by_parent_name"`
}

// ParentConsentItem — заявка ребёнка, ждущая согласия родителя.
type ParentConsentItem struct {
	ID          uuid.UUID `json:"id"`
	StudentID   uuid.UUID `json:"student_id"`
	StudentName string    `json:"student_name"`
	GroupID     uuid.UUID `json:"group_id"`
	GroupName   string    `json:"group_name"`
	Subject     *string   `json:"subject"`
	TeacherName string    `json:"teacher_name"`
	CreatedAt   time.Time `json:"created_at"`
}

// GroupPreviewResponse — карточка группы по ссылке, до вступления.
type GroupPreviewResponse struct {
	ID                  uuid.UUID `json:"id"`
	Name                string    `json:"name"`
	Subject             *string   `json:"subject"`
	Description         *string   `json:"description"`
	TeacherName         string    `json:"teacher_name"`
	TeacherAvatarURL    *string   `json:"teacher_avatar_url"`
	TeacherAvatarPreset *string   `json:"teacher_avatar_preset"`
	MemberCount         int       `json:"member_count"`
}

// GroupSearchItem — открытая группа в поиске: карточка + код, по которому
// ученик отправляет заявку (сама группа всё равно ждёт одобрения репетитора).
type GroupSearchItem struct {
	GroupPreviewResponse
	InviteCode      string  `json:"invite_code"`
	TeacherUsername *string `json:"teacher_username"`
}
