package repository

import (
	"context"
	"errors"

	"github.com/taufiqkba/wallet-api/internal/wallet/domain"
	"gorm.io/gorm"
)

type postgresWalletRepository struct {
	db *gorm.DB
}

func NewPostgresWalletRepository(db *gorm.DB) *postgresWalletRepository {
	return &postgresWalletRepository{db: db}
}

func (r *postgresWalletRepository) CreateWallet(ctx context.Context, wallet *domain.Wallet) (*domain.Wallet, error) {
	err := r.db.WithContext(ctx).Create(wallet).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("wallet not found")
		}
	}
	return wallet, nil
}

func (r *postgresWalletRepository) GetByUserID(ctx context.Context, userID string) (*domain.Wallet, error) {
	var wallet domain.Wallet
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&wallet).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("wallet not found")
		}
	}

	return &wallet, nil
}
