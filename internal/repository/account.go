package repository

import (
	"database/sql"
	"errors"

	"github.com/wallet-service/internal/models"
)

var ErrAccountNotFound = errors.New("account not found")

// AccountRepository handles account persistence.
type AccountRepository struct {
	db *sql.DB
}

// NewAccountRepository returns a new AccountRepository.
func NewAccountRepository(db *sql.DB) *AccountRepository {
	return &AccountRepository{db: db}
}

// GetSystemAccountID returns the system (Treasury) account ID for an asset type.
func (r *AccountRepository) GetSystemAccountID(assetTypeID int64) (int64, error) {
	var id int64
	err := r.db.QueryRow(`
		SELECT id FROM accounts WHERE user_id = ? AND asset_type_id = ? AND type = 'system'`,
		models.SystemUserID, assetTypeID,
	).Scan(&id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrAccountNotFound
		}
		return 0, err
	}
	return id, nil
}

// GetByUserAndAsset returns the account for the given user and asset type (no lock).
func (r *AccountRepository) GetByUserAndAsset(userID int64, assetTypeID int64) (*models.Account, error) {
	var a models.Account
	err := r.db.QueryRow(`
		SELECT id, user_id, asset_type_id, type, balance, created_at, updated_at
		FROM accounts WHERE user_id = ? AND asset_type_id = ?`,
		userID, assetTypeID,
	).Scan(&a.ID, &a.UserID, &a.AssetTypeID, &a.Type, &a.Balance, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrAccountNotFound
		}
		return nil, err
	}
	return &a, nil
}

// LockAccountsForUpdate locks the given account IDs in ascending order to avoid deadlocks.
// Caller must be inside a transaction. Returns accounts in same order (id asc).
func (r *AccountRepository) LockAccountsForUpdate(tx *sql.Tx, accountIDs []int64) ([]*models.Account, error) {
	if len(accountIDs) == 0 {
		return nil, nil
	}
	// Sort and dedupe in caller; we assume sorted ascending here.
	accounts := make([]*models.Account, 0, len(accountIDs))
	for _, id := range accountIDs {
		var a models.Account
		err := tx.QueryRow(`
			SELECT id, user_id, asset_type_id, type, balance, created_at, updated_at
			FROM accounts WHERE id = ? FOR UPDATE`,
			id,
		).Scan(&a.ID, &a.UserID, &a.AssetTypeID, &a.Type, &a.Balance, &a.CreatedAt, &a.UpdatedAt)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, ErrAccountNotFound
			}
			return nil, err
		}
		accounts = append(accounts, &a)
	}
	return accounts, nil
}

// UpdateBalance updates account balance (must be called within tx after lock).
func (r *AccountRepository) UpdateBalance(tx *sql.Tx, accountID int64, newBalance int64) error {
	_, err := tx.Exec(`UPDATE accounts SET balance = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, newBalance, accountID)
	return err
}
