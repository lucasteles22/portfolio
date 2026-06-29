package services

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"portfolio/internal/models"
)

// FindAssetByTicker resolve o ticker atual ou histórico para o mesmo Asset.ID, evitando consultas diretas ao campo atual.
func FindAssetByTicker(ctx context.Context, db *gorm.DB, ticker string) (*models.Asset, error) {
	var asset models.Asset
	err := db.WithContext(ctx).
		Distinct("assets.*").
		Joins("LEFT JOIN ticker_histories th ON th.asset_id = assets.id").
		Where("assets.ticker = ? OR th.ticker = ?", ticker, ticker).
		First(&asset).Error
	if err != nil {
		return nil, err
	}
	return &asset, nil
}

// RegisterTickerChange registra o novo ticker do ativo e mantém um histórico consultável para entradas futuras.
func RegisterTickerChange(ctx context.Context, tx *gorm.DB, assetID uuid.UUID, newTicker, reason string) error {
	if newTicker == "" {
		return fmt.Errorf("novo ticker não pode ser vazio")
	}
	if reason == "" {
		return fmt.Errorf("motivo da mudança de ticker não pode ser vazio")
	}

	var asset models.Asset
	if err := tx.WithContext(ctx).First(&asset, "id = ?", assetID).Error; err != nil {
		return err
	}

	now := time.Now().UTC()
	history := models.TickerHistory{
		ID:        newUUID(),
		AssetID:   assetID,
		Ticker:    asset.Ticker,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := tx.WithContext(ctx).Create(&history).Error; err != nil {
		return err
	}

	if err := tx.WithContext(ctx).Model(&models.Asset{}).Where("id = ?", assetID).Update("ticker", newTicker).Error; err != nil {
		return err
	}

	return nil
}
