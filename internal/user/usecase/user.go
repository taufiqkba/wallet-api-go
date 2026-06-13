package usecase

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/taufiqkba/wallet-api/internal/auth"
	"github.com/taufiqkba/wallet-api/internal/user/domain"
	walletDomain "github.com/taufiqkba/wallet-api/internal/wallet/domain"
	"golang.org/x/crypto/bcrypt"
)

type UserUseCase interface {
	Register(ctx context.Context, name, email, password string) (*domain.User, error)
	Login(ctx context.Context, email, password string) (string, error)
}

type userUseCase struct {
	userRepo       domain.UserRepository
	walletUseCase  walletDomain.CreateWalletUseCase
	contextTimeout time.Duration
}

func NewUserUseCase(ur domain.UserRepository, wu walletDomain.CreateWalletUseCase, timeout time.Duration) UserUseCase {
	return &userUseCase{
		userRepo:       ur,
		walletUseCase:  wu,
		contextTimeout: timeout,
	}
}

func (u *userUseCase) Register(ctx context.Context, name, email, password string) (*domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, u.contextTimeout)
	defer cancel()

	// validate
	if email == "" || password == "" {
		return nil, domain.ErrInvalidInput
	}

	// hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		// log error
		slog.ErrorContext(ctx, "failed to generate password hash", "error", err.Error(), "email", email)
		return nil, errors.New("failed to hashed password")
	}

	// entity domain user
	user := &domain.User{
		ID:        uuid.New().String(),
		Name:      name,
		Email:     email,
		Password:  string(hashedPassword),
		CreatedAt: time.Now().UTC(),
	}

	err = u.userRepo.Create(ctx, user)
	if err != nil {
		slog.ErrorContext(ctx, "failed save user to repository", "error", err.Error(), "email", email)
		return nil, err
	}

	_, err = u.walletUseCase.CreateWallet(ctx, user.ID)
	if err != nil {
		slog.ErrorContext(ctx, "user registered but failed to create wallet", "error", err.Error(), "user_id", user)
		return nil, errors.New("user registered but failed to create wallet")
	}

	slog.InfoContext(ctx, "user registered successfully", "user_id", user.ID)
	return user, nil
}

func (u *userUseCase) Login(ctx context.Context, email, password string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, u.contextTimeout)
	defer cancel()

	// get data by email
	user, err := u.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return "", domain.ErrInvalidCredentials
	}

	// verify password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", domain.ErrInvalidCredentials
	}

	// generate JWT access token
	tokenString, err := auth.GenerateToken(user.ID, user.Email)
	if err != nil {
		slog.ErrorContext(ctx, "failed to generate access token", "error", err.Error(), "user_id", user.ID)
		return "", errors.New("failed to generate access token")
	}

	return tokenString, nil
}
