package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"portfolio/internal/models"
)

func saleResultAtEvent(ctx context.Context, db *gorm.DB, sale models.Event) (decimal.Decimal, error) {
	state, err := positionAtEvent(ctx, db, sale.AssetID, sale.ID)
	if err != nil {
		return decimal.Zero, err
	}
	if sale.Sale == nil {
		return decimal.Zero, fmt.Errorf("evento de venda sem detalhe")
	}
	costBasis := sale.Sale.Quantity.Mul(state.AveragePrice)
	return sale.Sale.TotalProceeds.Sub(costBasis), nil
}

func upsertMonthlyResult(ctx context.Context, tx *gorm.DB, result models.MonthlyResult) error {
	now := time.Now().UTC()
	result.UpdatedAt = now
	if result.CreatedAt.IsZero() {
		result.CreatedAt = now
	}

	if result.AssetID == nil {
		query := `
INSERT INTO monthly_results (
	id, asset_id, month, common_result, day_trade_result, common_sales_total,
	common_loss_carried_forward, day_trade_loss_carried_forward, created_at, updated_at
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
ON CONFLICT (month) WHERE asset_id IS NULL DO UPDATE SET
	common_result = EXCLUDED.common_result,
	day_trade_result = EXCLUDED.day_trade_result,
	common_sales_total = EXCLUDED.common_sales_total,
	common_loss_carried_forward = EXCLUDED.common_loss_carried_forward,
	day_trade_loss_carried_forward = EXCLUDED.day_trade_loss_carried_forward,
	updated_at = EXCLUDED.updated_at`
		return tx.WithContext(ctx).Exec(query,
			result.ID, result.AssetID, result.Month, result.CommonResult, result.DayTradeResult,
			result.CommonSalesTotal, result.CommonLossCarriedForward, result.DayTradeLossCarriedForward,
			result.CreatedAt, result.UpdatedAt).Error
	}

	return tx.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "asset_id"}, {Name: "month"}},
		DoUpdates: clause.AssignmentColumns([]string{"common_result", "day_trade_result", "common_sales_total", "common_loss_carried_forward", "day_trade_loss_carried_forward", "updated_at"}),
	}).Create(&result).Error
}

// RecalculateMonthlyResult recompõe o resultado bruto do mês, separando operação comum e day trade sem aplicar a isenção de R$20 mil.
func RecalculateMonthlyResult(ctx context.Context, db *gorm.DB, month time.Time) error {
	start := firstDayOfMonth(month)
	end := start.AddDate(0, 1, 0)

	var sales []models.Event
	if err := db.WithContext(ctx).
		Preload("Sale").
		Where("event_type = ? AND occurred_at >= ? AND occurred_at < ?", models.EventTypeSale, start, end).
		Order("asset_id ASC, occurred_at ASC, sequence ASC").
		Find(&sales).Error; err != nil {
		return err
	}

	commonResult := decimal.Zero
	dayTradeResult := decimal.Zero
	commonSalesTotal := decimal.Zero

	for _, sale := range sales {
		if sale.Sale == nil {
			continue
		}
		result, err := saleResultAtEvent(ctx, db, sale)
		if err != nil {
			return err
		}
		if sale.Sale.IsDayTrade {
			dayTradeResult = dayTradeResult.Add(result)
		} else {
			commonResult = commonResult.Add(result)
			commonSalesTotal = commonSalesTotal.Add(sale.Sale.UnitPrice)
		}
	}

	var previous models.MonthlyResult
	prevMonth := start.AddDate(0, -1, 0)
	err := db.WithContext(ctx).
		Where("asset_id IS NULL AND month = ?", firstDayOfMonth(prevMonth)).
		First(&previous).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	commonCarry := decimal.Zero
	dayTradeCarry := decimal.Zero
	if previous.CommonResult.IsNegative() {
		commonCarry = previous.CommonResult.Abs()
	}
	if previous.DayTradeResult.IsNegative() {
		dayTradeCarry = previous.DayTradeResult.Abs()
	}

	consolidated := models.MonthlyResult{
		ID:                         newUUID(),
		AssetID:                    nil,
		Month:                      start,
		CommonResult:               commonResult,
		DayTradeResult:             dayTradeResult,
		CommonSalesTotal:           commonSalesTotal,
		CommonLossCarriedForward:   commonCarry,
		DayTradeLossCarriedForward: dayTradeCarry,
	}

	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := upsertMonthlyResult(ctx, tx, consolidated); err != nil {
			return err
		}

		// Mantemos também linhas por ativo para facilitar relatórios futuros; o consolidado continua sendo a fonte principal.
		perAsset := make(map[uuid.UUID]models.MonthlyResult)
		for _, sale := range sales {
			if sale.Sale == nil {
				continue
			}
			result, err := saleResultAtEvent(ctx, tx, sale)
			if err != nil {
				return err
			}
			entry := perAsset[sale.AssetID]
			entry.ID = newUUID()
			entry.AssetID = &sale.AssetID
			entry.Month = start
			if sale.Sale.IsDayTrade {
				entry.DayTradeResult = entry.DayTradeResult.Add(result)
			} else {
				entry.CommonResult = entry.CommonResult.Add(result)
				entry.CommonSalesTotal = entry.CommonSalesTotal.Add(sale.Sale.UnitPrice)
			}
			perAsset[sale.AssetID] = entry
		}

		for _, entry := range perAsset {
			if err := upsertMonthlyResult(ctx, tx, entry); err != nil {
				return err
			}
		}

		return nil
	})
}
