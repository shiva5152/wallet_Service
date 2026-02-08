package models

import "time"

// AccountType is either user or system.
type AccountType string

const (
	AccountTypeUser   AccountType = "user"
	AccountTypeSystem AccountType = "system"
)

// TransactionType is topup, bonus, or spend.
type TransactionType string

const (
	TransactionTypeTopup TransactionType = "topup"
	TransactionTypeBonus TransactionType = "bonus"
	TransactionTypeSpend TransactionType = "spend"
)

// LedgerDirection is debit or credit.
type LedgerDirection string

const (
	LedgerDebit  LedgerDirection = "debit"
	LedgerCredit LedgerDirection = "credit"
)

// AssetType represents a virtual currency (e.g. Gold Coins).
type AssetType struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
}

// SystemUserID is the sentinel user_id for system (Treasury) accounts.
const SystemUserID = 0

// Account belongs to a user or is a system account; holds balance for one asset type.
type Account struct {
	ID          int64       `json:"id"`
	UserID      int64       `json:"user_id"` // 0 = system
	AssetTypeID int64       `json:"asset_type_id"`
	Type        AccountType `json:"type"`
	Balance     int64       `json:"balance"` // stored in smallest unit (e.g. cents/points)
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

// Transaction records a single business transaction (double-entry: two ledger rows).
type Transaction struct {
	ID              int64           `json:"id"`
	IdempotencyKey  string          `json:"idempotency_key"`
	Type            TransactionType `json:"type"`
	Amount          int64           `json:"amount"`
	FromAccountID   *int64          `json:"from_account_id,omitempty"`
	ToAccountID     *int64          `json:"to_account_id,omitempty"`
	Reference       string          `json:"reference,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
}

// LedgerEntry is one side of double-entry (debit or credit).
type LedgerEntry struct {
	ID            int64           `json:"id"`
	TransactionID int64           `json:"transaction_id"`
	AccountID     int64           `json:"account_id"`
	Amount        int64           `json:"amount"`         // always positive; direction in Direction
	Direction     LedgerDirection `json:"direction"`
	BalanceAfter  int64           `json:"balance_after"`
	CreatedAt     time.Time       `json:"created_at"`
}

// BalanceResponse for API.
type BalanceResponse struct {
	UserID      int64  `json:"user_id"`
	AssetTypeID int64  `json:"asset_type_id"`
	Balance     int64  `json:"balance"`
	AssetCode   string `json:"asset_code,omitempty"`
}
