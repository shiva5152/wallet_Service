package repository

import (
	"database/sql"
	"errors"

	"github.com/wallet-service/internal/models"
)

var ErrIdempotencyConflict = errors.New("idempotency key already used with different request")

// TransactionRepository handles transaction and ledger persistence.
type TransactionRepository struct {
	db *sql.DB
}

// NewTransactionRepository returns a new TransactionRepository.
func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

// FindByIdempotencyKey returns existing transaction if any.
func (r *TransactionRepository) FindByIdempotencyKey(tx *sql.Tx, key string) (*models.Transaction, error) {
	var t models.Transaction
	err := tx.QueryRow(`
		SELECT id, idempotency_key, type, amount, from_account_id, to_account_id, reference, created_at
		FROM transactions WHERE idempotency_key = ?`,
		key,
	).Scan(&t.ID, &t.IdempotencyKey, &t.Type, &t.Amount, &t.FromAccountID, &t.ToAccountID, &t.Reference, &t.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}

// CreateTransaction inserts a transaction and two ledger entries (double-entry),
// then returns the full transaction row (including created_at) from the same tx.
func (r *TransactionRepository) CreateTransaction(tx *sql.Tx, idempotencyKey string, ttype models.TransactionType,
	amount int64, fromAccountID, toAccountID int64, reference string,
	fromBalanceAfter, toBalanceAfter int64) (*models.Transaction, error) {
	res, err := tx.Exec(`
		INSERT INTO transactions (idempotency_key, type, amount, from_account_id, to_account_id, reference)
		VALUES (?, ?, ?, ?, ?, ?)`,
		idempotencyKey, ttype, amount, fromAccountID, toAccountID, reference)
	if err != nil {
		return nil, err
	}
	transactionID, _ := res.LastInsertId()

	_, err = tx.Exec(`
		INSERT INTO ledger_entries (transaction_id, account_id, amount, direction, balance_after)
		VALUES (?, ?, ?, 'debit', ?), (?, ?, ?, 'credit', ?)`,
		transactionID, fromAccountID, amount, fromBalanceAfter,
		transactionID, toAccountID, amount, toBalanceAfter)
	if err != nil {
		return nil, err
	}

	var t models.Transaction
	err = tx.QueryRow(`
		SELECT id, idempotency_key, type, amount, from_account_id, to_account_id, reference, created_at
		FROM transactions WHERE id = ?`,
		transactionID,
	).Scan(&t.ID, &t.IdempotencyKey, &t.Type, &t.Amount, &t.FromAccountID, &t.ToAccountID, &t.Reference, &t.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// GetBalance returns current balance for user + asset (read-only, no lock).
func (r *TransactionRepository) GetBalance(tx *sql.Tx, userID, assetTypeID int64) (balance int64, err error) {
	err = tx.QueryRow(`
		SELECT balance FROM accounts WHERE user_id = ? AND asset_type_id = ?`,
		userID, assetTypeID,
	).Scan(&balance)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrAccountNotFound
		}
		return 0, err
	}
	return balance, nil
}

// Begin starts a new database transaction.
func (r *TransactionRepository) Begin() (*sql.Tx, error) {
	return r.db.Begin()
}
