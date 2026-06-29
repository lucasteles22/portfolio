package services

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"portfolio/internal/models"
)

func nextSequenceForAsset(ctx context.Context, tx *gorm.DB, assetID uuid.UUID, occurredAt time.Time) (int64, error) {
	var maxSequence sql.NullInt64
	err := tx.WithContext(ctx).
		Model(&models.Event{}).
		Select("MAX(sequence)").
		Where("asset_id = ? AND occurred_at = ?", assetID, occurredAt.UTC()).
		Scan(&maxSequence).Error
	if err != nil {
		return 0, err
	}
	if !maxSequence.Valid {
		return 1, nil
	}
	return maxSequence.Int64 + 1, nil
}

// CreatePurchase registra uma compra e já calcula o custo total para manter a contabilidade de posição consistente.
func CreatePurchase(ctx context.Context, db *gorm.DB, assetID uuid.UUID, occurredAt time.Time, quantity, unitPrice, fees decimal.Decimal, broker string) (*models.Event, error) {
	if err := mustPositive("quantity", quantity); err != nil {
		return nil, err
	}
	if err := mustNonNegative("unitPrice", unitPrice); err != nil {
		return nil, err
	}
	if err := mustNonNegative("fees", fees); err != nil {
		return nil, err
	}
	if broker == "" {
		return nil, fmt.Errorf("broker não pode ser vazio")
	}

	var created *models.Event
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		seq, err := nextSequenceForAsset(ctx, tx, assetID, occurredAt)
		if err != nil {
			return err
		}

		event := models.Event{
			ID:         newUUID(),
			AssetID:    assetID,
			EventType:  models.EventTypePurchase,
			OccurredAt: occurredAt.UTC(),
			Sequence:   seq,
			CreatedAt:  time.Now().UTC(),
			UpdatedAt:  time.Now().UTC(),
		}
		if err := tx.Create(&event).Error; err != nil {
			return err
		}

		detail := models.PurchaseDetail{
			ID:        newUUID(),
			EventID:   event.ID,
			Quantity:  quantity,
			UnitPrice: unitPrice,
			Fees:      fees,
			TotalCost: quantity.Mul(unitPrice).Add(fees),
			Broker:    broker,
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
		}
		if err := tx.Create(&detail).Error; err != nil {
			return err
		}

		created = &event
		return RecalculatePosition(ctx, tx, assetID)
	})
	return created, err
}

// CreateSale registra uma venda, valida a posição antes de persistir e mantém o preço médio intacto após a baixa.
func CreateSale(ctx context.Context, db *gorm.DB, assetID uuid.UUID, occurredAt time.Time, quantity, unitPrice, fees decimal.Decimal, broker string, isDayTrade bool) (*models.Event, error) {
	if err := mustPositive("quantity", quantity); err != nil {
		return nil, err
	}
	if err := mustNonNegative("unitPrice", unitPrice); err != nil {
		return nil, err
	}
	if err := mustNonNegative("fees", fees); err != nil {
		return nil, err
	}
	if broker == "" {
		return nil, fmt.Errorf("broker não pode ser vazio")
	}

	var created *models.Event
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var position models.Position
		if err := tx.First(&position, "asset_id = ?", assetID).Error; err != nil {
			return err
		}
		if quantity.GreaterThan(position.Quantity) {
			return fmt.Errorf("quantidade da venda maior que a posição disponível")
		}

		seq, err := nextSequenceForAsset(ctx, tx, assetID, occurredAt)
		if err != nil {
			return err
		}

		event := models.Event{
			ID:         newUUID(),
			AssetID:    assetID,
			EventType:  models.EventTypeSale,
			OccurredAt: occurredAt.UTC(),
			Sequence:   seq,
			CreatedAt:  time.Now().UTC(),
			UpdatedAt:  time.Now().UTC(),
		}
		if err := tx.Create(&event).Error; err != nil {
			return err
		}

		detail := models.SaleDetail{
			ID:            newUUID(),
			EventID:       event.ID,
			Quantity:      quantity,
			UnitPrice:     unitPrice,
			Fees:          fees,
			TotalProceeds: quantity.Mul(unitPrice).Sub(fees),
			Broker:        broker,
			IsDayTrade:    isDayTrade,
			CreatedAt:     time.Now().UTC(),
			UpdatedAt:     time.Now().UTC(),
		}
		if err := tx.Create(&detail).Error; err != nil {
			return err
		}

		created = &event
		return RecalculatePosition(ctx, tx, assetID)
	})
	return created, err
}

// CreateSplit registra um split/inplit, recalculando a quantidade antes e depois com base na posição corrente.
func CreateSplit(ctx context.Context, db *gorm.DB, assetID uuid.UUID, occurredAt time.Time, factor decimal.Decimal) (*models.Event, error) {
	if isZeroOrOne(factor) {
		return nil, fmt.Errorf("factor deve ser diferente de 0 e de 1")
	}
	if factor.LessThan(decimal.Zero) {
		return nil, fmt.Errorf("factor não pode ser negativo")
	}

	var created *models.Event
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		position, err := currentPosition(ctx, tx, assetID)
		if err != nil {
			return err
		}

		seq, err := nextSequenceForAsset(ctx, tx, assetID, occurredAt)
		if err != nil {
			return err
		}

		event := models.Event{
			ID:         newUUID(),
			AssetID:    assetID,
			EventType:  models.EventTypeSplit,
			OccurredAt: occurredAt.UTC(),
			Sequence:   seq,
			CreatedAt:  time.Now().UTC(),
			UpdatedAt:  time.Now().UTC(),
		}
		if err := tx.Create(&event).Error; err != nil {
			return err
		}

		detail := models.SplitDetail{
			ID:             newUUID(),
			EventID:        event.ID,
			Factor:         factor,
			QuantityBefore: position.Quantity,
			QuantityAfter:  position.Quantity.Mul(factor),
			CreatedAt:      time.Now().UTC(),
			UpdatedAt:      time.Now().UTC(),
		}
		if err := tx.Create(&detail).Error; err != nil {
			return err
		}

		created = &event
		return RecalculatePosition(ctx, tx, assetID)
	})
	return created, err
}

// CreateBonus registra uma bonificação e acrescenta o custo atribuído ao lote recebido antes de recircular a posição.
func CreateBonus(ctx context.Context, db *gorm.DB, assetID uuid.UUID, occurredAt time.Time, quantity, assignedCost decimal.Decimal) (*models.Event, error) {
	if err := mustPositive("quantity", quantity); err != nil {
		return nil, err
	}
	if err := mustNonNegative("assignedCost", assignedCost); err != nil {
		return nil, err
	}

	var created *models.Event
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		seq, err := nextSequenceForAsset(ctx, tx, assetID, occurredAt)
		if err != nil {
			return err
		}

		event := models.Event{
			ID:         newUUID(),
			AssetID:    assetID,
			EventType:  models.EventTypeBonus,
			OccurredAt: occurredAt.UTC(),
			Sequence:   seq,
			CreatedAt:  time.Now().UTC(),
			UpdatedAt:  time.Now().UTC(),
		}
		if err := tx.Create(&event).Error; err != nil {
			return err
		}

		detail := models.BonusDetail{
			ID:           newUUID(),
			EventID:      event.ID,
			Quantity:     quantity,
			AssignedCost: assignedCost,
			CreatedAt:    time.Now().UTC(),
			UpdatedAt:    time.Now().UTC(),
		}
		if err := tx.Create(&detail).Error; err != nil {
			return err
		}

		created = &event
		return RecalculatePosition(ctx, tx, assetID)
	})
	return created, err
}

// CreateTickerChange registra a mudança de ticker dentro da mesma transação para preservar o vínculo histórico do ativo.
func CreateTickerChange(ctx context.Context, db *gorm.DB, assetID uuid.UUID, occurredAt time.Time, newTicker, reason string) (*models.Event, error) {
	if newTicker == "" {
		return nil, fmt.Errorf("newTicker não pode ser vazio")
	}
	if reason == "" {
		return nil, fmt.Errorf("reason não pode ser vazio")
	}

	var created *models.Event
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		seq, err := nextSequenceForAsset(ctx, tx, assetID, occurredAt)
		if err != nil {
			return err
		}

		event := models.Event{
			ID:         newUUID(),
			AssetID:    assetID,
			EventType:  models.EventTypeTickerChange,
			OccurredAt: occurredAt.UTC(),
			Sequence:   seq,
			CreatedAt:  time.Now().UTC(),
			UpdatedAt:  time.Now().UTC(),
		}
		if err := tx.Create(&event).Error; err != nil {
			return err
		}

		detail := models.TickerChangeDetail{
			ID:        newUUID(),
			EventID:   event.ID,
			NewTicker: newTicker,
			Reason:    reason,
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
		}
		if err := tx.Create(&detail).Error; err != nil {
			return err
		}

		if err := RegisterTickerChange(ctx, tx, assetID, newTicker, reason); err != nil {
			return err
		}

		created = &event
		return nil
	})
	return created, err
}

// CreateEarning registra um provento e calcula seu bruto e líquido sem alterar posição do ativo.
func CreateEarning(ctx context.Context, db *gorm.DB, assetID uuid.UUID, occurredAt time.Time, earningType models.EarningType, quantityHeld, valuePerShare, withheldTax decimal.Decimal, paymentDate string) (*models.Event, error) {
	if paymentDate == "" {
		return nil, fmt.Errorf("paymentDate não pode ser vazio")
	}
	if err := mustNonNegative("quantityHeld", quantityHeld); err != nil {
		return nil, err
	}
	if err := mustNonNegative("valuePerShare", valuePerShare); err != nil {
		return nil, err
	}
	if err := mustNonNegative("withheldTax", withheldTax); err != nil {
		return nil, err
	}

	var created *models.Event
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		seq, err := nextSequenceForAsset(ctx, tx, assetID, occurredAt)
		if err != nil {
			return err
		}

		event := models.Event{
			ID:         newUUID(),
			AssetID:    assetID,
			EventType:  models.EventTypeEarning,
			OccurredAt: occurredAt.UTC(),
			Sequence:   seq,
			CreatedAt:  time.Now().UTC(),
			UpdatedAt:  time.Now().UTC(),
		}
		if err := tx.Create(&event).Error; err != nil {
			return err
		}

		gross := quantityHeld.Mul(valuePerShare)
		detail := models.EarningDetail{
			ID:            newUUID(),
			EventID:       event.ID,
			EarningType:   earningType,
			QuantityHeld:  quantityHeld,
			ValuePerShare: valuePerShare,
			WithheldTax:   withheldTax,
			GrossValue:    gross,
			NetValue:      gross.Sub(withheldTax),
			PaymentDate:   paymentDate,
			CreatedAt:     time.Now().UTC(),
			UpdatedAt:     time.Now().UTC(),
		}
		if err := tx.Create(&detail).Error; err != nil {
			return err
		}

		created = &event
		return nil
	})
	return created, err
}
