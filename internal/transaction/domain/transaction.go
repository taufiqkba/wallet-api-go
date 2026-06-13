package domain

import (
	"context"
	"time"
)

type TransactionTypes string

const (
	Deposit     TransactionTypes = "deposit"
	Widthdraw   TransactionTypes = "widthdraw"
	TransferIn  TransactionTypes = "transfer_in"
	TransferOut TransactionTypes = "transfer_out"
)

type Transaction struct {
	ID           string           `json:"id" gorm:"type:uuid;primaryKey"`
	ReferenceID  string           `json:"reference_id" gorm:"type:varchar(100);not null;uniqueIndex:idx_wallet_reference,priority:2"`
	WalletID     string           `json:"wallet_id" gorm:"type:uuid;not null;uniqueIndex:idx_wallet_reference,priority:1;index"`
	Type         TransactionTypes `json:"type" gorm:"type:varchar(15);not null"`
	Amount       float64          `json:"amount" gorm:"not null"`
	BalanceAfter float64          `json:"balance_after" gorm:"not null"`
	CreatedAt    time.Time        `json:"created_at"`
}

type TransactionUseCase interface {
	Deposit(ctx context.Context, walletID string, referenceID string, amount float64) (*Transaction, error)
	Widthdraw(ctx context.Context, walletID string, referenceID string, balanceAfter float64) (*Transaction, error)
	History(ctx context.Context, walletID string) ([]*Transaction, error)
	// Transfer(ctx context.Context, fromWalletID string, toWalletID string, referenceID string, amount float64) (*Transaction, error)
}

type TransactionRepository interface {
	Execute(ctx context.Context, walletID string, referenceID string, t TransactionTypes, amount float64) (*Transaction, error)
	History(ctx context.Context, walletID string) ([]*Transaction, error)
}
