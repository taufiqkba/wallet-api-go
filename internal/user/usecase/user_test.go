package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/taufiqkba/wallet-api/internal/user/domain"
	walletDomain "github.com/taufiqkba/wallet-api/internal/wallet/domain"
	"golang.org/x/crypto/bcrypt"
)

type testifyUserRepository struct {
	mock.Mock
}

type testifyWalletUseCase struct {
	mock.Mock
}

func (m *testifyUserRepository) Create(ctx context.Context, user *domain.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *testifyUserRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *testifyUserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	args := m.Called(ctx, email)
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *testifyWalletUseCase) CreateWallet(ctx context.Context, UserID string) error {
	args := m.Called(ctx, UserID)
	return args.Error(0)
}

func (m *testifyWalletUseCase) GetWallet(ctx context.Context, userID string) (*walletDomain.Wallet, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*walletDomain.Wallet), args.Error(1)
}

func TestRegisterUser_Success(t *testing.T) {
	mockRepo := new(testifyUserRepository)
	mockWallet := new(testifyWalletUseCase)

	mockRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
	mockWallet.On("CreateWallet", mock.Anything, mock.Anything).Return(nil)

	u := NewUserUseCase(mockRepo, mockWallet, 2*time.Second)

	user, err := u.Register(context.Background(), "Yudi", "yudiandra@example.com", "pw12345")

	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, "Yudi", user.Name)
	assert.Equal(t, "yudiandra@example.com", user.Email)
	assert.NotEmpty(t, user.ID)

	mockRepo.AssertExpectations(t)
}

func TestRegisterUser_FailedEmptyEmail(t *testing.T) {
	mockRepo := new(testifyUserRepository)
	mockWallet := new(testifyWalletUseCase)

	u := NewUserUseCase(mockRepo, mockWallet, 2*time.Second)

	user, err := u.Register(context.Background(), "Yudi", "", "pw12345")

	assert.Error(t, err)
	assert.Nil(t, user)
	assert.Equal(t, "email and password can't be empty", err.Error())

	mockRepo.AssertExpectations(t)
}

func TestLoginUser_Success(t *testing.T) {

	mockRepo := new(testifyUserRepository)
	rawPassword := "mysecret123"

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(rawPassword), bcrypt.DefaultCost)

	mockUserInDB := &domain.User{
		ID:        "user-uuid-123",
		Email:     "alex@crypto.com",
		Password:  string(hashedPassword),
		CreatedAt: time.Now(),
	}

	mockRepo.On("GetByEmail", mock.Anything, "alex@crypto.com").Return(mockUserInDB, nil)

	mockWallet := new(testifyWalletUseCase)
	u := NewUserUseCase(mockRepo, mockWallet, 2*time.Second)

	token, err := u.Login(context.Background(), "alex@crypto.com", rawPassword)

	assert.NoError(t, err)
	assert.NotEmpty(t, token)

	mockRepo.AssertExpectations(t)
}

func TestLogin_FailedInvalidPassword(t *testing.T) {
	mockRepo := new(testifyUserRepository)
	correctPassword := "correct-password"
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(correctPassword), bcrypt.DefaultCost)

	mockUserInDB := &domain.User{
		ID:       "user-uuid-123",
		Email:    "alex@crypto.com",
		Password: string(hashedPassword),
	}

	mockRepo.On("GetByEmail", mock.Anything, "alex@crypto.com").Return(mockUserInDB, nil)

	mockWallet := new(testifyWalletUseCase)
	u := NewUserUseCase(mockRepo, mockWallet, 2*time.Second)

	token, err := u.Login(context.Background(), "alex@crypto.com", "wrong-password")

	assert.Error(t, err)
	assert.Empty(t, token)
	assert.Equal(t, "invalid email or password", err.Error())

	mockRepo.AssertExpectations(t)
}
