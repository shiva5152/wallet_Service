package service

import (
	"context"
	"errors"

	"github.com/wallet-service/internal/models"
	"github.com/wallet-service/internal/repository"
)

var (
	ErrInsufficientBalance = errors.New("insufficient balance")
	ErrInvalidAmount      = errors.New("amount must be positive")
)

// WalletService implements wallet business logic with double-entry ledger.
type WalletService struct {
	accountRepo     *repository.AccountRepository
	transactionRepo *repository.TransactionRepository
}

// NewWalletService returns a new WalletService.
func NewWalletService(accountRepo *repository.AccountRepository, transactionRepo *repository.TransactionRepository) *WalletService {
	return &WalletService{
		accountRepo:     accountRepo,
		transactionRepo: transactionRepo,
	}
}

// Topup credits user wallet from system (after real-money purchase). System -> User.
func (s *WalletService) Topup(ctx context.Context, idempotencyKey string, userID, assetTypeID, amount int64) (*models.Transaction, error) {
	if amount <= 0 {
		return nil, ErrInvalidAmount
	}
	systemID, err := s.accountRepo.GetSystemAccountID(assetTypeID)
	if err != nil {
		return nil, err
	}
	userAcc, err := s.accountRepo.GetByUserAndAsset(userID, assetTypeID)
	if err != nil {
		return nil, err
	}
	return s.move(ctx, idempotencyKey, models.TransactionTypeTopup, amount, systemID, userAcc.ID, "")
}

// Bonus credits user wallet from system (e.g. referral). System -> User.
func (s *WalletService) Bonus(ctx context.Context, idempotencyKey string, userID, assetTypeID, amount int64) (*models.Transaction, error) {
	if amount <= 0 {
		return nil, ErrInvalidAmount
	}
	systemID, err := s.accountRepo.GetSystemAccountID(assetTypeID)
	if err != nil {
		return nil, err
	}
	userAcc, err := s.accountRepo.GetByUserAndAsset(userID, assetTypeID)
	if err != nil {
		return nil, err
	}
	return s.move(ctx, idempotencyKey, models.TransactionTypeBonus, amount, systemID, userAcc.ID, "")
}

// Spend debits user wallet to system (user buys service). User -> System.
func (s *WalletService) Spend(ctx context.Context, idempotencyKey string, userID, assetTypeID, amount int64, reference string) (*models.Transaction, error) {
	if amount <= 0 {
		return nil, ErrInvalidAmount
	}
	systemID, err := s.accountRepo.GetSystemAccountID(assetTypeID)
	if err != nil {
		return nil, err
	}
	userAcc, err := s.accountRepo.GetByUserAndAsset(userID, assetTypeID)
	if err != nil {
		return nil, err
	}
	if userAcc.Balance < amount {
		return nil, ErrInsufficientBalance
	}
	return s.move(ctx, idempotencyKey, models.TransactionTypeSpend, amount, userAcc.ID, systemID, reference)
}

// move performs a double-entry transfer: fromAccount (debit) -> toAccount (credit).
// Locks accounts in ascending ID order to avoid deadlocks.
func (s *WalletService) move(ctx context.Context, idempotencyKey string, ttype models.TransactionType,
	amount int64, fromAccountID, toAccountID int64, reference string) (*models.Transaction, error) {
	tx, err := s.transactionRepo.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	existing, err := s.transactionRepo.FindByIdempotencyKey(tx, idempotencyKey)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return existing, nil
	}

	lockIDs := repository.SortAccountIDsForLock([]int64{fromAccountID, toAccountID})
	accounts, err := s.accountRepo.LockAccountsForUpdate(tx, lockIDs)
	if err != nil {
		return nil, err
	}
	var fromAcc, toAcc *models.Account
	for _, a := range accounts {
		if a.ID == fromAccountID {
			fromAcc = a
		}
		if a.ID == toAccountID {
			toAcc = a
		}
	}
	if fromAcc == nil || toAcc == nil {
		return nil, repository.ErrAccountNotFound
	}
	if fromAcc.Balance < amount {
		return nil, ErrInsufficientBalance
	}

	fromBalanceAfter := fromAcc.Balance - amount
	toBalanceAfter := toAcc.Balance + amount

	t, err := s.transactionRepo.CreateTransaction(tx, idempotencyKey, ttype, amount, fromAccountID, toAccountID, reference, fromBalanceAfter, toBalanceAfter)
	if err != nil {
		return nil, err
	}
	if err := s.accountRepo.UpdateBalance(tx, fromAccountID, fromBalanceAfter); err != nil {
		return nil, err
	}
	if err := s.accountRepo.UpdateBalance(tx, toAccountID, toBalanceAfter); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return t, nil
}

// Balance returns current balance for user and asset type.
func (s *WalletService) Balance(ctx context.Context, userID, assetTypeID int64) (*models.BalanceResponse, error) {
	acc, err := s.accountRepo.GetByUserAndAsset(userID, assetTypeID)
	if err != nil {
		return nil, err
	}
	return &models.BalanceResponse{
		UserID:      userID,
		AssetTypeID: assetTypeID,
		Balance:     acc.Balance,
	}, nil
}
