package usecase

import (
	"context"
	"strings"
	"time"

	"edubase-ai/internal/domain"
	"edubase-ai/internal/repository"
)

type AdminUsersUsecase struct {
	users  repository.UserRepository
	hasher PasswordHasher
}

type CreateUserInput struct {
	Email    string      `json:"email"`
	Password string      `json:"password"`
	FullName string      `json:"fullName"`
	Role     domain.Role `json:"role"`
}

func NewAdminUsersUsecase(users repository.UserRepository, hasher PasswordHasher) *AdminUsersUsecase {
	return &AdminUsersUsecase{users: users, hasher: hasher}
}

func (uc *AdminUsersUsecase) List(ctx context.Context) ([]AuthUserDTO, error) {
	users, err := uc.users.List(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]AuthUserDTO, 0, len(users))
	for _, user := range users {
		userCopy := user
		result = append(result, authUserDTO(&userCopy))
	}
	return result, nil
}

func (uc *AdminUsersUsecase) Create(ctx context.Context, input CreateUserInput) (*AuthUserDTO, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))
	password := strings.TrimSpace(input.Password)
	fullName := strings.TrimSpace(input.FullName)
	role := input.Role
	if role == "" {
		role = domain.RoleUser
	}
	if email == "" || len(password) < 8 || fullName == "" || !role.IsValid() {
		return nil, domain.ErrInvalidInput
	}

	hash, err := uc.hasher.Hash(password)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	user := &domain.User{
		Email:        email,
		PasswordHash: hash,
		FullName:     fullName,
		Role:         role,
		Status:       domain.UserStatusActive,
		CreatedAt:    now,
		UpdatedAt:    now,
		LastSeenAt:   now,
	}
	if err := uc.users.Create(ctx, user); err != nil {
		return nil, err
	}
	dto := authUserDTO(user)
	return &dto, nil
}
