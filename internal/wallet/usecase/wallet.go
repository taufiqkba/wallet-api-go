package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/taufiqkba/wallet-api/internal/wallet/domain"
)

type walletUseCase struct {
	walletRepo domain.WalletRepository
	timeout    time.Duration
}

func NewWalletUseCase(walletRepo domain.WalletRepository, timeout time.Duration) *walletUseCase {
	return &walletUseCase{
		walletRepo: walletRepo,
		timeout:    timeout,
	}
}

func (uc *walletUseCase) CreateWallet(ctx context.Context, userID string) (*domain.Wallet, error) {
	ctx, cancel := context.WithTimeout(ctx, uc.timeout)
	defer cancel()

	wallet := &domain.Wallet{
		ID:      uuid.New().String(),
		UserID:  userID,
		Balance: 0,
	}
	return uc.walletRepo.CreateWallet(ctx, wallet)
}

func (uc *walletUseCase) GetWallet(ctx context.Context, walletID string) (*domain.Wallet, error) {
	ctx, cancel := context.WithTimeout(ctx, uc.timeout)
	defer cancel()

	return uc.walletRepo.GetByUserID(ctx, walletID)
}
