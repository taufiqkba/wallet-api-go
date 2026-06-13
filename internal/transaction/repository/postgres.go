package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/taufiqkba/wallet-api/internal/transaction/domain"
	domainWallet "github.com/taufiqkba/wallet-api/internal/wallet/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type postgresTransactionRepository struct {
	db *gorm.DB
}

func NewPostgresTransactionRepository(db *gorm.DB) domain.TransactionRepository {
	return &postgresTransactionRepository{db: db}
}

func lockWallet(tx *gorm.DB, walletID string) (*domainWallet.Wallet, error) {
	var wallet domainWallet.Wallet
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ?", walletID).First(&wallet).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("wallet not found")
		}
		return nil, err
	}
	return &wallet, nil
}

func createTransaction(tx *gorm.DB, trx *domain.Transaction) error {
	err := tx.Create(trx).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return errors.New("duplicate key")
	}
	return err
}

func (r *postgresTransactionRepository) Execute(ctx context.Context, walletID string, referenceID string, t domain.TransactionTypes, amount float64) (*domain.Transaction, error) {
	var trx *domain.Transaction

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		wallet, err := lockWallet(tx, walletID)
		if err != nil {
			return err
		}
		switch t {
		case domain.Deposit:
			//	wallet balance += amount
			wallet.Balance += amount
		case domain.Widthdraw:
			if wallet.Balance < amount {
				return errors.New("wallet balance insufficient")
			}
			wallet.Balance -= amount
		}
		if err := tx.Save(wallet).Error; err != nil {
			return err
		}
		trx = &domain.Transaction{
			ID:           uuid.New().String(),
			ReferenceID:  referenceID,
			WalletID:     walletID,
			Type:         t,
			Amount:       amount,
			BalanceAfter: wallet.Balance,
		}

		return createTransaction(tx, trx)
	})

	if err != nil {
		return nil, err
	}

	return trx, nil

}

//func (r *postgresTransactionRepository)Transfer(ctx context.Context, fromWallet string, toWallet string, referenceID string, amount float64 ) (*domain.Transaction, error)  {
//	panic("implement me")
//}

func (r *postgresTransactionRepository) History(ctx context.Context, walletID string) ([]*domain.Transaction, error) {
	list := make([]*domain.Transaction, 0)
	err := r.db.
		WithContext(ctx).
		Where("wallet_id = ?", walletID).
		Order("created_at DESC").
		Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}
