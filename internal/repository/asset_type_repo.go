package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/dinoventures/wallet-service/internal/domain"
)

// assetTypeRepo implements AssetTypeRepository using PostgreSQL.
type assetTypeRepo struct {
	db *sqlx.DB
}

// NewAssetTypeRepository creates a new asset type repository.
func NewAssetTypeRepository(db *sqlx.DB) AssetTypeRepository {
	return &assetTypeRepo{db: db}
}

// GetByID retrieves an asset type by its ID.
func (r *assetTypeRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.AssetType, error) {
	query := `SELECT id, code, name, description, is_active, created_at FROM asset_types WHERE id = $1`

	assetType := &domain.AssetType{}
	err := r.db.GetContext(ctx, assetType, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrAssetTypeNotFound
		}
		return nil, fmt.Errorf("failed to get asset type by ID: %w", err)
	}

	return assetType, nil
}

// GetByCode retrieves an asset type by its unique code.
func (r *assetTypeRepo) GetByCode(ctx context.Context, code string) (*domain.AssetType, error) {
	query := `SELECT id, code, name, description, is_active, created_at FROM asset_types WHERE code = $1`

	assetType := &domain.AssetType{}
	err := r.db.GetContext(ctx, assetType, query, code)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrAssetTypeNotFound
		}
		return nil, fmt.Errorf("failed to get asset type by code: %w", err)
	}

	return assetType, nil
}

// List retrieves all active asset types.
func (r *assetTypeRepo) List(ctx context.Context) ([]domain.AssetType, error) {
	query := `SELECT id, code, name, description, is_active, created_at FROM asset_types WHERE is_active = true ORDER BY name`

	var assetTypes []domain.AssetType
	err := r.db.SelectContext(ctx, &assetTypes, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list asset types: %w", err)
	}

	return assetTypes, nil
}
