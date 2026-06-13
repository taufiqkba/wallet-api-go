package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/taufiqkba/wallet-api/internal/transaction/domain"
	"github.com/taufiqkba/wallet-api/internal/wallet/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type postgresTransactionRepository struct {
	db *gorm.DB
}

func NewPostgresTransactionRepository(db *gorm.DB) domain.TransactionRepository {
	return &postgresTransactionRepository{db: db}
}

func lockWallet(tx *gorm.DB, walletID string) (*domain.Wallet, error) {
	var wallet domain.walletDomain
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ?", walletID).First(&wallet).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrWalletNotFound
		}
		return nil, err
	}
	return &wallet, nil
}

func createTransaction(tx *gorm.DB, trx *domain.Transaction) error {
	err := tx.Create(trx).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return domain.ErrDuplicateReference
	}
	return err
}

func (r *postgresTransactionRepository) Execute(ctx context.Context, walletID string, referenceID string, t domain.TransactionTypes, amount float64) (*domain.Transaction, error) {

	switch t {
	case domain.Deposit:
		// WalletBalance += amount
	case domain.Widthdraw:
		// WalletBalance -= amount
	case domain.TransferIn:
		// Handle transfer in logic
	case domain.TransferOut:
		// Handle transfer out logic
	default:
		return nil, errors.New("invalid transaction type")
	}

	transaction := &domain.Transaction{
		ID:           uuid.New().String(),
		ReferenceID:  referenceID,
		WalletID:     walletID,
		Type:         t,
		Amount:       amount,
		BalanceAfter: 0,
		CreatedAt:    time.Time{},
	}

}

func (r *postgresTransactionRepository) History(ctx context.Context, walletID string) ([]*domain.Transaction, error) {

}
