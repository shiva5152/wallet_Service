package service

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"sync"
	"testing"

	_ "github.com/go-sql-driver/mysql"
	"github.com/wallet-service/internal/repository"
)

// TestConcurrentSpend verifies that many concurrent spends from the same account
// produce the correct final balance (no lost updates, no negative balance).
// Requires DB: set WALLET_TEST_DSN or MYSQL_DSN (e.g. root:root@tcp(127.0.0.1:3306)/wallet_db?parseTime=true&loc=UTC).
// Run: go test -v -run TestConcurrentSpend ./internal/service/
func TestConcurrentSpend(t *testing.T) {
	dsn := os.Getenv("WALLET_TEST_DSN")
	if dsn == "" {
		dsn = os.Getenv("MYSQL_DSN")
	}
	if dsn == "" {
		t.Skip("set WALLET_TEST_DSN or MYSQL_DSN to run")
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Skipf("db not available: %v", err)
	}

	accountRepo := repository.NewAccountRepository(db)
	txRepo := repository.NewTransactionRepository(db)
	svc := NewWalletService(accountRepo, txRepo)
	ctx := context.Background()

	userID := int64(1)
	assetTypeID := int64(1)
	const concurrency = 30
	const amountPerSpend int64 = 1

	// Get initial balance
	bal0, err := svc.Balance(ctx, userID, assetTypeID)
	if err != nil {
		t.Fatalf("initial balance: %v", err)
	}
	if bal0.Balance < concurrency*amountPerSpend {
		t.Skipf("need at least %d balance for user 1 asset 1 (have %d); run seed and topup first", concurrency*amountPerSpend, bal0.Balance)
	}

	var wg sync.WaitGroup
	errors := make(chan error, concurrency)
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			key := fmt.Sprintf("concurrent-spend-test-%d", i)
			_, err := svc.Spend(ctx, key, userID, assetTypeID, amountPerSpend, "concurrent_test")
			if err != nil {
				errors <- err
			}
		}(i)
	}
	wg.Wait()
	close(errors)
	for err := range errors {
		t.Errorf("spend failed: %v", err)
	}

	bal1, err := svc.Balance(ctx, userID, assetTypeID)
	if err != nil {
		t.Fatalf("final balance: %v", err)
	}

	expected := bal0.Balance - concurrency*amountPerSpend
	if bal1.Balance != expected {
		t.Errorf("race or wrong balance: initial=%d, after %d spends of %d expected %d, got %d",
			bal0.Balance, concurrency, amountPerSpend, expected, bal1.Balance)
	}
}
