package domain

import (
	"context"
	"time"
)

type Wallet struct {
	ID        string    `json:"id" gorm:"id,primaryKey,uuid"`
	UserID    string    `json:"user_id" gorm:"user_id"`
	Balance   float64   `json:"balance" gorm:"not null;default:0"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateWalletUseCase interface {
	CreateWallet(ctx context.Context, UserID string) (*Wallet, error)
	GetWallet(ctx context.Context, walletID string) (*Wallet, error)
}

type WalletRepository interface {
	CreateWallet(ctx context.Context, wallet *Wallet) (*Wallet, error)
	GetByUserID(ctx context.Context, userID string) (*Wallet, error)
}
