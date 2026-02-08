package repository

import (
	"database/sql"
	"errors"

	"github.com/wallet-service/internal/models"
)

// AssetRepository handles asset type reads.
type AssetRepository struct {
	db *sql.DB
}

// NewAssetRepository returns a new AssetRepository.
func NewAssetRepository(db *sql.DB) *AssetRepository {
	return &AssetRepository{db: db}
}

// GetByID returns asset type by id.
func (r *AssetRepository) GetByID(id int64) (*models.AssetType, error) {
	var a models.AssetType
	err := r.db.QueryRow(`SELECT id, name, code FROM asset_types WHERE id = ?`, id).Scan(&a.ID, &a.Name, &a.Code)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrAccountNotFound
		}
		return nil, err
	}
	return &a, nil
}
