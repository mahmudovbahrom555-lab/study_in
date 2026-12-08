package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

// Вход ребёнка без своего телефона и Telegram (решение владельцев 2026-12-08).
// Оба варианта — «родитель создаёт аккаунт» и «ребёнок входит по номеру
// родителя» — сводятся к одному: родитель, уже вошедший по своему номеру,
// выдаёт одноразовый код, и устройство входит в аккаунт ребёнка по нему.

const (
	childCodeTTL      = 10 * time.Minute
	childCodeLength   = 8
	childCodeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // без 0/O, 1/I
	childLoginLimit   = 10                                 // попыток с одного адреса
	childLoginWindow  = 10 * time.Minute
)

var (
	errNotParent    = domain.NewError("NOT_PARENT", "only a parent account can do this", domain.ErrForbidden)
	errBadChildCode = domain.NewError("CHILD_CODE_INVALID", "the code is wrong or expired", domain.ErrValidation)
	errChildNameBad = domain.NewError("CHILD_NAME_REQUIRED", "child name is required", domain.ErrValidation)
	// Подросток сам привязал родителя кодом — входить в его аккаунт родитель
	// не может; код входа — только для детей младше 13.
	errNotAChild = domain.NewError("NOT_A_CHILD", "sign-in codes are only for children under 13", domain.ErrForbidden)
)

// CreateChildRequest — родитель создаёт аккаунт ребёнку.
type CreateChildRequest struct {
	Name string `json:"name" validate:"required,min=1,max=100"`
}

// ChildLoginCodeResponse — код для устройства ребёнка.
type ChildLoginCodeResponse struct {
	Code      string    `json:"code"`
	ExpiresAt time.Time `json:"expires_at"`
}

// ChildSignInRequest — устройство ребёнка входит по коду от родителя.
type ChildSignInRequest struct {
	Code       string `json:"code"        validate:"required,max=20"`
	DeviceInfo string `json:"device_info" validate:"max=200"`
	IP         string `json:"-"`
}

func (s *Service) requireParent(ctx context.Context, userID uuid.UUID) error {
	u, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("get parent: %w", err)
	}
	if u == nil || u.Role == nil || *u.Role != domain.RoleParent {
		return errNotParent
	}
	return nil
}

// CreateChild — аккаунт ученика младше 13 без телефона, сразу привязанный к
// родителю: в группы он вступает с согласия родителя, как и другие дети.
func (s *Service) CreateChild(ctx context.Context, parentID uuid.UUID, req CreateChildRequest) (*UserResponse, error) {
	if err := s.requireParent(ctx, parentID); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, errChildNameBad
	}
	role := domain.RoleStudent
	parent, err := s.repo.GetUserByID(ctx, parentID)
	if err != nil {
		return nil, fmt.Errorf("get parent: %w", err)
	}
	now := time.Now()
	child := &domain.User{
		ID:        uuid.New(),
		Name:      name,
		Role:      &role,
		Language:  parent.Language,
		IsActive:  true,
		IsChild:   true,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.repo.CreateChild(ctx, child, parentID); err != nil {
		return nil, fmt.Errorf("create child: %w", err)
	}
	resp := s.userResponse(ctx, child)
	return &resp, nil
}

// ChildLoginCode — одноразовый код входа на устройстве ребёнка.
func (s *Service) ChildLoginCode(ctx context.Context, parentID, childID uuid.UUID) (*ChildLoginCodeResponse, error) {
	if err := s.requireParent(ctx, parentID); err != nil {
		return nil, err
	}
	ok, err := s.repo.IsParentOf(ctx, parentID, childID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, domain.ErrForbidden
	}
	child, err := s.repo.GetUserByID(ctx, childID)
	if err != nil {
		return nil, fmt.Errorf("get child: %w", err)
	}
	if child == nil || !child.IsChild {
		return nil, errNotAChild
	}
	code, err := randomChildCode()
	if err != nil {
		return nil, err
	}
	expires := time.Now().Add(childCodeTTL)
	if err := s.repo.CreateChildLoginCode(ctx, hashChildCode(code), childID, parentID, expires); err != nil {
		return nil, err
	}
	return &ChildLoginCodeResponse{Code: code, ExpiresAt: expires}, nil
}

// ChildSignIn — вход по коду от родителя. Ограничен по адресу, чтобы код
// нельзя было подобрать.
func (s *Service) ChildSignIn(ctx context.Context, req *ChildSignInRequest) (*Response, error) {
	if err := s.limiter.Allow(ctx, "child-login:"+req.IP, childLoginLimit, childLoginWindow); err != nil {
		return nil, err
	}
	code := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(req.Code), "-", ""))
	childID, ok, err := s.repo.UseChildLoginCode(ctx, hashChildCode(code))
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errBadChildCode
	}
	child, err := s.repo.GetUserByID(ctx, childID)
	if err != nil {
		return nil, fmt.Errorf("get child: %w", err)
	}
	if child == nil {
		return nil, errBadChildCode
	}
	return s.signIn(ctx, child, req.DeviceInfo, false)
}

func randomChildCode() (string, error) {
	var b strings.Builder
	max := big.NewInt(int64(len(childCodeAlphabet)))
	for i := 0; i < childCodeLength; i++ {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", fmt.Errorf("child code: %w", err)
		}
		b.WriteByte(childCodeAlphabet[n.Int64()])
	}
	return b.String(), nil
}

func hashChildCode(code string) string {
	sum := sha256.Sum256([]byte(code))
	return hex.EncodeToString(sum[:])
}
