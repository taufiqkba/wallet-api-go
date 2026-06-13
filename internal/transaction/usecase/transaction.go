package transaction

import (
	"context"
	"errors"
	"time"

	"github.com/taufiqkba/wallet-api/internal/transaction/domain"
)

type transactionUseCase struct {
	repoTransaction domain.TransactionRepository
	contextTimeout  time.Duration
}

func (u transactionUseCase) Deposit(ctx context.Context, walletID string, referenceID string, amount float64) (*domain.Transaction, error) {
	ctx, cancel := context.WithTimeout(ctx, u.contextTimeout)
	defer cancel()

	if amount <= 0 {
		return nil, errors.New("amount must be greater than zero")
	}
	if referenceID == "" {
		return nil, errors.New("referenceID must be provided")
	}
	return u.repoTransaction.Execute(ctx, walletID, referenceID, domain.Deposit, amount)
}

func (u transactionUseCase) Widthdraw(ctx context.Context, walletID string, referenceID string, amount float64) (*domain.Transaction, error) {
	ctx, cancel := context.WithTimeout(ctx, u.contextTimeout)
	defer cancel()

	if amount < 0 {
		return nil, errors.New("amount must be greater than zero")
	}
	if referenceID == "" {
		return nil, errors.New("referenceID must be provided")
	}

	return u.repoTransaction.Execute(ctx, walletID, referenceID, domain.Widthdraw, amount)
}

//func (u *transactionUseCase) Transfer(ctx context.Context, fromWalletID, toWalletID, referenceID string, amount float64) (*domain.Transaction, error) {
//	TODO implement me
//	panic("implement me")
//}

func (u transactionUseCase) History(ctx context.Context, walletID string) ([]*domain.Transaction, error) {
	ctx, cancel := context.WithTimeout(ctx, u.contextTimeout)
	defer cancel()

	return u.repoTransaction.History(ctx, walletID)
}

func NewTransactionUseCase(repo domain.TransactionRepository, timeout time.Duration) domain.TransactionUseCase {
	return &transactionUseCase{
		repoTransaction: repo,
		contextTimeout:  timeout,
	}
}
